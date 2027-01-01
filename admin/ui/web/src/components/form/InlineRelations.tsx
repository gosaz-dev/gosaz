import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { ChevronDown, ChevronRight, Loader2, Plus, X } from "lucide-react";
import { cn } from "../../lib/utils";
import { isRetryableError, parseApiError } from "../../api/errors";
import type { RelationMetadata } from "../../api/types";
import { Button } from "../ui/button";
import { EmptyValue } from "../ui/empty-state";
import { InlineFieldRenderer } from "./InlineFieldRenderer";
import { resolveFieldKind } from "./resolve-field-kind";
import type { InlineRelationDetail } from "./types";
import {
  resolveInlineRelationType,
  type InlineErrorsByRelation,
} from "../../features/record/useInlineRelations";
import { RecordDetailValue } from "../../features/record/RecordDetailValue";

export function getInlineFields(
  inlineMeta: any,
  inlineConfig: any,
  relatedField?: string,
  mode?: "create" | "edit" | "detail"
) {
  const allowedFields = inlineConfig?.fields?.length
    ? new Set(inlineConfig.fields)
    : null;
  return (inlineMeta?.fields ?? []).filter((field: any) => {
    if (field.name === "id") return false;
    if (relatedField && field.name === relatedField) return false;
    if (allowedFields && !allowedFields.has(field.name)) return false;
    if (field.read_only && mode === "create") return false;
    return true;
  });
}

interface InlineRelationsProps {
  details: InlineRelationDetail[];
  metaQueries: any[];
  inlineData: Record<string, any[]>;
  inlineRowKeys?: Record<string, string[]>;
  inlineRowErrors?: InlineErrorsByRelation;
  inlineTotalCounts?: Record<string, number>;
  objectId?: string;
  mode: "create" | "edit" | "detail";
  readOnly?: boolean;
  onUpdateRow: (
    relationName: string,
    rowIndex: number,
    fieldName: string,
    value: any
  ) => void;
  onAddRow: (relationName: string) => void;
  onRemoveRow: (relationName: string, rowIndex: number) => void;
}

