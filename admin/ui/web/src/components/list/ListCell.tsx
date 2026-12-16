import { Link, type useNavigate } from "@tanstack/react-router";
import type { FieldMetadata, RelationMetadata, Metadata } from "../../api/types";
import {
  fieldTypeKind,
  isDateFieldType,
  isNumericFieldType,
  isUnsetForeignKey,
} from "../../lib/field-types";
import { TableCell } from "../ui/table";
import { EmptyValue } from "../ui/empty-state";
import { StatusBadge, type StatusBadgeProps } from "../ui/status-badge";
import { CheckCircle, XCircle } from "lucide-react";
import { cn } from "../../lib/utils";

const SUCCESS_CHOICES = new Set([
  "active",
  "paid",
  "published",
  "completed",
  "approved",
  "open",
  "enabled",
  "fulfilled",
  "shipped",
  "verified",
]);

const WARNING_CHOICES = new Set([
  "pending",
  "processing",
  "draft",
  "paused",
  "in_review",
  "scheduled",
]);

const DANGER_CHOICES = new Set([
  "failed",
  "cancelled",
  "canceled",
  "refunded",
  "rejected",
  "disabled",
  "closed",
  "error",
  "expired",
]);

const INFO_CHOICES = new Set(["new", "in_progress", "queued", "trial"]);

const DATE_ONLY_RE = /^(\d{4})-(\d{2})-(\d{2})$/;
const ZERO_YEAR_RE = /^0001-\d{2}-\d{2}(?:$|[T\s])/;
const GO_ZERO_TIME_RE = /^0001-01-01T00:00:00(?:\.0+)?(?:Z|[+-]\d{2}:\d{2})$/;
const JSON_TRUNCATE_LIMIT = 80;

/** Maps status-like choice values to semantic StatusBadge tones. */
export function choiceTone(value: unknown): StatusBadgeProps["tone"] {
  const normalized = String(value ?? "").trim().toLowerCase();
  if (SUCCESS_CHOICES.has(normalized)) return "success";
  if (WARNING_CHOICES.has(normalized)) return "warning";
  if (DANGER_CHOICES.has(normalized)) return "danger";
  if (INFO_CHOICES.has(normalized)) return "info";
  return "neutral";
}

export function isZeroTimeValue(val: unknown, isDateField: boolean): boolean {
  if (typeof val === "string") {
    const trimmed = val.trim();
    if (isDateField && ZERO_YEAR_RE.test(trimmed)) return true;
    if (GO_ZERO_TIME_RE.test(trimmed)) return true;
  }
  if (val instanceof Date && !isNaN(val.getTime())) {
    return val.getUTCFullYear() <= 1;
  }
  return false;
}

export function formatCalendarOrTimestamp(val: unknown): string {
  try {
    if (typeof val === "string") {
      const trimmed = val.trim();
      const dateMatch = DATE_ONLY_RE.exec(trimmed);
      if (dateMatch) {
        const year = Number(dateMatch[1]);
        const month = Number(dateMatch[2]);
        const day = Number(dateMatch[3]);
        const localDate = new Date(0);
        localDate.setFullYear(year, month - 1, day);
        localDate.setHours(0, 0, 0, 0);
        if (!isNaN(localDate.getTime())) {
          return localDate.toLocaleDateString(undefined, {
            month: "short",
            day: "numeric",
            year: "numeric",
          });
        }
      }
    }
    const d = val instanceof Date ? val : new Date(val as string | number);
    return isNaN(d.getTime())
      ? String(val)
      : d.toLocaleDateString(undefined, {
          month: "short",
          day: "numeric",
          year: "numeric",
        });
  } catch {
    return String(val);
  }
}

function safeCompactJson(val: unknown): string {
  try {
    return JSON.stringify(val);
  } catch {
    return String(val);
  }
}

function toBooleanValue(val: unknown): boolean {
  if (typeof val === "boolean") return val;
  if (typeof val === "string") {
    const lower = val.trim().toLowerCase();
    if (lower === "true" || lower === "1") return true;
    if (lower === "false" || lower === "0") return false;
  }
  return Boolean(val);
}

function isNumericField(
  fieldName: string,
  field: FieldMetadata | undefined,
  val: unknown
): boolean {
  return (
    fieldName === "id" ||
    isNumericFieldType(field?.type) ||
    typeof val === "number"
  );
}

export type ListCellProps = {
  fieldName: string;
  colIdx: number;
  obj: Record<string, any>;
  field: FieldMetadata | undefined;
  relation: RelationMetadata | undefined;
  navigate: ReturnType<typeof useNavigate>;
  isSelected?: boolean;
  isOpen?: boolean;
  metadata?: Metadata;
  recordLinkModel?: string;
  canChange?: boolean;
  display?: Record<string, Record<string, string>>;
};

