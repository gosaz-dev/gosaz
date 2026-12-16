import { useEffect, useMemo, useRef, useState } from "react";
import { useQueries, useQueryClient } from "@tanstack/react-query";
import { adminAPI } from "../../api/client";
import { parseApiError } from "../../api/errors";
import { adminKeys } from "../../api/hooks/adminHooks";
import type { Metadata } from "../../api/types";
import { changedFields } from "../../components/form/changed-fields";
import { isInvalidJsonDraft } from "../../components/form/JsonFieldEditor";
import type { InlineRelationDetail } from "../../components/form/types";
import { countInlineChanges } from "./sections";

export const INLINE_PAGE_SIZE = 100;

export interface InlineRowError {
  fieldErrors: Record<string, string[]>;
  formErrors: string[];
  message: string;
}

export type InlineErrorsByRelation = Record<
  string,
  Record<string, InlineRowError>
>;

export class InlinePersistError extends Error {
  rowErrors: InlineErrorsByRelation;
  inlineData: Record<string, any[]>;
  inlineRowKeys: Record<string, string[]>;

  constructor(
    message: string,
    rowErrors: InlineErrorsByRelation,
    inlineData: Record<string, any[]> = {},
    inlineRowKeys: Record<string, string[]> = {}
  ) {
    super(message);
    this.name = "InlinePersistError";
    this.rowErrors = rowErrors;
    this.inlineData = inlineData;
    this.inlineRowKeys = inlineRowKeys;
  }
}

export function resolveInlineRelationType(
  relation: { type?: string } | undefined,
  inlineConfig: { type?: string } | undefined
): "one_to_one" | "one_to_many" {
  const raw = String(inlineConfig?.type || relation?.type || "")
    .toLowerCase()
    .replace(/[\s-]+/g, "_");
  if (raw === "one_to_one" || raw === "onetoone") {
    return "one_to_one";
  }
  return "one_to_many";
}

function getInlineRowId(row?: any): any {
  const raw = row?.id ?? row?.ID ?? row?.Id ?? row?.pk;
  if (raw === undefined || raw === null || raw === "") {
    return undefined;
  }
  return raw;
}

let nextInlineKeySeq = 1;
function createRowKey(row?: any): string {
  const rowId = getInlineRowId(row);
  if (rowId !== undefined) {
    return `id-${String(rowId)}`;
  }
  const key = `row-${nextInlineKeySeq}`;
  nextInlineKeySeq += 1;
  return key;
}

function cloneRowsMap(src: Record<string, any[]>): Record<string, any[]> {
  const next: Record<string, any[]> = {};
  for (const [k, rows] of Object.entries(src)) {
    next[k] = rows.map((row) => ({ ...row }));
  }
  return next;
}

function buildRowKeysMap(src: Record<string, any[]>): Record<string, string[]> {
  const next: Record<string, string[]> = {};
  for (const [k, rows] of Object.entries(src)) {
    next[k] = rows.map((row) => createRowKey(row));
  }
  return next;
}

function isEmptyRowValue(val: unknown): boolean {
  return val === "" || val === null || val === undefined;
}

// One-shot handoff across create -> edit navigation when parent POST succeeds
// but inline persistence fails (R5a), so unsaved inline rows, created IDs,
// and inline row errors survive route remount.
export interface PendingInlineRecovery {
  inlineData: Record<string, any[]>;
  inlineRowKeys: Record<string, string[]>;
  inlineRowErrors: InlineErrorsByRelation;
  formErrors: string[];
}

const pendingInlineRecoveryMap = new Map<string, PendingInlineRecovery>();

export function setPendingInlineRecovery(
  modelName: string,
  objectId: string | number,
  recovery: PendingInlineRecovery
) {
  pendingInlineRecoveryMap.set(`${modelName}:${String(objectId)}`, recovery);
}

export function consumePendingInlineRecovery(
  modelName: string,
  objectId: string | number
): PendingInlineRecovery | undefined {
  const key = `${modelName}:${String(objectId)}`;
  const entry = pendingInlineRecoveryMap.get(key);
  if (entry) {
    pendingInlineRecoveryMap.delete(key);
  }
  return entry;
}

interface UseInlineRelationsParams {
  modelName?: string;
  metadata: Metadata | undefined;
  objectId: string;
  isExisting: boolean;
  readOnly: boolean;
  initialRecovery?: PendingInlineRecovery;
}

