import { Input } from "../ui/input";
import { Checkbox } from "../ui/checkbox";
import { SearchableSelect } from "../ui/searchable-select";
import { Switch } from "../ui/switch";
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
import type { InlineFieldRendererProps } from "./types";
import { cn } from "../../lib/utils";

const INPUT_CLS =
  "rounded border-border-strong bg-surface-2 text-body focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/20 focus-visible:border-primary transition-colors";
const TEXTAREA_CLS =
  "flex min-h-[100px] w-full rounded border border-border-strong bg-surface-2 px-3 py-2 text-body ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/20 focus-visible:border-primary disabled:cursor-not-allowed disabled:opacity-50 transition-colors";
const SELECT_CLS =
  "flex h-9 w-full rounded border border-border-strong bg-surface-2 px-3 py-1.5 text-body ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/20 focus-visible:border-primary disabled:cursor-not-allowed disabled:opacity-50 transition-colors";
const BOOL_BOX_CLS =
  "flex items-center gap-3 rounded border border-border bg-surface-2 px-3 py-2";

export function InlineFieldRenderer({
  field,
  value,
  onChange,
  relation,
  invalid = false,
  describedBy,
}: InlineFieldRendererProps) {
  const isReadOnly = Boolean(field.read_only);
  const isSwitchWidget =
    field.widget === "switch" || field.widget === "toggle";
  const ariaProps = {
    "aria-invalid": invalid ? (true as const) : undefined,
    "aria-describedby": describedBy || undefined,
    "aria-required": field.required ? (true as const) : undefined,
  };
  const kind = resolveFieldKind(field, relation);

  switch (kind) {
    case "boolean":
      if (isSwitchWidget) {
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
      }
      return (
        <div className={BOOL_BOX_CLS}>
          <Checkbox
            id={field.name}
            checked={!!value}
            onChange={(e) => onChange(e.target.checked)}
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
        <Input
          type="date"
          id={field.name}
          value={toDateInput(value)}
          onChange={(e) =>
            onChange(fromDateInput(e.target.value, !field.required))
          }
          className={cn(INPUT_CLS, "font-mono tabular-nums")}
          required={field.required}
          disabled={isReadOnly}
          {...ariaProps}
        />
      );
    case "datetime":
      return (
        <Input
          type="datetime-local"
          step="1"
          id={field.name}
          value={toDateTimeLocal(value)}
          onChange={(e) =>
            onChange(fromDateTimeLocal(e.target.value, !field.required))
          }
          className={cn(INPUT_CLS, "font-mono tabular-nums")}
          required={field.required}
          disabled={isReadOnly}
          {...ariaProps}
        />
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
          disabled={isReadOnly}
          autoComplete="new-password"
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
            "min-h-[120px] bg-surface-sunken font-mono text-meta"
          )}
        />
      );
    case "fk":
      return (
        <SearchableSelect
          id={field.name}
          model={relation?.related_model || field.related_model}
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
          relatedModel={relation?.related_model || field.related_model}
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
