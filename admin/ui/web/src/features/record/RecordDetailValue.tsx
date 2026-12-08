import { useEffect, useState } from "react";
import { Link } from "@tanstack/react-router";
import { adminAPI } from "../../api/client";
import type { FieldMetadata, RelationMetadata } from "../../api/types";
import { EmptyValue } from "../../components/ui/empty-state";
import { StatusBadge } from "../../components/ui/status-badge";
import { isZeroTime, toDateInput } from "../../components/form/datetime";
import { resolveFieldKind } from "../../components/form/resolve-field-kind";

function extractObjectLabel(obj: any): string | undefined {
  if (!obj || typeof obj !== "object") return undefined;
  const candidate =
    obj.object_repr ?? obj.name ?? obj.title ?? obj.label ?? obj.email;
  if (
    candidate !== undefined &&
    candidate !== null &&
    String(candidate).trim() !== ""
  ) {
    return String(candidate);
  }
  return undefined;
}

function formatCalendarDate(value: string): string {
  const isoDate = toDateInput(value);
  if (!isoDate) return "";
  const [y, m, d] = isoDate.split("-").map(Number);
  const utcDate = new Date(Date.UTC(y, m - 1, d));
  if (Number.isNaN(utcDate.getTime())) return isoDate;
  return utcDate.toLocaleDateString(undefined, {
    month: "short",
    day: "numeric",
    year: "numeric",
    timeZone: "UTC",
  });
}

function formatDateTime(value: string): string {
  if (isZeroTime(value)) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function isSafeHttpUrl(url: string): boolean {
  try {
    const parsed = new URL(url);
    return parsed.protocol === "http:" || parsed.protocol === "https:";
  } catch {
    return false;
  }
}

interface ForeignKeyDisplayProps {
  relatedModel?: string;
  fkId: string | number;
  initialLabel?: string;
}

function ForeignKeyDisplay({
  relatedModel,
  fkId,
  initialLabel,
}: ForeignKeyDisplayProps) {
  const lookupKey = relatedModel ? `${relatedModel}:${String(fkId)}` : "";
  const [fetched, setFetched] = useState<{ key: string; label: string } | null>(
    null
  );

  useEffect(() => {
    if (initialLabel || !relatedModel) return;
    let cancelled = false;
    Promise.resolve(adminAPI.getObject(relatedModel, fkId))
      .then((obj: any) => {
        if (cancelled) return;
        const lbl = extractObjectLabel(obj);
        if (lbl) setFetched({ key: lookupKey, label: lbl });
      })
      .catch(() => {
        // Keep #<id> fallback when lookup fails.
      });
    return () => {
      cancelled = true;
    };
  }, [relatedModel, fkId, initialLabel, lookupKey]);

  const resolvedLabel =
    initialLabel ?? (fetched?.key === lookupKey ? fetched.label : undefined);

  if (!relatedModel) {
    return (
      <span className="font-mono tabular-nums text-ui text-foreground">
        {resolvedLabel ?? `#${String(fkId)}`}
      </span>
    );
  }

  return (
    <Link
      to="/$model/$id/view"
      params={{ model: relatedModel, id: String(fkId) }}
      className="inline-flex items-baseline gap-1.5 rounded-sm text-ui text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      {resolvedLabel ? (
        <>
          <span>{resolvedLabel}</span>
          <span className="font-mono text-meta tabular-nums text-muted-foreground">
            #{String(fkId)}
          </span>
        </>
      ) : (
        <span className="font-mono tabular-nums">#{String(fkId)}</span>
      )}
    </Link>
  );
}

interface RecordDetailValueProps {
  field: FieldMetadata;
  value: unknown;
  relation?: RelationMetadata;
  record?: Record<string, any>;
}

/**
 * Renders a single field value in read-only detail mode according to the
 * Instrument design spec (no editable-looking inputs/textareas).
 */