/**
 * Manages inline relation metadata/data queries, row edits, and persistence.
 */
export function useInlineRelations({
  modelName,
  metadata,
  objectId,
  isExisting,
  readOnly,
  initialRecovery,
}: UseInlineRelationsParams) {
  const queryClient = useQueryClient();
  const recordKey = `${modelName ?? metadata?.name ?? ""}:${objectId}`;
  const prevRecordKeyRef = useRef(recordKey);
  const inlineOriginalRef = useRef<Record<string, any[]>>({});
  const [inlineOriginalData, setInlineOriginalData] = useState<
    Record<string, any[]>
  >({});
  const [inlineData, setInlineData] = useState<Record<string, any[]>>(
    () => initialRecovery?.inlineData ?? {}
  );
  const [inlineRowKeys, setInlineRowKeys] = useState<Record<string, string[]>>(
    () => initialRecovery?.inlineRowKeys ?? {}
  );
  const [inlineRowErrors, setInlineRowErrors] = useState<InlineErrorsByRelation>(
    () => initialRecovery?.inlineRowErrors ?? {}
  );
  const [inlineTotalCounts, setInlineTotalCounts] = useState<
    Record<string, number>
  >({});
  const recoveryAppliedRef = useRef(Boolean(initialRecovery));

  const inlineRelations = useMemo(
    () => metadata?.relations?.filter((relation) => relation.inline) ?? [],
    [metadata?.relations]
  );

  const inlineRelationDetails: InlineRelationDetail[] = useMemo(
    () =>
      inlineRelations.map((relation) => {
        const inlineConfig = relation.inline ?? {};
        return {
          relation,
          inlineConfig,
          relatedModel: inlineConfig.related_model || relation.related_model,
          relatedField: inlineConfig.related_field || relation.related_field,
        };
      }),
    [inlineRelations]
  );

  const inlineMetadataQueries = useQueries({
    queries: inlineRelationDetails.map((detail) => ({
      queryKey: adminKeys.modelMeta(detail.relatedModel),
      queryFn: () => adminAPI.getModelMetadata(detail.relatedModel),
      enabled: Boolean(detail.relatedModel),
      staleTime: 5 * 60 * 1000,
    })),
  });

  const inlineListQueries = useQueries({
    queries: inlineRelationDetails.map((detail) => ({
      queryKey: adminKeys.modelList(
        detail.relatedModel,
        detail.relatedField && isExisting && objectId
          ? { [detail.relatedField]: objectId, page_size: INLINE_PAGE_SIZE }
          : undefined
      ),
      queryFn: () =>
        adminAPI.listObjects(detail.relatedModel, {
          [detail.relatedField || ""]: objectId,
          page_size: INLINE_PAGE_SIZE,
        }),
      enabled:
        isExisting &&
        Boolean(objectId) &&
        Boolean(detail.relatedModel) &&
        Boolean(detail.relatedField),
    })),
  });

  useEffect(() => {
    const recordChanged = prevRecordKeyRef.current !== recordKey;
    if (recordChanged) {
      prevRecordKeyRef.current = recordKey;
      inlineOriginalRef.current = {};
      recoveryAppliedRef.current = false;
      setInlineRowErrors({});
      setInlineTotalCounts({});
    }

    const additions: Record<string, any[]> = {};
    const totalCountAdditions: Record<string, number> = {};
    let hasAdditions = false;
    let hasTotals = false;

    inlineRelationDetails.forEach((detail, index) => {
      const relationKey = detail.relation.name;
      const listQuery = inlineListQueries[index];
      if (!listQuery?.data) return;

      const data = listQuery.data as any;
      if (typeof data.count === "number") {
        totalCountAdditions[relationKey] = data.count;
        hasTotals = true;
      }

      if (inlineOriginalRef.current[relationKey]) return;
      const results = data.results ?? [];
      inlineOriginalRef.current[relationKey] = results;
      additions[relationKey] = results;
      hasAdditions = true;
    });

    if (hasTotals) {
      setInlineTotalCounts((prev) => {
        let changed = false;
        for (const [k, v] of Object.entries(totalCountAdditions)) {
          if (prev[k] !== v) {
            changed = true;
            break;
          }
        }
        return changed ? { ...prev, ...totalCountAdditions } : prev;
      });
    }

    if (recordChanged) {
      setInlineOriginalData(additions);
      setInlineData(cloneRowsMap(additions));
      setInlineRowKeys(buildRowKeysMap(additions));
    } else if (hasAdditions) {
      setInlineOriginalData((prev) => ({ ...prev, ...additions }));
      if (!recoveryAppliedRef.current) {
        setInlineData((prev) => ({ ...prev, ...cloneRowsMap(additions) }));
        setInlineRowKeys((prev) => ({ ...prev, ...buildRowKeysMap(additions) }));
      }
    }
  }, [recordKey, inlineListQueries, inlineRelationDetails]);

  const inlineChangeCount = useMemo(
    () =>
      countInlineChanges(
        inlineRelationDetails,
        inlineData,
        inlineOriginalData
      ),
    [inlineRelationDetails, inlineData, inlineOriginalData]
  );

  const updateInlineRow = (
    relationName: string,
    rowIndex: number,
    fieldName: string,
    value: any
  ) => {
    if (readOnly) return;
    let ensuredKey: string | undefined;

    setInlineRowKeys((prev) => {
      const keys = [...(prev[relationName] ?? [])];
      while (keys.length <= rowIndex) {
        keys.push(createRowKey());
      }
      ensuredKey = keys[rowIndex];
      return { ...prev, [relationName]: keys };
    });

    setInlineData((prev) => {
      const rows = [...(prev[relationName] ?? [])];
      while (rows.length <= rowIndex) {
        rows.push({});
      }
      const row = { ...(rows[rowIndex] ?? {}) };
      row[fieldName] = value;
      rows[rowIndex] = row;
      return { ...prev, [relationName]: rows };
    });

    setInlineRowErrors((prev) => {
      const relErrors = prev[relationName];
      if (!relErrors) return prev;
      const targetKey = ensuredKey ?? inlineRowKeys[relationName]?.[rowIndex];
      if (!targetKey || !relErrors[targetKey]) return prev;
      const rowErr = relErrors[targetKey];
      if (!rowErr.fieldErrors[fieldName]) return prev;
      const nextFieldErrors = { ...rowErr.fieldErrors };
      delete nextFieldErrors[fieldName];
      const nextRelErrors = { ...relErrors };
      if (
        Object.keys(nextFieldErrors).length === 0 &&
        rowErr.formErrors.length === 0
      ) {
        delete nextRelErrors[targetKey];
      } else {
        nextRelErrors[targetKey] = {
          ...rowErr,
          fieldErrors: nextFieldErrors,
        };
      }
      return { ...prev, [relationName]: nextRelErrors };
    });
  };

  const addInlineRow = (relationName: string) => {
    if (readOnly) return;
    const key = createRowKey();
    setInlineRowKeys((prev) => ({
      ...prev,
      [relationName]: [...(prev[relationName] ?? []), key],
    }));
    setInlineData((prev) => ({
      ...prev,
      [relationName]: [...(prev[relationName] ?? []), {}],
    }));
  };

  const removeInlineRow = (relationName: string, rowIndex: number) => {
    if (readOnly) return;
    const removedKey = inlineRowKeys[relationName]?.[rowIndex];
    setInlineRowKeys((prev) => {
      const keys = [...(prev[relationName] ?? [])];
      keys.splice(rowIndex, 1);
      return { ...prev, [relationName]: keys };
    });
    setInlineData((prev) => {
      const rows = [...(prev[relationName] ?? [])];
      rows.splice(rowIndex, 1);
      return { ...prev, [relationName]: rows };
    });
    if (removedKey) {
      setInlineRowErrors((prev) => {
        const relErrors = prev[relationName];
        if (!relErrors || !relErrors[removedKey]) return prev;
        const nextRel = { ...relErrors };
        delete nextRel[removedKey];
        return { ...prev, [relationName]: nextRel };
      });
    }
  };

  const resetInlineData = () => {
    const cloned = cloneRowsMap(inlineOriginalRef.current);
    setInlineData(cloned);
    setInlineRowKeys(buildRowKeysMap(cloned));
    setInlineRowErrors({});
  };

  const persistInlineRelations = async (parentId: string | number) => {
    if (!inlineRelationDetails.length) return;

    const nextRowErrors: InlineErrorsByRelation = {};
    const touchedModels = new Set<string>();
    const nextInlineData = cloneRowsMap(inlineData);
    const nextOriginalMap = cloneRowsMap(inlineOriginalRef.current);
    const nextRowKeys: Record<string, string[]> = {};
    for (const [k, keys] of Object.entries(inlineRowKeys)) {
      nextRowKeys[k] = [...keys];
    }
    let rowKeysChanged = false;
    let anyError = false;
    let firstErrorMessage = "";

    const recordError = (
      relationKey: string,
      rowKey: string,
      err: InlineRowError
    ) => {
      anyError = true;
      if (!firstErrorMessage) firstErrorMessage = err.message;
      if (!nextRowErrors[relationKey]) nextRowErrors[relationKey] = {};
      nextRowErrors[relationKey][rowKey] = err;
    };

    for (let detailIndex = 0; detailIndex < inlineRelationDetails.length; detailIndex++) {
      const detail = inlineRelationDetails[detailIndex];
      const relationKey = detail.relation.name;
      const inlineMeta = inlineMetadataQueries[detailIndex]?.data;
      const relatedModel = inlineMeta?.name || detail.relatedModel;
      const relatedField = detail.relatedField;
      const currentItems = nextInlineData[relationKey] ?? [];
      const currentKeys = nextRowKeys[relationKey] ?? [];
      const originalItems = nextOriginalMap[relationKey] ?? [];
      if (!relatedModel || !relatedField) {
        const hasPending =
          currentItems.length !== originalItems.length ||
          currentItems.some((row, idx) => {
            const orig = originalItems[idx];
            return !orig || JSON.stringify(orig) !== JSON.stringify(row);
          });
        if (hasPending) {
          recordError(relationKey, "relation-config", {
            fieldErrors: {},
            formErrors: [
              `Cannot save inline "${relationKey}": missing related model or foreign-key field metadata.`,
            ],
            message: `Cannot save inline "${relationKey}": missing related model or foreign-key field metadata.`,
          });
        }
        continue;
      }

      const metaFields = inlineMeta?.fields ?? [];
      const readOnlySet = new Set<string>(
        metaFields
          .filter((f: any) => f.read_only || f.name === "id")
          .map((f: any) => f.name)
      );
      readOnlySet.add("id");

      const relType = resolveInlineRelationType(
        detail.relation,
        detail.inlineConfig
      );
      const originalById = new Map<any, any>(
        originalItems
          .filter((item) => getInlineRowId(item) !== undefined)
          .map((item) => [getInlineRowId(item), item])
      );
      const currentIds = new Set(
        currentItems
          .map((item) => getInlineRowId(item))
          .filter((id) => id !== undefined)
      );

      // 1. Delete removed rows
      for (const orig of originalItems) {
        const origId = getInlineRowId(orig);
        if (origId !== undefined && !currentIds.has(origId)) {
          touchedModels.add(relatedModel);
          if (detail.relatedModel) touchedModels.add(detail.relatedModel);
          try {
            await adminAPI.deleteObject(relatedModel, origId);
            nextOriginalMap[relationKey] = (
              nextOriginalMap[relationKey] ?? []
            ).filter((row) => getInlineRowId(row) !== origId);
          } catch (err) {
            const info = parseApiError(err, "Failed to delete inline item.");
            recordError(relationKey, `delete-${String(origId)}`, {
              fieldErrors: info.fieldErrors,
              formErrors: info.formErrors.length ? info.formErrors : [info.message],
              message: info.message,
            });
          }
        }
      }

      // 2. Create or update current rows
      for (let idx = 0; idx < currentItems.length; idx++) {
        const item = currentItems[idx] ?? {};
        let rowKey = currentKeys[idx];
        if (rowKey === undefined) {
          rowKey = `row-idx-${idx}`;
          currentKeys[idx] = rowKey;
          nextRowKeys[relationKey] = currentKeys;
          rowKeysChanged = true;
        }

        // Validate inline JSON drafts before sending
        const jsonErrors: Record<string, string[]> = {};
        for (const [k, v] of Object.entries(item)) {
          if (isInvalidJsonDraft(v)) {
            jsonErrors[k] = [`Invalid JSON: ${v.error}`];
          }
        }
        if (Object.keys(jsonErrors).length > 0) {
          recordError(relationKey, rowKey, {
            fieldErrors: jsonErrors,
            formErrors: [],
            message: "Fix invalid JSON in inline items.",
          });
          continue;
        }

        const itemId = getInlineRowId(item);
        if (itemId !== undefined) {
          const origRow = originalById.get(itemId);
          const diff = origRow
            ? changedFields(origRow, item, metaFields)
            : Object.fromEntries(
                Object.entries(item).filter(([k]) => !readOnlySet.has(k))
              );

          // Skip unchanged rows — never PATCH untouched inline rows
          if (Object.keys(diff).length === 0) {
            continue;
          }

          const payload = { ...diff, [relatedField]: parentId };
          touchedModels.add(relatedModel);
          if (detail.relatedModel) touchedModels.add(detail.relatedModel);
          try {
            const updated = await adminAPI.updateObject(
              relatedModel,
              itemId,
              payload
            );
            const merged =
              updated && typeof updated === "object"
                ? { ...item, ...updated }
                : { ...item, ...payload };
            nextInlineData[relationKey][idx] = merged;
            const origList = [...(nextOriginalMap[relationKey] ?? [])];
            const origIdx = origList.findIndex((r) => getInlineRowId(r) === itemId);
            if (origIdx >= 0) {
              origList[origIdx] = { ...merged };
            } else {
              origList.push({ ...merged });
            }
            nextOriginalMap[relationKey] = origList;
          } catch (err) {
            const info = parseApiError(err, "Failed to update inline item.");
            const hasFields = Object.keys(info.fieldErrors).length > 0;
            recordError(relationKey, rowKey, {
              fieldErrors: info.fieldErrors,
              formErrors:
                info.formErrors.length > 0
                  ? info.formErrors
                  : !hasFields
                    ? [info.message]
                    : [],
              message: info.message,
            });
          }
        } else {
          // New row: strip read_only fields and id
          const writable: Record<string, any> = {};
          for (const [k, v] of Object.entries(item)) {
            if (readOnlySet.has(k)) continue;
            writable[k] = v;
          }

          // For one_to_one, skip if the user never entered any value
          if (
            relType === "one_to_one" &&
            Object.values(writable).every(isEmptyRowValue)
          ) {
            continue;
          }

          const payload = { ...writable, [relatedField]: parentId };
          touchedModels.add(relatedModel);
          try {
            const created: any = await adminAPI.createObject(
              relatedModel,
              payload
            );
            const createdId =
              created?.id ?? created?.ID ?? created?.Id ?? created?.pk;
            const savedRow =
              created && typeof created === "object"
                ? { ...writable, ...created, ...(createdId != null ? { id: createdId } : {}) }
                : { ...payload, ...(createdId != null ? { id: createdId } : {}) };
            nextInlineData[relationKey][idx] = savedRow;
            nextOriginalMap[relationKey] = [
              ...(nextOriginalMap[relationKey] ?? []),
              { ...savedRow },
            ];
          } catch (err) {
            const info = parseApiError(err, "Failed to create inline item.");
            const hasFields = Object.keys(info.fieldErrors).length > 0;
            recordError(relationKey, rowKey, {
              fieldErrors: info.fieldErrors,
              formErrors:
                info.formErrors.length > 0
                  ? info.formErrors
                  : !hasFields
                    ? [info.message]
                    : [],
              message: info.message,
            });
          }
        }
      }
    }

    // Persist succeeded creates/updates/deletes so retries never duplicate rows
    // that already succeeded before a later row failed.
    inlineOriginalRef.current = nextOriginalMap;
    setInlineOriginalData(cloneRowsMap(nextOriginalMap));
    setInlineData(cloneRowsMap(nextInlineData));
    if (rowKeysChanged) {
      setInlineRowKeys(
        Object.fromEntries(
          Object.entries(nextRowKeys).map(([k, keys]) => [k, [...keys]])
        )
      );
    }

    if (touchedModels.size > 0) {
      await Promise.all(
        Array.from(touchedModels, (relatedModel) =>
          queryClient.invalidateQueries({
            queryKey: adminKeys.model(relatedModel),
          })
        )
      );
    }

    setInlineRowErrors(nextRowErrors);

    if (anyError) {
      throw new InlinePersistError(
        firstErrorMessage || "Some inline items could not be saved.",
        nextRowErrors,
        cloneRowsMap(nextInlineData),
        Object.fromEntries(
          Object.entries(nextRowKeys).map(([k, keys]) => [k, [...keys]])
        )
      );
    }
  };

  return {
    inlineRelationDetails,
    inlineMetadataQueries,
    inlineData,
    inlineRowKeys,
    inlineRowErrors,
    inlineTotalCounts,
    inlineOriginalData,
    inlineChangeCount,
    updateInlineRow,
    addInlineRow,
    removeInlineRow,
    resetInlineData,
    persistInlineRelations,
  };
}
