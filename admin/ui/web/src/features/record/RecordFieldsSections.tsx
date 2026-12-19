import type { FormEventHandler, RefObject } from "react";
import type { FieldMetadata, Metadata, RelationMetadata } from "../../api/types";
import { Button } from "../../components/ui/button";
import { FieldRenderer } from "../../components/form/FieldRenderer";
import { InlineRelations } from "../../components/form/InlineRelations";
import { formField } from "../../components/form/create-defaults";
import type { InlineRelationDetail } from "../../components/form/types";
import { useUIComponent } from "../../hooks/useUIComponent";
import type { InlineErrorsByRelation } from "./useInlineRelations";
import { RecordSaveBar } from "./RecordSaveBar";
import { RecordSectionCard } from "./RecordSectionCard";
import type { FieldSection } from "./sections";

interface RecordFieldsSectionsProps {
  formRef: RefObject<HTMLFormElement | null>;
  onSubmit: FormEventHandler<HTMLFormElement>;
  metadata: Metadata;
  mode: "create" | "edit" | "detail";
  objectId?: string;
  readOnly: boolean;
  isDetailView?: boolean;
  sections: FieldSection[];
  collapsedOverrides: Record<string, boolean>;
  onToggleCollapse: (sectionId: string, defaultCollapsed: boolean) => void;
  values: Record<string, any>;
  changedFieldNames: Set<string>;
  fieldErrors: Record<string, string[]>;
  displayedFormErrors: string[];
  serverUpdateAvailable?: boolean;
  onReloadFromServer?: () => void;
  relationsByName: Map<string, RelationMetadata>;
  onFieldChange: (name: string, value: any) => void;
  inlineRelationDetails: InlineRelationDetail[];
  inlineMetadataQueries: any[];
  inlineData: Record<string, any[]>;
  inlineRowKeys?: Record<string, string[]>;
  inlineRowErrors?: InlineErrorsByRelation;
  inlineTotalCounts?: Record<string, number>;
  onUpdateInlineRow: (
    relationName: string,
    rowIndex: number,
    fieldName: string,
    value: any
  ) => void;
  onAddInlineRow: (relationName: string) => void;
  onRemoveInlineRow: (relationName: string, rowIndex: number) => void;
  dirtyCount: number;
  isSubmitting: boolean;
  onDiscard: () => void;
  onCancel: () => void;
}

/**
 * Renders the record form sections, UI overrides, inline relations, and save bar.
 */
export function RecordFieldsSections({
  formRef,
  onSubmit,
  metadata,
  mode,
  objectId,
  readOnly,
  isDetailView = false,
  sections,
  collapsedOverrides,
  onToggleCollapse,
  values,
  changedFieldNames,
  fieldErrors,
  displayedFormErrors,
  serverUpdateAvailable = false,
  onReloadFromServer,
  relationsByName,
  onFieldChange,
  inlineRelationDetails,
  inlineMetadataQueries,
  inlineData,
  inlineRowKeys,
  inlineRowErrors,
  inlineTotalCounts,
  onUpdateInlineRow,
  onAddInlineRow,
  onRemoveInlineRow,
  dirtyCount,
  isSubmitting,
  onDiscard,
  onCancel,
}: RecordFieldsSectionsProps) {
  const FormFooter = useUIComponent(
    metadata.ui_overrides?.["form.footer"] || "",
    "div"
  );
  const FormBody = useUIComponent(
    metadata.ui_overrides?.["form.body"] || "",
    null as any
  );

  const renderOverrideField = (field: FieldMetadata) => {
    const errors = fieldErrors[field.name];
    const errorId = errors?.length ? `${field.name}-error` : undefined;
    const helpId = field.help_text ? `${field.name}-help` : undefined;
    const describedBy = [errorId, helpId].filter(Boolean).join(" ") || undefined;

    return (
      <FieldRenderer
        field={formField(field, mode)}
        value={values[field.name]}
        onChange={(val: any) => onFieldChange(field.name, val)}
        relation={relationsByName.get(field.name)}
        mode={mode}
        overrideKey={metadata.ui_overrides?.[`field.${field.name}`]}
        metadata={metadata}
        readOnly={readOnly}
        invalid={Boolean(errors?.length)}
        describedBy={describedBy}
      />
    );
  };

  return (
    <form ref={formRef} onSubmit={onSubmit} noValidate className="space-y-5">
      {serverUpdateAvailable && onReloadFromServer && (
        <div
          role="status"
          data-testid="server-update-notice"
          className="flex flex-wrap items-center justify-between gap-3 rounded-md border border-warning/30 bg-warning-surface px-4 py-2.5 text-body text-foreground"
        >
          <span>This record changed on the server.</span>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={onReloadFromServer}
          >
            Reload
          </Button>
        </div>
      )}

      {displayedFormErrors.length > 0 && (
        <div
          role="alert"
          data-testid="form-errors"
          className="rounded-md border border-danger/30 bg-danger-surface px-4 py-3 text-body text-danger"
        >
          <ul className="list-disc space-y-1 pl-5">
            {displayedFormErrors.map((msg) => (
              <li key={msg}>{msg}</li>
            ))}
          </ul>
        </div>
      )}

      {FormBody ? (
        <section
          id="section-details"
          aria-labelledby="section-details-heading"
          data-record-section
          className="rounded-lg border border-border bg-surface-2 p-5"
        >
          <h2
            id="section-details-heading"
            className="mb-4 font-display text-lead font-semibold text-foreground"
          >
            Details
          </h2>
          {/* eslint-disable-next-line react-hooks/static-components -- useUIComponent returns a stable registry ref */}
          <FormBody
            fields={metadata.fields.map((field) => formField(field, mode))}
            formData={values}
            errors={fieldErrors}
            onChange={onFieldChange}
            renderField={renderOverrideField}
            metadata={metadata}
            mode={mode}
          />
        </section>
      ) : (
        sections.map((section) => {
          const isCollapsed =
            collapsedOverrides[section.id] ?? section.collapsed;
          return (
            <RecordSectionCard
              key={section.id}
              section={section}
              isCollapsed={isCollapsed}
              onToggleCollapse={(id) =>
                onToggleCollapse(id, section.collapsed)
              }
              values={values}
              changedFieldNames={changedFieldNames}
              fieldErrors={fieldErrors}
              relationsByName={relationsByName}
              metadata={metadata}
              mode={mode}
              readOnly={readOnly}
              isDetailView={isDetailView}
              onChange={onFieldChange}
            />
          );
        })
      )}

      {inlineRelationDetails.length > 0 && (
        <InlineRelations
          details={inlineRelationDetails}
          metaQueries={inlineMetadataQueries}
          inlineData={inlineData}
          inlineRowKeys={inlineRowKeys}
          inlineRowErrors={inlineRowErrors}
          inlineTotalCounts={inlineTotalCounts}
          objectId={objectId}
          mode={mode}
          readOnly={readOnly}
          onUpdateRow={onUpdateInlineRow}
          onAddRow={onAddInlineRow}
          onRemoveRow={onRemoveInlineRow}
        />
      )}

      {/* eslint-disable-next-line react-hooks/static-components -- useUIComponent returns a stable registry ref */}
      <FormFooter />

      {!readOnly && (
        <RecordSaveBar
          mode={mode}
          verboseName={metadata.verbose_name}
          dirtyCount={dirtyCount}
          isSubmitting={isSubmitting}
          onDiscard={onDiscard}
          onCancel={onCancel}
          onSave={() => formRef.current?.requestSubmit()}
        />
      )}
    </form>
  );
}