export function ListCell({
  fieldName,
  colIdx,
  obj,
  field,
  relation,
  navigate,
  isSelected = false,
  isOpen = false,
  metadata,
  recordLinkModel,
  canChange,
  display,
}: ListCellProps) {
  const val = obj[fieldName];
  const isPrimary = colIdx === 0;
  const isNumeric = isNumericField(fieldName, field, val);
  const isDate =
    isDateFieldType(field?.type) ||
    fieldName.endsWith("_at") ||
    fieldName.endsWith("_date");
  const isBoolean =
    typeof val === "boolean" || fieldTypeKind(field?.type) === "boolean";
  const matchedChoice = field?.choices?.find(
    (c) => String(c.value) === String(val)
  );
  const labels = relation
    ? (display?.[relation.name] ?? display?.[fieldName])
    : undefined;
  const label = labels?.[String(val)];
  const hasLabel = typeof label === "string" && label.trim() !== "";
  const isEmpty =
    val === null ||
    val === undefined ||
    val === "" ||
    isZeroTimeValue(val, isDate) ||
    (relation !== undefined && isUnsetForeignKey(val));
  const isObjectValue =
    !isEmpty && typeof val === "object" && !(val instanceof Date);

  const allowEditLink = canChange ?? metadata?.permissions?.change ?? true;

  let content: React.ReactNode;
  if (isEmpty) {
    content = <EmptyValue />;
  } else if (isBoolean) {
    const truthy = toBooleanValue(val);
    content = truthy ? (
      <StatusBadge tone="success">
        <CheckCircle className="h-3 w-3" aria-hidden /> Yes
      </StatusBadge>
    ) : (
      <StatusBadge tone="neutral">
        <XCircle className="h-3 w-3" aria-hidden /> No
      </StatusBadge>
    );
  } else if (matchedChoice) {
    content = (
      <StatusBadge tone={choiceTone(val)} dot>
        {matchedChoice.label}
      </StatusBadge>
    );
  } else if (
    typeof val === "string" &&
    val.trim() !== "" &&
    (fieldName === "status" ||
      fieldName.endsWith("_status") ||
      fieldName === "state" ||
      fieldName.endsWith("_state"))
  ) {
    const labelText = val
      .replace(/[_-]+/g, " ")
      .replace(/\b\w/g, (ch) => ch.toUpperCase());
    content = (
      <StatusBadge tone={choiceTone(val)} dot>
        {labelText}
      </StatusBadge>
    );
  } else if (isDate) {
    content = (
      <span className="font-mono text-meta tabular-nums text-muted-foreground">
        {formatCalendarOrTimestamp(val)}
      </span>
    );
  } else if (isObjectValue) {
    const fullJson = safeCompactJson(val);
    const displayJson =
      fullJson.length > JSON_TRUNCATE_LIMIT
        ? `${fullJson.slice(0, JSON_TRUNCATE_LIMIT - 1)}…`
        : fullJson;
    content = (
      <span
        title={fullJson}
        className="block max-w-xs truncate font-mono text-meta text-muted-foreground"
      >
        {displayJson}
      </span>
    );
  } else if (relation && recordLinkModel) {
    const text = hasLabel ? label : `#${String(val)}`;
    content = (
      <span title={text} className="block max-w-xs truncate">
        {text}
      </span>
    );
  } else if (relation) {
    content = hasLabel ? (
      <button
        type="button"
        data-testid={`fk-${fieldName}-${obj.id}`}
        onClick={(e) => {
          e.stopPropagation();
          navigate({
            to: "/$model/$id/view",
            params: {
              model: relation.related_model,
              id: String(val),
            },
          });
        }}
        title={label}
        className="text-body truncate max-w-xs transition-colors duration-fast ease-out hover:text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded"
      >
        {label}
        <span className="ml-1.5 font-mono text-meta text-muted-foreground tabular-nums">
          #{String(val)}
        </span>
      </button>
    ) : (
      <button
        type="button"
        data-testid={`fk-${fieldName}-${obj.id}`}
        onClick={(e) => {
          e.stopPropagation();
          navigate({
            to: "/$model/$id/view",
            params: {
              model: relation.related_model,
              id: String(val),
            },
          });
        }}
        title={`View related ${relation.label ?? relation.related_model}`}
        className="font-mono text-meta tabular-nums text-muted-foreground transition-colors duration-fast ease-out hover:text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded"
      >
        #{String(val)}
      </button>
    );
  } else if (isPrimary) {
    const text = String(val) || `#${obj.id}`;
    content = (
      <span
        title={isNumeric ? undefined : text}
        className={cn(
          "block max-w-xs truncate font-semibold text-foreground",
          isNumeric && "font-mono tabular-nums"
        )}
      >
        {text}
      </span>
    );
  } else if (isNumeric) {
    content = <span className="font-mono tabular-nums">{String(val)}</span>;
  } else {
    const text = String(val);
    content = (
      <span title={text} className="block max-w-xs truncate">
        {text}
      </span>
    );
  }

  return (
    <TableCell
      className={cn(
        "py-0 max-w-xs text-body font-medium text-foreground/85 whitespace-nowrap",
        isNumeric && !isPrimary && "text-right",
        isPrimary && "sticky left-[var(--sticky-id-offset)] z-20",
        isPrimary &&
          (isOpen
            ? "bg-surface-sunken"
            : isSelected
              ? "bg-primary-soft"
              : "bg-surface-2")
      )}
    >
      {recordLinkModel ? (
        <Link
          to={allowEditLink ? "/$model/$id" : "/$model/$id/view"}
          params={{ model: recordLinkModel, id: String(obj.id) }}
          aria-label={isEmpty ? `Open record ${obj.id}` : undefined}
          onClick={(event) => event.stopPropagation()}
          onAuxClick={(event) => event.stopPropagation()}
          className="inline-block max-w-xs align-middle rounded-sm hover:text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          {content}
        </Link>
      ) : (
        content
      )}
    </TableCell>
  );
}