export function RecordDetailValue({
  field,
  value,
  relation,
  record,
}: RecordDetailValueProps) {
  const kind = resolveFieldKind(field, relation);

  if (value === null || value === undefined || value === "") {
    return <EmptyValue />;
  }

  switch (kind) {
    case "boolean":
      return (
        <StatusBadge tone={value ? "success" : "neutral"}>
          {value ? "Yes" : "No"}
        </StatusBadge>
      );

    case "choice": {
      const matched = field.choices?.find(
        (c) => String(c.value) === String(value)
      );
      return (
        <span className="text-ui text-foreground">
          {matched ? matched.label : String(value)}
        </span>
      );
    }

    case "number":
      return (
        <span className="font-mono tabular-nums text-ui text-foreground">
          {String(value)}
        </span>
      );

    case "date": {
      if (isZeroTime(value)) return <EmptyValue />;
      const formatted = formatCalendarDate(String(value));
      return formatted ? (
        <span className="font-mono tabular-nums text-ui text-foreground">
          {formatted}
        </span>
      ) : (
        <EmptyValue />
      );
    }

    case "datetime": {
      if (isZeroTime(value)) return <EmptyValue />;
      const formatted = formatDateTime(String(value));
      return formatted ? (
        <span className="font-mono tabular-nums text-ui text-foreground">
          {formatted}
        </span>
      ) : (
        <EmptyValue />
      );
    }

    case "time":
      return (
        <span className="font-mono tabular-nums text-ui text-foreground">
          {String(value)}
        </span>
      );

    case "fk": {
      const fkId =
        typeof value === "object" && value !== null
          ? (value as any).id
          : value;
      // Go models store an unset integer foreign key as 0.
      if (fkId === null || fkId === undefined || fkId === "" || fkId === 0 || fkId === "0") {
        return <EmptyValue />;
      }
      const siblingDisplay = record?.[`${field.name}__display`];
      const initialLabel =
        extractObjectLabel(value) ??
        (typeof siblingDisplay === "string" && siblingDisplay.trim() !== ""
          ? siblingDisplay
          : undefined);
      const relatedModel = field.related_model || relation?.related_model;
      return (
        <ForeignKeyDisplay
          relatedModel={relatedModel}
          fkId={fkId as string | number}
          initialLabel={initialLabel}
        />
      );
    }

    case "m2m": {
      const items = Array.isArray(value)
        ? value.filter((item) => item !== null && item !== undefined)
        : [];
      if (items.length === 0) return <EmptyValue />;
      const relatedModel = field.related_model || relation?.related_model;
      return (
        <div className="flex flex-wrap gap-1.5">
          {items.map((item: any, idx: number) => {
            const itemId =
              typeof item === "object" && item !== null ? item.id : item;
            const inlineLabel = extractObjectLabel(item);
            return (
              <span
                key={itemId !== undefined ? `m2m-${String(itemId)}` : `m2m-${idx}`}
                className="inline-flex items-center rounded-sm border border-border bg-surface-sunken px-2 py-0.5 text-meta text-foreground"
              >
                {itemId !== undefined && relatedModel ? (
                  <ForeignKeyDisplay
                    relatedModel={relatedModel}
                    fkId={itemId}
                    initialLabel={inlineLabel}
                  />
                ) : (
                  inlineLabel ?? String(item)
                )}
              </span>
            );
          })}
        </div>
      );
    }

    case "json": {
      let formatted: string;
      if (typeof value === "string") {
        try {
          formatted = JSON.stringify(JSON.parse(value), null, 2);
        } catch {
          formatted = value;
        }
      } else {
        try {
          formatted = JSON.stringify(value, null, 2);
        } catch {
          formatted = String(value);
        }
      }
      return (
        <pre className="max-h-64 overflow-auto rounded border border-border-subtle bg-surface-sunken p-3 font-mono text-meta text-foreground">
          {formatted}
        </pre>
      );
    }

    case "textarea":
      return (
        <p className="whitespace-pre-wrap break-words text-ui text-foreground">
          {String(value)}
        </p>
      );

    case "password":
      return (
        <span className="font-mono text-ui text-muted-foreground">
          ••••••••
        </span>
      );

    case "email":
      return (
        <a
          href={`mailto:${String(value)}`}
          className="break-all text-ui text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-sm"
        >
          {String(value)}
        </a>
      );

    case "url": {
      const str = String(value);
      if (isSafeHttpUrl(str)) {
        return (
          <a
            href={str}
            target="_blank"
            rel="noopener noreferrer"
            className="break-all text-ui text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-sm"
          >
            {str}
          </a>
        );
      }
      return <span className="break-all text-ui text-foreground">{str}</span>;
    }

    default:
      return (
        <span
          className={
            field.name === "id"
              ? "font-mono tabular-nums text-ui text-foreground"
              : "break-words text-ui text-foreground"
          }
        >
          {String(value)}
        </span>
      );
  }
}
