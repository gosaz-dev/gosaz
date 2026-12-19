import { ChevronDown, ChevronRight } from "lucide-react";
import type { FieldMetadata, Metadata } from "../../api/types";
import { FieldRenderer } from "../../components/form/FieldRenderer";
import { formField } from "../../components/form/create-defaults";
import { resolveFieldKind } from "../../components/form/resolve-field-kind";
import { cn } from "../../lib/utils";
import { RecordDetailValue } from "./RecordDetailValue";
import type { FieldSection } from "./sections";

interface RecordSectionCardProps {
  section: FieldSection;
  isCollapsed: boolean;
  onToggleCollapse: (sectionId: string) => void;
  values: Record<string, any>;
  changedFieldNames: Set<string>;
  fieldErrors: Record<string, string[]>;
  relationsByName: Map<string, any>;
  metadata: Metadata;
  mode: "create" | "edit" | "detail";
  readOnly: boolean;
  isDetailView?: boolean;
  onChange: (fieldName: string, value: any) => void;
}

export function RecordSectionCard({
  section,
  isCollapsed,
  onToggleCollapse,
  values,
  changedFieldNames,
  fieldErrors,
  relationsByName,
  metadata,
  mode,
  readOnly,
  isDetailView = false,
  onChange,
}: RecordSectionCardProps) {
  const headingId = `${section.id}-heading`;
  const bodyId = `${section.id}-body`;
  const errorCount = section.fields.filter(
    (f) => (fieldErrors[f.name]?.length ?? 0) > 0
  ).length;

  return (
    <section
      id={section.id}
      aria-labelledby={headingId}
      data-record-section
      className="rounded-lg border border-border bg-surface-2 scroll-mt-20"
    >
      <header className="flex items-center justify-between gap-3 border-b border-border-subtle px-5 py-3.5">
        <div className="flex flex-wrap items-baseline gap-2.5 min-w-0">
          {section.collapsed ? (
            <button
              type="button"
              aria-expanded={!isCollapsed}
              aria-controls={bodyId}
              onClick={() => onToggleCollapse(section.id)}
              className="inline-flex items-center gap-2 text-left font-display text-lead font-semibold text-foreground hover:text-primary transition-colors"
            >
              {isCollapsed ? (
                <ChevronRight
                  className="h-4 w-4 text-muted-foreground"
                  aria-hidden
                />
              ) : (
                <ChevronDown
                  className="h-4 w-4 text-muted-foreground"
                  aria-hidden
                />
              )}
              <span id={headingId}>{section.title}</span>
            </button>
          ) : (
            <h2
              id={headingId}
              className="font-display text-lead font-semibold text-foreground"
            >
              {section.title}
            </h2>
          )}
          {section.description && (
            <p className="text-meta text-muted-foreground">
              {section.description}
            </p>
          )}
        </div>
        {errorCount > 0 && (
          <span className="rounded-sm bg-danger-surface px-1.5 py-0.5 font-mono text-micro text-danger">
            {errorCount} {errorCount === 1 ? "error" : "errors"}
          </span>
        )}
      </header>

      {!isCollapsed &&
        (isDetailView ? (
          <dl
            id={bodyId}
            className="m-0 grid grid-cols-1 gap-x-6 gap-y-5 p-5 md:grid-cols-2"
          >
            {section.fields.map((field: FieldMetadata) => {
              const relation = relationsByName.get(field.name);
              const kind = resolveFieldKind(field, relation);
              const isFullWidth =
                kind === "textarea" || kind === "json" || kind === "m2m";

              return (
                <div
                  key={field.name}
                  data-testid={`field-${field.name}`}
                  className={cn("space-y-1 min-w-0", isFullWidth && "md:col-span-2")}
                >
                  <dt className="text-meta font-medium text-muted-foreground">
                    {field.label}
                  </dt>
                  <dd className="m-0 text-ui text-foreground">
                    <RecordDetailValue
                      field={field}
                      value={values[field.name]}
                      relation={relation}
                      record={values}
                    />
                  </dd>
                </div>
              );
            })}
          </dl>
        ) : (
          <div
            id={bodyId}
            className="grid grid-cols-1 gap-x-5 gap-y-5 p-5 md:grid-cols-2"
          >
            {section.fields.map((field: FieldMetadata) => {
              const relation = relationsByName.get(field.name);
              const kind = resolveFieldKind(field, relation);
              const isFullWidth =
                kind === "textarea" || kind === "json" || kind === "m2m";
              const isChanged =
                mode !== "create" && changedFieldNames.has(field.name);
              const errors = fieldErrors[field.name];
              const effectiveField = formField(field, mode);
              const isBooleanKind = kind === "boolean";
              const errorId = errors?.length ? `${field.name}-error` : undefined;
              const helpId = field.help_text ? `${field.name}-help` : undefined;
              const describedBy =
                [errorId, helpId].filter(Boolean).join(" ") || undefined;

              return (
                <div
                  key={field.name}
                  data-testid={`field-${field.name}`}
                  className={cn(
                    "space-y-2 rounded-md p-2.5 -m-2.5 transition-colors",
                    isFullWidth && "md:col-span-2",
                    isChanged && "bg-changed",
                    errors?.length && "ring-1 ring-danger/40"
                  )}
                >
                  {!isBooleanKind ? (
                    <div className="flex items-center justify-between gap-2">
                      <label
                        htmlFor={field.name}
                        className="text-meta font-medium text-foreground"
                      >
                        {field.label}
                        {effectiveField.required && !readOnly && (
                          <span className="ml-1 text-primary">*</span>
                        )}
                      </label>
                      {isChanged && (
                        <span
                          data-testid={`edited-tag-${field.name}`}
                          className="rounded-sm bg-warning-surface px-1.5 py-0.5 text-micro font-semibold uppercase tracking-wider text-warning"
                        >
                          Edited
                        </span>
                      )}
                    </div>
                  ) : isChanged ? (
                    <div className="flex justify-end">
                      <span
                        data-testid={`edited-tag-${field.name}`}
                        className="rounded-sm bg-warning-surface px-1.5 py-0.5 text-micro font-semibold uppercase tracking-wider text-warning"
                      >
                        Edited
                      </span>
                    </div>
                  ) : null}

                  <FieldRenderer
                    field={effectiveField}
                    value={values[field.name]}
                    onChange={(val: any) => onChange(field.name, val)}
                    relation={relation}
                    mode={mode}
                    overrideKey={metadata.ui_overrides?.[`field.${field.name}`]}
                    metadata={metadata}
                    readOnly={readOnly}
                    invalid={Boolean(errors?.length)}
                    describedBy={describedBy}
                  />

                  {errors && errors.length > 0 && (
                    <p
                      role="alert"
                      id={errorId}
                      className="text-meta font-medium text-danger"
                    >
                      {errors.join(", ")}
                    </p>
                  )}

                  {field.help_text && (
                    <p
                      id={helpId}
                      className="text-meta text-muted-foreground leading-relaxed"
                    >
                      {field.help_text}
                    </p>
                  )}
                </div>
              );
            })}
          </div>
        ))}
    </section>
  );
}
