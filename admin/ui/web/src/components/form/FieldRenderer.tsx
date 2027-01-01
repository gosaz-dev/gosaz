import React, { useSyncExternalStore } from "react";
import { Input } from "../ui/input";
import { DateInput } from "../ui/date-input";
import { SearchableSelect } from "../ui/searchable-select";
import { Switch } from "../ui/switch";
import { Button } from "../ui/button";
import { useUIComponent } from "../../hooks/useUIComponent";
import {
  fromDateInput,
  fromDateTimeLocal,
  toDateInput,
  toDateTimeLocal,
} from "./datetime";
import {
  isDecimalField,
  isIntegerField,
  parseNumberInputValue,
  resolveFieldKind,
} from "./resolve-field-kind";
import { JsonFieldEditor } from "./JsonFieldEditor";
import { M2MFieldEditor } from "./M2MFieldEditor";
import type { FieldRendererProps } from "./types";
import {
  getFieldEditor,
  subscribeFieldEditors,
} from "../../lib/extensions/api";
import { cn } from "../../lib/utils";

const INPUT_CLS =
  "rounded border-border-strong bg-surface-2 text-body focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/25 focus-visible:border-primary read-only:border-border-subtle read-only:bg-surface-sunken/70 read-only:text-foreground/80 disabled:border-border-subtle disabled:bg-surface-sunken/70 disabled:text-foreground/75 disabled:opacity-85 transition-colors";
const TEXTAREA_CLS =
  "flex min-h-[110px] w-full rounded border border-border-strong bg-surface-2 px-3 py-2 text-body ring-offset-background placeholder:text-subtle-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/25 focus-visible:border-primary disabled:cursor-not-allowed disabled:border-border-subtle disabled:bg-surface-sunken/70 disabled:text-foreground/75 disabled:opacity-85 transition-colors";
const SELECT_CLS =
  "flex h-9 w-full rounded border border-border-strong bg-surface-2 px-3 py-1.5 text-body ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/25 focus-visible:border-primary disabled:cursor-not-allowed disabled:border-border-subtle disabled:bg-surface-sunken/70 disabled:text-foreground/75 disabled:opacity-85 transition-colors";
const BOOL_BOX_CLS =
  "flex items-center gap-3 rounded border border-border bg-surface-1 px-3 py-2 transition-colors";

// Override slot for a single field. Extracted as a component so the
// useUIComponent hook call has a stable call order (calling it inside
// renderField would violate the Rules of Hooks as field counts change).
export function FieldOverride({
  overrideKey,
  field,
  value,
  onChange,
  metadata,
  readOnly = false,
}: {
  overrideKey: string;
  field: any;
  value: any;
  onChange: (val: any) => void;
  metadata: any;
  readOnly?: boolean;
}) {
  const CustomField = useUIComponent(overrideKey, null as any);
  if (!CustomField) return null;
  return (
    // eslint-disable-next-line react-hooks/static-components -- useUIComponent returns a stable registry ref
    <CustomField
      field={field}
      value={value}
      onChange={onChange}
      metadata={metadata}
      readOnly={readOnly}
    />
  );
}

