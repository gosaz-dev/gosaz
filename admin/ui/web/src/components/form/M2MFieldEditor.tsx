import { useEffect, useRef, useState } from "react";
import { X } from "lucide-react";
import { adminAPI } from "../../api/client";
import { SearchableSelect } from "../ui/searchable-select";

function getItemId(item: any): string | number | undefined {
  if (item === null || item === undefined) return undefined;
  if (typeof item === "object") {
    return item.id ?? item.value ?? undefined;
  }
  return item;
}

function getInlineItemLabel(item: any): string | undefined {
  if (!item || typeof item !== "object") return undefined;
  const candidate =
    item.name ?? item.title ?? item.label ?? item.email ?? item.object_repr;
  if (candidate !== undefined && candidate !== null && String(candidate).trim() !== "") {
    return String(candidate);
  }
  return undefined;
}

interface M2MFieldEditorProps {
  id?: string;
  label: string;
  relatedModel?: string;
  value: unknown;
  onChange: (val: any[]) => void;
  requireSearch?: boolean;
  readOnly?: boolean;
}

/**
 * Renders a many-to-many chip selector that tolerates null items and resolves
 * human-readable labels for selected IDs.
 */
export function M2MFieldEditor({
  id,
  label,
  relatedModel,
  value,
  onChange,
  requireSearch = false,
  readOnly = false,
}: M2MFieldEditorProps) {
  const m2mValue = Array.isArray(value)
    ? value.filter((item) => item !== null && item !== undefined)
    : [];

  const [labelsById, setLabelsById] = useState<Record<string, string>>({});
  const fetchedIdsRef = useRef<Set<string>>(new Set());
  const mountedRef = useRef(false);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
    };
  }, []);

  const missingIdsKey = JSON.stringify(
    Array.from(
      new Map(
        m2mValue.flatMap((item) => {
          if (getInlineItemLabel(item)) return [];
          const itemId = getItemId(item);
          if (
            itemId === undefined ||
            itemId === "" ||
            (typeof itemId === "number" && Number.isNaN(itemId))
          ) {
            return [];
          }
          return [[String(itemId), itemId] as const];
        })
      ).values()
    )
  );

  useEffect(() => {
    if (!relatedModel) return;
    const missingIds: Array<string | number> = JSON.parse(missingIdsKey);

    for (const itemId of missingIds) {
      const key = `${relatedModel}:${String(itemId)}`;
      if (fetchedIdsRef.current.has(key)) continue;
      fetchedIdsRef.current.add(key);

      Promise.resolve(adminAPI.getObject(relatedModel, itemId))
        .then((obj: any) => {
          if (!mountedRef.current || !obj) return;
          const resolved =
            obj.name ||
            obj.title ||
            obj.label ||
            obj.email ||
            obj.object_repr ||
            `#${itemId}`;
          setLabelsById((prev) => ({
            ...prev,
            [key]: String(resolved),
          }));
        })
        .catch(() => {
          // Keep the #id fallback, and forget the attempt so the next
          // selection change retries this id instead of leaving it stuck.
          fetchedIdsRef.current.delete(key);
        });
    }
  }, [relatedModel, missingIdsKey]);

  return (
    <div className="space-y-2.5">
      {m2mValue.length > 0 && (
        <div className="flex flex-wrap gap-1.5 rounded border border-border-strong bg-surface-2 p-2">
          {m2mValue.map((item: any, idx: number) => {
            const itemId = getItemId(item);
            const key =
              itemId !== undefined ? `m2m-${String(itemId)}` : `m2m-idx-${idx}`;
            const labelCacheKey =
              relatedModel && itemId !== undefined
                ? `${relatedModel}:${String(itemId)}`
                : undefined;
            const displayLabel =
              getInlineItemLabel(item) ||
              (labelCacheKey ? labelsById[labelCacheKey] : undefined) ||
              (itemId !== undefined ? `#${itemId}` : String(item));

            return (
              <div
                key={key}
                className="inline-flex items-center gap-1.5 rounded-sm border border-border bg-surface-sunken px-2 py-0.5 text-meta font-medium text-foreground"
              >
                <span>{displayLabel}</span>
                {!readOnly && (
                  <button
                    type="button"
                    aria-label={`Remove ${label} ${displayLabel}`}
                    onClick={() => {
                      const newValue = m2mValue.filter(
                        (_: any, i: number) => i !== idx
                      );
                      onChange(newValue);
                    }}
                    className="text-muted-foreground hover:text-danger transition-colors"
                  >
                    <X className="h-3 w-3" aria-hidden />
                  </button>
                )}
              </div>
            );
          })}
        </div>
      )}
      {!readOnly && (
        <SearchableSelect
          id={id}
          model={relatedModel || ""}
          requireSearch={requireSearch}
          value={null}
          onChange={(val) => {
            if (val === null || val === undefined || val === "") return;
            const nextId = getItemId(val);
            if (
              nextId !== undefined &&
              m2mValue.some((v: any) => {
                const existingId = getItemId(v);
                return (
                  existingId !== undefined &&
                  String(existingId) === String(nextId)
                );
              })
            ) {
              return;
            }
            onChange([...m2mValue, val]);
          }}
          placeholder={`Add ${label}...`}
          disabled={readOnly}
        />
      )}
    </div>
  );
}
