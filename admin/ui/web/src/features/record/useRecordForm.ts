import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { formatApiError, parseApiError } from "../../api/errors";
import { useCreateObject, useUpdateObject } from "../../api/hooks/adminHooks";
import type { FieldMetadata, Metadata, RelationMetadata } from "../../api/types";
import { changedFields } from "../../components/form/changed-fields";
import { createDefaults } from "../../components/form/create-defaults";
import { isInvalidJsonDraft } from "../../components/form/JsonFieldEditor";
import {
  isDecimalField,
  isIntegerField,
  resolveFieldKind,
} from "../../components/form/resolve-field-kind";
import { useToast } from "../../hooks/use-toast";
import {
  InlinePersistError,
  type PendingInlineRecovery,
} from "./useInlineRelations";
import { buildFieldSections } from "./sections";

const INT_RE = /^-?\d+$/;
const DEC_RE = /^-?(?:\d+\.?\d*|\.\d+)$/;

function buildRecordSchema(
  fields: FieldMetadata[],
  relationsByName: Map<string, RelationMetadata>,
  mode: "create" | "edit" | "detail"
) {
  const shape: Record<string, z.ZodTypeAny> = {};
  for (const field of fields) {
    if (field.name === "id" || (field.read_only && mode === "create")) {
      continue;
    }
    const kind = resolveFieldKind(field, relationsByName.get(field.name));
    const isRequired = Boolean(field.required && !field.read_only && kind !== "boolean");
    const checkRequired = (val: unknown, ctx: z.RefinementCtx): boolean => {
      if (!isRequired) return false;
      const empty =
        val === undefined ||
        val === null ||
        val === "" ||
        (typeof val === "string" && val.trim() === "") ||
        (Array.isArray(val) && val.length === 0);
      if (empty) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          message: `${field.label || field.name} is required`,
        });
        return true;
      }
      return false;
    };
    if (kind === "json") {
      shape[field.name] = z
        .any()
        .superRefine((val, ctx) => {
          if (checkRequired(val, ctx)) return;
          if (isInvalidJsonDraft(val)) {
            ctx.addIssue({
              code: z.ZodIssueCode.custom,
              message: `Must be valid JSON (${val.error})`,
            });
          }
        })
        .optional();
    } else if (kind === "number") {
      const isInt = isIntegerField(field);
      const isDec = isDecimalField(field);
      shape[field.name] = z
        .any()
        .superRefine((val, ctx) => {
          if (checkRequired(val, ctx)) return;
          if (val === undefined || val === null || val === "") return;
          let numericVal: number | undefined;
          if (typeof val === "number") {
            if (!Number.isFinite(val)) {
              ctx.addIssue({
                code: z.ZodIssueCode.custom,
                message: "Must be a valid number",
              });
              return;
            }
            if (isInt && !Number.isInteger(val)) {
              ctx.addIssue({
                code: z.ZodIssueCode.custom,
                message: "Must be an integer",
              });
              return;
            }
            numericVal = val;
          } else if (typeof val === "string") {
            const trimmed = val.trim();
            if (isInt) {
              if (!INT_RE.test(trimmed)) {
                ctx.addIssue({
                  code: z.ZodIssueCode.custom,
                  message: "Must be an integer",
                });
                return;
              }
              numericVal = Number(trimmed);
            } else if (isDec) {
              if (!DEC_RE.test(trimmed)) {
                ctx.addIssue({
                  code: z.ZodIssueCode.custom,
                  message: "Must be a valid decimal number",
                });
                return;
              }
              numericVal = Number(trimmed);
            } else {
              const parsed = Number(trimmed);
              if (!Number.isFinite(parsed)) {
                ctx.addIssue({
                  code: z.ZodIssueCode.custom,
                  message: "Must be a valid number",
                });
                return;
              }
              numericVal = parsed;
            }
          }
          if (numericVal !== undefined && Number.isFinite(numericVal)) {
            if (field.min_value !== undefined && numericVal < field.min_value) {
              ctx.addIssue({
                code: z.ZodIssueCode.custom,
                message: `Must be at least ${field.min_value}`,
              });
            }
            if (field.max_value !== undefined && numericVal > field.max_value) {
              ctx.addIssue({
                code: z.ZodIssueCode.custom,
                message: `Must be at most ${field.max_value}`,
              });
            }
          }
        })
        .optional();
    } else {
      shape[field.name] = z
        .any()
        .superRefine((val, ctx) => {
          if (checkRequired(val, ctx)) return;
          if (typeof val !== "string" || val === "") return;
          if (field.min_length !== undefined && val.length < field.min_length) {
            ctx.addIssue({
              code: z.ZodIssueCode.custom,
              message: `Must be at least ${field.min_length} characters`,
            });
          }
          if (field.max_length !== undefined && val.length > field.max_length) {
            ctx.addIssue({
              code: z.ZodIssueCode.custom,
              message: `Must be at most ${field.max_length} characters`,
            });
          }
          if (kind === "email" && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(val)) {
            ctx.addIssue({
              code: z.ZodIssueCode.custom,
              message: "Enter a valid email address",
            });
          }
          if (kind === "url") {
            try {
              const parsed = new URL(val);
              if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
                ctx.addIssue({
                  code: z.ZodIssueCode.custom,
                  message: "Enter a valid http(s) URL",
                });
              }
            } catch {
              ctx.addIssue({
                code: z.ZodIssueCode.custom,
                message: "Enter a valid URL",
              });
            }
          }
        })
        .optional();
    }
  }
  return z.object(shape).passthrough();
}