export function FieldRenderer({
  field,
  value,
  onChange,
  relation,
  mode,
  overrideKey,
  metadata,
  readOnly = false,
  invalid = false,
  describedBy,
}: FieldRendererProps) {
  if (field.read_only && mode === "create") return null;

  const fieldOverride = overrideKey;
  const isReadOnly = Boolean(field.read_only || readOnly);
  const customFieldEditor = useSyncExternalStore(
    subscribeFieldEditors,
    () => (metadata?.name ? getFieldEditor(metadata.name, field.name) : undefined),
    () => undefined
  );

  if (fieldOverride) {
    return (
      <FieldOverride
        overrideKey={fieldOverride}
        field={field}
        value={value}
        onChange={(val: any) => onChange(val)}
        metadata={metadata}
        readOnly={isReadOnly}
      />
    );
  }

  if (customFieldEditor) {
    const safeOnChange = (next: any) => {
      if (
        next &&
        typeof next === "object" &&
        "target" in next &&
        typeof next.preventDefault === "function"
      ) {
        onChange(next.target?.value);
        return;
      }
      onChange(next);
    };
    return React.createElement(customFieldEditor, {
      field,
      value,
      onChange: safeOnChange,
      relation,
      mode,
      metadata,
      readOnly: isReadOnly,
      disabled: isReadOnly,
      invalid,
      describedBy,
    });
  }

  if (field.upload_supported === false) {
    const isEmpty =
      value === null ||
      value === undefined ||
      value === "" ||
      (typeof value === "string" && value.trim() === "");
    const displayValue = isEmpty ? "—" : String(value);

    return (
      <div className="space-y-1">
        <p className="text-body">{displayValue}</p>
        <p className="text-meta text-muted-foreground">
          File uploads are not supported by the admin. Set this value in code or through your own upload endpoint.
        </p>
      </div>
    );
  }

  const ariaProps = {
    "aria-invalid": invalid ? (true as const) : undefined,
    "aria-describedby": describedBy || undefined,
    "aria-required": field.required ? (true as const) : undefined,
  };

  const kind = resolveFieldKind(field, relation);

  switch (kind) {
    case "boolean":
      return (
        <div className={BOOL_BOX_CLS}>
          <Switch
            id={field.name}
            checked={!!value}
            onCheckedChange={(checked) => onChange(checked)}
            disabled={isReadOnly}
            {...ariaProps}
          />
          <label
            htmlFor={field.name}
            className="text-body font-medium leading-none cursor-pointer select-none"
          >
            {field.label}
          </label>
        </div>
      );

    case "textarea":
      return (
        <textarea
          id={field.name}
          value={value ?? ""}
          onChange={(e) => onChange(e.target.value)}
          className={TEXTAREA_CLS}
          required={field.required}
          disabled={isReadOnly}
          {...ariaProps}
        />
      );

    case "text":
    case "email":
    case "url":
    case "tel":
    case "color":
      return (
        <Input
          type={kind}
          id={field.name}
          value={value ?? ""}
          onChange={(e) => onChange(e.target.value)}
          className={INPUT_CLS}
          required={field.required}
          maxLength={field.max_length}
          minLength={field.min_length}
          disabled={isReadOnly}
          {...ariaProps}
        />
      );

    case "number": {
      const isInt = isIntegerField(field);
      const isDec = isDecimalField(field);
      const useTextNumeric = isInt || isDec;
      return (
        <Input
          type={useTextNumeric ? "text" : "number"}
          inputMode={isInt ? "numeric" : "decimal"}
          id={field.name}
          value={value ?? ""}
          onChange={(e) => onChange(parseNumberInputValue(e.target.value, field))}
          className={cn(INPUT_CLS, "font-mono tabular-nums")}
          required={field.required}
          min={!useTextNumeric ? field.min_value : undefined}
          max={!useTextNumeric ? field.max_value : undefined}
          step={!useTextNumeric ? "any" : undefined}
          disabled={isReadOnly}
          {...ariaProps}
        />
      );
    }

    case "date":
      return (
        <div className="flex items-center gap-1.5">
          <DateInput
            type="date"
            id={field.name}
            value={toDateInput(value)}
            onValueChange={(next) =>
              onChange(fromDateInput(next, !field.required))
            }
            className={INPUT_CLS}
            required={field.required}
            disabled={isReadOnly}
            {...ariaProps}
          />
          {!isReadOnly && (
            <>
              <Button
                type="button"
                variant="outline"
                size="sm"
                className="h-9 px-2.5 text-meta"
                onClick={() => {
                  const today = new Date().toISOString().slice(0, 10);
                  onChange(fromDateInput(today, !field.required));
                }}
              >
                Today
              </Button>
              {!field.required && Boolean(toDateInput(value)) && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="h-9 px-2 text-meta text-muted-foreground"
                  onClick={() => onChange(fromDateInput("", true))}
                >
                  Clear
                </Button>
              )}
            </>
          )}
        </div>
      );

    case "datetime":
      return (
        <div className="flex items-center gap-1.5">
          <DateInput
            type="datetime-local"
            step="1"
            id={field.name}
            value={toDateTimeLocal(value)}
            onValueChange={(next) =>
              onChange(fromDateTimeLocal(next, !field.required))
            }
            className={INPUT_CLS}
            required={field.required}
            disabled={isReadOnly}
            {...ariaProps}
          />
          {!isReadOnly && (
            <>
              <Button
                type="button"
                variant="outline"
                size="sm"
                className="h-9 px-2.5 text-meta"
                onClick={() => {
                  const now = new Date();
                  const pad = (n: number) => String(n).padStart(2, "0");
                  const local = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}T${pad(now.getHours())}:${pad(now.getMinutes())}:${pad(now.getSeconds())}`;
                  onChange(fromDateTimeLocal(local, !field.required));
                }}
              >
                Now
              </Button>
              {!field.required && Boolean(toDateTimeLocal(value)) && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="h-9 px-2 text-meta text-muted-foreground"
                  onClick={() => onChange(fromDateTimeLocal("", true))}
                >
                  Clear
                </Button>
              )}
            </>
          )}
        </div>
      );

    case "time":
      return (
        <Input
          type="time"
          id={field.name}
          value={value ?? ""}
          onChange={(e) => onChange(e.target.value)}
          className={cn(INPUT_CLS, "font-mono tabular-nums")}
          required={field.required}
          disabled={isReadOnly}
          {...ariaProps}
        />
      );

    case "choice":
      if (!field.choices?.length) {
        return (
          <Input
            id={field.name}
            value={value ?? ""}
            onChange={(e) => onChange(e.target.value)}
            className={INPUT_CLS}
            required={field.required}
            disabled={isReadOnly}
            {...ariaProps}
          />
        );
      }
      return (
        <select
          id={field.name}
          value={value ?? ""}
          onChange={(e) => onChange(e.target.value)}
          className={SELECT_CLS}
          required={field.required}
          disabled={isReadOnly}
          {...ariaProps}
        >
          <option value="">Select {field.label}</option>
          {field.choices?.map((choice: any) => (
            <option key={choice.value} value={choice.value}>
              {choice.label}
            </option>
          ))}
        </select>
      );

    case "password":
      return (
        <Input
          type="password"
          id={field.name}
          value={value ?? ""}
          onChange={(e) => onChange(e.target.value)}
          className={INPUT_CLS}
          required={field.required}
          autoComplete="new-password"
          disabled={isReadOnly}
          {...ariaProps}
        />
      );

    case "json":
      return (
        <JsonFieldEditor
          id={field.name}
          value={value}
          onChange={onChange}
          required={Boolean(field.required)}
          disabled={isReadOnly}
          invalid={invalid}
          describedBy={describedBy}
          className={cn(
            TEXTAREA_CLS,
            "min-h-[140px] bg-surface-sunken font-mono text-meta"
          )}
        />
      );

    case "fk":
      if (field.widget === "raw_id") {
        return (
          <Input
            id={field.name}
            type="text"
            inputMode="numeric"
            pattern="-?[0-9]+"
            value={(typeof value === "object" ? value?.id : value) ?? ""}
            onChange={(event) => {
              const rawValue = event.target.value;
              if (rawValue === "") {
                onChange(null);
                return;
              }
              onChange(parseNumberInputValue(rawValue, { ...field, type: isIntegerField(field) ? "int64" : field.type }));
            }}
            className={cn(INPUT_CLS, "font-mono tabular-nums")}
            required={field.required}
            disabled={isReadOnly}
            {...ariaProps}
          />
        );
      }
      return (
        <SearchableSelect
          id={field.name}
          model={field.related_model || relation?.related_model}
          requireSearch={field.widget === "autocomplete"}
          value={value}
          onChange={(val) => onChange(val)}
          placeholder={`Select ${field.label}...`}
          required={field.required}
          clearable={!field.required}
          disabled={isReadOnly}
          {...ariaProps}
        />
      );

    case "m2m":
      return (
        <M2MFieldEditor
          id={field.name}
          label={field.label}
          relatedModel={field.related_model || relation?.related_model}
          requireSearch={field.widget === "autocomplete"}
          value={value}
          onChange={onChange}
          readOnly={isReadOnly}
        />
      );

    default:
      return (
        <Input
          id={field.name}
          value={value ?? ""}
          onChange={(e) => onChange(e.target.value)}
          className={INPUT_CLS}
          required={field.required}
          disabled={isReadOnly}
          {...ariaProps}
        />
      );
  }
}