export function InlineRelations({
  details,
  metaQueries,
  inlineData,
  inlineRowKeys,
  inlineRowErrors,
  inlineTotalCounts,
  objectId,
  mode,
  readOnly = false,
  onUpdateRow,
  onAddRow,
  onRemoveRow,
}: InlineRelationsProps) {
  const isDetailView = mode === "detail" || readOnly;
  const [collapsedByRel, setCollapsedByRel] = useState<Record<string, boolean>>({});

  return (
    <>
      {details.map((detail, index) => {
        const metaQuery = metaQueries[index];
        const inlineMeta = metaQuery?.data;
        const metaLoading = Boolean(metaQuery?.isLoading && !inlineMeta);
        const metaError = !inlineMeta
          ? metaQuery?.error ??
            (metaQuery?.isError
              ? new Error("Failed to load inline metadata.")
              : undefined)
          : undefined;
        const relationName = detail.relation.name;
        const rawRows = inlineData[relationName] ?? [];
        const rowKeys = inlineRowKeys?.[relationName] ?? [];
        const relErrors = inlineRowErrors?.[relationName] ?? {};
        const totalCount = inlineTotalCounts?.[relationName];
        const inlineLabel =
          detail.inlineConfig.label ||
          detail.relation.label ||
          detail.relation.name;
        const resolvedType = resolveInlineRelationType(
          detail.relation,
          detail.inlineConfig
        );
        const allowMultiple = resolvedType === "one_to_many";
        const inlineRows =
          !allowMultiple && rawRows.length === 0 && !isDetailView
            ? [{}]
            : rawRows;
        const inlineFields = getInlineFields(
          inlineMeta,
          detail.inlineConfig,
          detail.relatedField,
          mode
        );
        const inlineRelByName = new Map<string, RelationMetadata>(
          (inlineMeta?.relations ?? []).map((rel: RelationMetadata) => [
            rel.name,
            rel,
          ])
        );
        const sectionId = `section-inline-${relationName}`;
        const headingId = `${sectionId}-heading`;
        const bodyId = `${sectionId}-body`;
        const isCollapsed = Boolean(collapsedByRel[relationName]);
        const displayCount =
          typeof totalCount === "number" ? totalCount : rawRows.length;
        const isTruncated =
          typeof totalCount === "number" && totalCount > rawRows.length;

        return (
          <section
            key={relationName}
            id={sectionId}
            aria-labelledby={headingId}
            data-record-section
            className="rounded-lg border border-border bg-surface-2 scroll-mt-20"
          >
            <header
              className={cn(
                "flex flex-wrap items-center justify-between gap-3 px-5 py-3.5",
                !isCollapsed && "border-b border-border-subtle"
              )}
            >
              <div className="flex flex-wrap items-center gap-2.5 min-w-0">
                <h2 id={headingId} className="m-0">
                  <button
                    type="button"
                    aria-expanded={!isCollapsed}
                    aria-controls={bodyId}
                    onClick={() =>
                      setCollapsedByRel((prev) => ({
                        ...prev,
                        [relationName]: !prev[relationName],
                      }))
                    }
                    className="inline-flex items-center gap-2 rounded-sm text-left font-display text-lead font-semibold text-foreground hover:text-primary transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  >
                    {isCollapsed ? (
                      <ChevronRight
                        className="h-4 w-4 shrink-0 text-muted-foreground"
                        aria-hidden
                      />
                    ) : (
                      <ChevronDown
                        className="h-4 w-4 shrink-0 text-muted-foreground"
                        aria-hidden
                      />
                    )}
                    <span>{inlineLabel}</span>
                  </button>
                </h2>
                <span className="rounded-sm bg-surface-sunken px-1.5 py-0.5 font-mono text-micro tabular-nums text-subtle-foreground">
                  {displayCount}
                </span>
                <p className="text-meta text-muted-foreground">
                  {resolvedType === "one_to_one" ? "One-to-one" : "One-to-many"}
                </p>
              </div>
              {allowMultiple && !isDetailView && (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={metaLoading || Boolean(metaError)}
                  onClick={() => {
                    if (isCollapsed) {
                      setCollapsedByRel((prev) => ({
                        ...prev,
                        [relationName]: false,
                      }));
                    }
                    onAddRow(relationName);
                  }}
                  className="gap-1.5"
                >
                  <Plus className="h-3.5 w-3.5" aria-hidden />
                  Add {inlineLabel}
                </Button>
              )}
            </header>

            {!isCollapsed && <div id={bodyId} className="space-y-4 p-5">
              {metaLoading ? (
                <div
                  role="status"
                  aria-label={`Loading ${inlineLabel} fields`}
                  className="flex items-center gap-2 py-4 text-body text-muted-foreground"
                >
                  <Loader2
                    className="h-4 w-4 animate-spin text-muted-foreground"
                    aria-hidden
                  />
                  <span>Loading {inlineLabel} fields...</span>
                </div>
              ) : metaError ? (
                <div
                  role="alert"
                  className="flex flex-wrap items-center justify-between gap-3 rounded-md border border-danger/30 bg-danger-surface px-4 py-3 text-body text-danger"
                >
                  <span>
                    {
                      parseApiError(
                        metaError,
                        `Could not load fields for ${inlineLabel}.`
                      ).message
                    }
                  </span>
                  {typeof metaQuery?.refetch === "function" &&
                    isRetryableError(metaError) && (
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => metaQuery.refetch()}
                      >
                        Retry
                      </Button>
                    )}
                </div>
              ) : (
                <>
                  {isTruncated && (
                    <div
                      role="status"
                      className="flex flex-wrap items-center justify-between gap-2 rounded border border-border-subtle bg-surface-sunken px-3.5 py-2 text-meta text-muted-foreground"
                    >
                      <span className="font-mono tabular-nums">
                        Showing {rawRows.length} of {totalCount}
                      </span>
                      {detail.relatedModel && (
                        <Link
                          to="/$model"
                          params={{ model: detail.relatedModel }}
                          search={
                            detail.relatedField && objectId
                              ? ({ [detail.relatedField]: objectId } as any)
                              : undefined
                          }
                          className="font-medium text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-sm"
                        >
                          Open full list
                        </Link>
                      )}
                    </div>
                  )}

                  {inlineFields.length === 0 && (
                    <p className="text-body text-muted-foreground">
                      No editable fields configured for this inline relation.
                    </p>
                  )}

                  {inlineRows.length === 0 && (
                    <div className="rounded-md border border-dashed border-border-strong p-5 text-center text-body text-muted-foreground">
                      {isDetailView ? (
                        <EmptyValue />
                      ) : (
                        <>No {inlineLabel} added yet.</>
                      )}
                    </div>
                  )}

                  {inlineRows.map((row, rowIndex) => {
                    const rowKey =
                      rowKeys[rowIndex] ??
                      (row?.id != null
                        ? `id-${String(row.id)}`
                        : allowMultiple
                          ? `row-fallback-${rowIndex}`
                          : "single");
                    const rowError = relErrors[rowKey];

                    return (
                      <div
                        key={rowKey}
                        data-testid={`inline-row-${relationName}-${rowKey}`}
                        className="space-y-4 rounded-md border border-border-subtle bg-surface-1 p-4"
                      >
                        {allowMultiple && (
                          <div className="flex items-center justify-between">
                            <h3 className="text-body font-semibold text-foreground">
                              {inlineLabel}{" "}
                              <span className="font-mono text-meta tabular-nums text-muted-foreground">
                                #{rowIndex + 1}
                              </span>
                            </h3>
                            {!isDetailView && (
                              <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                aria-label={`Remove ${inlineLabel} ${rowIndex + 1}`}
                                onClick={() => onRemoveRow(relationName, rowIndex)}
                                className="h-7 w-7 p-0 text-muted-foreground hover:text-danger"
                              >
                                <X className="h-3.5 w-3.5" aria-hidden />
                              </Button>
                            )}
                          </div>
                        )}

                        {rowError && rowError.formErrors.length > 0 && (
                          <div
                            role="alert"
                            className="rounded border border-danger/30 bg-danger-surface px-3 py-2 text-meta text-danger"
                          >
                            {rowError.formErrors.join(", ")}
                          </div>
                        )}

                        {isDetailView ? (
                          <dl className="m-0 grid grid-cols-1 gap-x-5 gap-y-4 md:grid-cols-2">
                            {inlineFields.map((field: any) => (
                              <div key={field.name} className="space-y-1">
                                <dt className="text-meta font-medium text-muted-foreground">
                                  {field.label}
                                </dt>
                                <dd className="m-0 text-ui text-foreground">
                                  <RecordDetailValue
                                    field={field}
                                    value={row?.[field.name]}
                                    relation={inlineRelByName.get(field.name)}
                                    record={row}
                                  />
                                </dd>
                              </div>
                            ))}
                          </dl>
                        ) : (
                          <div className="grid grid-cols-1 gap-x-5 gap-y-4 md:grid-cols-2">
                            {inlineFields.map((field: any) => {
                              const fieldDomId = `${relationName}-${rowKey}-${field.name}`;
                              const fieldRelation = inlineRelByName.get(field.name);
                              const isBooleanKind =
                                resolveFieldKind(field, fieldRelation) === "boolean";
                              const fieldErrMsgs =
                                rowError?.fieldErrors?.[field.name];
                              const errorId = fieldErrMsgs?.length
                                ? `${fieldDomId}-error`
                                : undefined;
                              const helpId = field.help_text
                                ? `${fieldDomId}-help`
                                : undefined;
                              const describedBy =
                                [errorId, helpId].filter(Boolean).join(" ") ||
                                undefined;

                              return (
                                <div key={field.name} className="space-y-1.5">
                                  {isBooleanKind ? (
                                    <span className="flex items-center gap-1 text-meta font-medium text-foreground">
                                      <span>{field.label}</span>
                                      {field.required && !readOnly && (
                                        <span className="text-primary">*</span>
                                      )}
                                    </span>
                                  ) : (
                                    <label
                                      htmlFor={fieldDomId}
                                      className="flex items-center gap-1 text-meta font-medium text-foreground"
                                    >
                                      <span>{field.label}</span>
                                      {field.required && !readOnly && (
                                        <span className="text-primary">*</span>
                                      )}
                                    </label>
                                  )}
                                  <InlineFieldRenderer
                                    field={{
                                      ...field,
                                      read_only: Boolean(
                                        field.read_only || readOnly
                                      ),
                                      name: fieldDomId,
                                    }}
                                    value={row?.[field.name]}
                                    onChange={(val) =>
                                      onUpdateRow(
                                        relationName,
                                        rowIndex,
                                        field.name,
                                        val
                                      )
                                    }
                                    relation={fieldRelation}
                                    invalid={Boolean(fieldErrMsgs?.length)}
                                    describedBy={describedBy}
                                  />
                                  {fieldErrMsgs && fieldErrMsgs.length > 0 && (
                                    <p
                                      role="alert"
                                      id={errorId}
                                      className="text-meta font-medium text-danger"
                                    >
                                      {fieldErrMsgs.join(", ")}
                                    </p>
                                  )}
                                  {field.help_text && (
                                    <p
                                      id={helpId}
                                      className="text-meta text-muted-foreground"
                                    >
                                      {field.help_text}
                                    </p>
                                  )}
                                </div>
                              );
                            })}
                          </div>
                        )}
                      </div>
                    );
                  })}
                </>
              )}
            </div>}
          </section>
        );
      })}
    </>
  );
}