interface UseRecordFormParams {
  modelName: string;
  objectId: string;
  mode: "create" | "edit" | "detail";
  isExisting: boolean;
  readOnly: boolean;
  metadata: Metadata | undefined;
  objectData: Record<string, any> | undefined;
  inlineChangeCount: number;
  resetInlineData: () => void;
  persistInlineRelations: (parentId: string | number) => Promise<void>;
  onNavigateList: () => void;
  onNavigateEdit?: (createdId: string | number) => void;
  onBeforeCreateInlineFailRedirect?: (
    createdId: string | number,
    recovery: PendingInlineRecovery
  ) => void;
  initialFormErrors?: string[];
}

/**
 * Manages record form initialization, dirty tracking, validation error mapping, and submission.
 */
export function useRecordForm({
  modelName,
  objectId,
  mode,
  isExisting,
  readOnly,
  metadata,
  objectData,
  inlineChangeCount,
  resetInlineData,
  persistInlineRelations,
  onNavigateList,
  onNavigateEdit,
  onBeforeCreateInlineFailRedirect,
  initialFormErrors,
}: UseRecordFormParams) {
  const { toast } = useToast();
  const formRef = useRef<HTMLFormElement>(null);
  const bypassBlockRef = useRef(false);
  const savingRef = useRef(false);
  const createdParentIdRef = useRef<string | number | null>(null);
  const initializedKeyRef = useRef<string | null>(null);
  const recordKey = `${modelName}:${mode}:${objectId}`;
  const prevRecordKeyRef = useRef(recordKey);

  const [baselineData, setBaselineData] = useState<
    Record<string, any> | undefined
  >(undefined);
  const [serverUpdateAvailable, setServerUpdateAvailable] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [serverFieldErrors, setServerFieldErrors] = useState<
    Record<string, string[]>
  >({});
  const [formErrors, setFormErrors] = useState<string[]>(
    () => initialFormErrors ?? []
  );
  const [collapsedOverrides, setCollapsedOverrides] = useState<
    Record<string, boolean>
  >({});
  const [showExitDialog, setShowExitDialog] = useState(false);

  const createMutation = useCreateObject(modelName);
  const updateMutation = useUpdateObject(modelName);

  const relationsByName = useMemo(
    () =>
      new Map(
        (metadata?.relations ?? []).map((rel) => [rel.name, rel])
      ),
    [metadata?.relations]
  );

  const recordSchema = useMemo(
    () => buildRecordSchema(metadata?.fields ?? [], relationsByName, mode),
    [metadata?.fields, relationsByName, mode]
  );

  const form = useForm<Record<string, any>>({
    resolver: zodResolver(recordSchema),
    defaultValues: {},
  });

  useEffect(() => {
    if (prevRecordKeyRef.current !== recordKey) {
      prevRecordKeyRef.current = recordKey;
      initializedKeyRef.current = null;
      createdParentIdRef.current = null;
      bypassBlockRef.current = false;
      setBaselineData(undefined);
      setServerUpdateAvailable(false);
      setServerFieldErrors({});
      setFormErrors(initialFormErrors ?? []);
      setCollapsedOverrides({});
      setShowExitDialog(false);
      form.clearErrors();
      form.reset({});
    }

    if (isExisting && objectData) {
      if (initializedKeyRef.current !== recordKey) {
        initializedKeyRef.current = recordKey;
        setBaselineData(objectData);
        setServerUpdateAvailable(false);
        form.reset(objectData);
      } else if (baselineData !== undefined && objectData !== baselineData) {
        // Background refetch: check whether the server copy actually changed.
        const serverDiffers =
          JSON.stringify(objectData) !== JSON.stringify(baselineData);
        if (serverDiffers) {
          const currentChanges = changedFields(
            baselineData,
            form.getValues(),
            metadata?.fields ?? []
          );
          // Inline rows live outside the parent form, so only unsaved parent
          // fields decide whether adopting the server copy would lose input.
          const hasLocalEdits = Object.keys(currentChanges).length > 0;
          if (hasLocalEdits) {
            // Keep unsaved user input intact and notify the user.
            setServerUpdateAvailable(true);
          } else {
            setBaselineData(objectData);
            setServerUpdateAvailable(false);
            form.reset(objectData);
          }
        }
      }
    } else if (
      mode === "create" &&
      metadata &&
      initializedKeyRef.current !== recordKey
    ) {
      initializedKeyRef.current = recordKey;
      const defaults = createDefaults(metadata.fields);
      setBaselineData(defaults);
      form.reset({ ...defaults });
    }
  }, [
    recordKey,
    isExisting,
    mode,
    objectData,
    metadata,
    baselineData,
    initialFormErrors,
    form,
  ]);

  const watchedValues = form.watch();

  const effectiveBaseline = baselineData ?? (isExisting ? objectData : {});

  const changedMap = metadata
    ? changedFields(effectiveBaseline, watchedValues, metadata.fields ?? [])
    : {};

  const changedFieldNames = new Set(Object.keys(changedMap));

  const dirtyCount = changedFieldNames.size + inlineChangeCount;
  const isDirty = dirtyCount > 0;

  const mergedFieldErrors = useMemo(() => {
    const out: Record<string, string[]> = { ...serverFieldErrors };
    for (const [key, err] of Object.entries(form.formState.errors)) {
      const msg = typeof err?.message === "string" ? err.message : undefined;
      if (msg && !out[key]) {
        out[key] = [msg];
      }
    }
    return out;
  }, [serverFieldErrors, form.formState.errors]);

  const displayedFormErrors = useMemo(() => {
    const errors = [...formErrors];
    const renderedFieldNames = new Set(
      metadata?.fields
        ?.filter((f) => !(f.name === "id" || (f.read_only && mode === "create")))
        ?.map((f) => f.name) ?? []
    );
    for (const [key, msgs] of Object.entries(mergedFieldErrors)) {
      if (!renderedFieldNames.has(key)) {
        for (const msg of msgs) {
          errors.push(`${key}: ${msg}`);
        }
      }
    }
    return errors;
  }, [formErrors, mergedFieldErrors, metadata?.fields, mode]);

  const sections = useMemo(
    () =>
      buildFieldSections(
        metadata?.fields ?? [],
        metadata?.fieldsets,
        mode
      ),
    [metadata?.fields, metadata?.fieldsets, mode]
  );

  const isSubmitting =
    isSaving || createMutation.isPending || updateMutation.isPending;

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "s") {
        if (e.defaultPrevented) return;
        if (document.querySelector('[role="dialog"], [role="alertdialog"]')) {
          return;
        }
        if (readOnly || isSubmitting || savingRef.current) return;
        if (isExisting && dirtyCount === 0) return;
        e.preventDefault();
        formRef.current?.requestSubmit();
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [readOnly, isSubmitting, isExisting, dirtyCount]);

  const expandSectionsWithErrors = useCallback(
    (errorKeys: string[]) => {
      const keySet = new Set(errorKeys);
      const toExpand: Record<string, boolean> = {};
      for (const sec of sections) {
        if (sec.fields.some((f) => keySet.has(f.name))) {
          toExpand[sec.id] = false;
        }
      }
      if (Object.keys(toExpand).length > 0) {
        setCollapsedOverrides((prev) => ({ ...prev, ...toExpand }));
      }
    },
    [sections]
  );

  const focusFirstInvalidField = useCallback(
    (errorKeys: string[]) => {
      if (errorKeys.length === 0) return;
      const keySet = new Set(errorKeys);
      let firstKey: string | undefined;
      for (const sec of sections) {
        const match = sec.fields.find((f) => keySet.has(f.name));
        if (match) {
          firstKey = match.name;
          break;
        }
      }
      firstKey = firstKey ?? errorKeys[0];
      if (!firstKey) return;

      const focusTarget = () => {
        const byId = document.getElementById(firstKey!);
        const target =
          byId ??
          (document.querySelector(
            `[data-testid="field-${firstKey}"] input, [data-testid="field-${firstKey}"] textarea, [data-testid="field-${firstKey}"] select, [data-testid="field-${firstKey}"] button`
          ) as HTMLElement | null);
        if (target) {
          if (typeof target.scrollIntoView === "function") {
            target.scrollIntoView({ behavior: "smooth", block: "center" });
          }
          if (typeof target.focus === "function") {
            target.focus();
          }
        }
      };

      // Defer one tick so newly expanded collapsed sections are in the DOM.
      setTimeout(focusTarget, 0);
    },
    [sections]
  );

  const toggleSectionCollapse = (
    sectionId: string,
    defaultCollapsed: boolean
  ) => {
    setCollapsedOverrides((prev) => ({
      ...prev,
      [sectionId]: !(prev[sectionId] ?? defaultCollapsed),
    }));
  };

  const onValidSubmit = async (values: Record<string, any>) => {
    if (readOnly || savingRef.current) return;
    savingRef.current = true;
    setIsSaving(true);
    setServerFieldErrors({});
    setFormErrors([]);

    let createdIdInThisSave: string | number | null =
      createdParentIdRef.current;

    try {
      if (mode === "create" && createdIdInThisSave === null) {
        const created = await createMutation.mutateAsync(values);
        const createdId =
          created?.id ?? created?.ID ?? created?.Id ?? created?.pk;
        const hasCreatedId =
          createdId !== undefined && createdId !== null && createdId !== "";
        if (hasCreatedId) {
          createdIdInThisSave = createdId;
          createdParentIdRef.current = createdId;
          await persistInlineRelations(createdId);
        }
        if (!hasCreatedId && inlineChangeCount > 0) {
          // Without the new id the inline rows cannot be linked to the parent.
          toast({
            title: `${metadata?.verbose_name} created, but inline items were not saved`,
            description:
              "The server response did not include the new record's id. Open the record and add the inline items again.",
            variant: "destructive",
          });
        } else {
          toast({
            title: "Success",
            description: `${metadata?.verbose_name} created successfully`,
          });
        }
      } else if (mode === "create" && createdIdInThisSave !== null) {
        // Parent already created in an earlier attempt where inline failed;
        // update only changed fields if any, then retry inline persistence.
        const changes = changedFields(
          effectiveBaseline,
          values,
          metadata?.fields ?? []
        );
        if (Object.keys(changes).length > 0) {
          await updateMutation.mutateAsync({
            id: createdIdInThisSave,
            data: changes,
          });
          // The parent is saved; a retry after an inline failure must not resend it.
          setBaselineData(values);
        }
        await persistInlineRelations(createdIdInThisSave);
        toast({
          title: "Success",
          description: `${metadata?.verbose_name} updated successfully`,
        });
      } else {
        const changes = changedFields(
          effectiveBaseline,
          values,
          metadata?.fields ?? []
        );
        if (Object.keys(changes).length > 0) {
          await updateMutation.mutateAsync({ id: objectId, data: changes });
          // The parent is saved; a retry after an inline failure must not resend it.
          setBaselineData(values);
        }
        await persistInlineRelations(objectId);
        toast({
          title: "Success",
          description: `${metadata?.verbose_name} updated successfully`,
        });
      }
      bypassBlockRef.current = true;
      createdParentIdRef.current = null;
      setBaselineData(values);
      setServerUpdateAvailable(false);
      form.reset(values);
      onNavigateList();
    } catch (error) {
      if (error instanceof InlinePersistError) {
        const inlineErrors = [error.message];
        setFormErrors(inlineErrors);
        toast({
          title:
            mode === "create" && createdIdInThisSave !== null
              ? "Record created, but inline items failed"
              : "Could not save inline items",
          description: error.message,
          variant: "destructive",
        });

        if (mode === "create" && createdIdInThisSave !== null) {
          bypassBlockRef.current = true;
          onBeforeCreateInlineFailRedirect?.(createdIdInThisSave, {
            inlineData: error.inlineData,
            inlineRowKeys: error.inlineRowKeys,
            inlineRowErrors: error.rowErrors,
            formErrors: inlineErrors,
          });
          onNavigateEdit?.(createdIdInThisSave);
        }
      } else {
        const info = parseApiError(
          error,
          "Failed to save changes. Please try again."
        );
        const fieldErrorKeys = Object.keys(info.fieldErrors);
        setServerFieldErrors(info.fieldErrors);
        const nextFormErrors =
          info.formErrors.length > 0
            ? info.formErrors
            : fieldErrorKeys.length === 0
              ? [info.message]
              : [];
        setFormErrors(nextFormErrors);
        for (const [key, msgs] of Object.entries(info.fieldErrors)) {
          form.setError(key, { type: "server", message: msgs.join(", ") });
        }
        if (fieldErrorKeys.length > 0) {
          expandSectionsWithErrors(fieldErrorKeys);
          focusFirstInvalidField(fieldErrorKeys);
        }
        toast({
          title: "Could not save",
          description: formatApiError(info),
          variant: "destructive",
        });
      }
    } finally {
      savingRef.current = false;
      setIsSaving(false);
    }
  };

  const onInvalidSubmit = (errors: Record<string, any>) => {
    const errorKeys = Object.keys(errors);
    expandSectionsWithErrors(errorKeys);
    focusFirstInvalidField(errorKeys);
    toast({
      title: "Invalid form input",
      description: "Please fix the highlighted fields.",
      variant: "destructive",
    });
  };

  const handleFieldChange = (name: string, value: any) => {
    if (readOnly) return;
    form.setValue(name, value, { shouldDirty: true, shouldTouch: true });
    form.clearErrors(name);
    if (serverFieldErrors[name]) {
      setServerFieldErrors((prev) => {
        const next = { ...prev };
        delete next[name];
        return next;
      });
    }
  };

  const handleDiscard = () => {
    form.reset(effectiveBaseline ?? {});
    resetInlineData();
    setServerFieldErrors({});
    setFormErrors([]);
  };

  const reloadFromServer = () => {
    if (!objectData) return;
    setBaselineData(objectData);
    setServerUpdateAvailable(false);
    form.reset(objectData);
    resetInlineData();
    setServerFieldErrors({});
    setFormErrors([]);
  };

  const handleCancelCreate = () => {
    if (isDirty) {
      setShowExitDialog(true);
    } else {
      onNavigateList();
    }
  };

  const confirmLeave = () => {
    bypassBlockRef.current = true;
    onNavigateList();
  };

  return {
    form,
    formRef,
    bypassBlockRef,
    confirmLeave,
    relationsByName,
    sections,
    collapsedOverrides,
    toggleSectionCollapse,
    watchedValues,
    changedFieldNames,
    dirtyCount,
    isDirty,
    isSubmitting,
    serverUpdateAvailable,
    reloadFromServer,
    mergedFieldErrors,
    displayedFormErrors,
    showExitDialog,
    setShowExitDialog,
    submitForm: form.handleSubmit(onValidSubmit, onInvalidSubmit),
    handleFieldChange,
    handleDiscard,
    handleCancelCreate,
  };
}
