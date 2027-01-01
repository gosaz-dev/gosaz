import { X } from "lucide-react";
import type { FilterMetadata } from "../../api/types";
import { fieldTypeKind } from "../../lib/field-types";

export interface FilterChipsProps {
  search: string;
  activeFilters: Record<string, any>;
  filters: FilterMetadata[];
  onRemoveFilter: (key: string) => void;
  onClearSearch: () => void;
  onClearAll: () => void;
}

interface FilterChipItem {
  key: string;
  label: string;
  displayValue: string;
  onRemove: () => void;
}

function resolveFilterChip(
  key: string,
  value: any,
  filters: FilterMetadata[],
  onRemoveFilter: (k: string) => void
): FilterChipItem {
  const isGte = key.endsWith("__gte");
  const isLte = key.endsWith("__lte");
  const baseName = isGte
    ? key.slice(0, -5)
    : isLte
      ? key.slice(0, -5)
      : key;
  const meta = filters.find((f) => f.name === baseName);
  const baseLabel = meta?.label || baseName;
  const label = isGte
    ? `${baseLabel} ≥`
    : isLte
      ? `${baseLabel} ≤`
      : baseLabel;

  let displayValue = String(value);
  if (fieldTypeKind(meta?.type) === "boolean") {
    if (String(value) === "true") displayValue = "Yes";
    else if (String(value) === "false") displayValue = "No";
  } else if (meta?.choices?.length) {
    const matched = meta.choices.find((c) => String(c.value) === String(value));
    if (matched) displayValue = matched.label;
  }

  return {
    key,
    label,
    displayValue,
    onRemove: () => onRemoveFilter(key),
  };
}

/**
 * Renders active search and filter values as removable pill chips with a
 * "Clear all" action.
 */
export function FilterChips({
  search,
  activeFilters,
  filters,
  onRemoveFilter,
  onClearSearch,
  onClearAll,
}: FilterChipsProps) {
  const chips: FilterChipItem[] = [];

  if (search.trim() !== "") {
    chips.push({
      key: "search",
      label: "Search",
      displayValue: search,
      onRemove: onClearSearch,
    });
  }

  Object.entries(activeFilters).forEach(([key, value]) => {
    if (value === "" || value === null || value === undefined) return;
    chips.push(resolveFilterChip(key, value, filters, onRemoveFilter));
  });

  if (chips.length === 0) return null;

  return (
    <div
      data-testid="filter-chips"
      className="flex flex-wrap items-center gap-1.5"
      aria-label="Active filters"
    >
      {chips.map((chip) => (
        <span
          key={chip.key}
          data-testid={`filter-chip-${chip.key}`}
          className="inline-flex h-7 items-center gap-1.5 rounded-full border border-primary/25 bg-primary-soft px-2.5 text-meta text-primary-ink"
        >
          <span>
            {chip.label}:{" "}
            <strong className="font-semibold">{chip.displayValue}</strong>
          </span>
          <button
            type="button"
            data-testid={`remove-filter-${chip.key}`}
            aria-label={`Remove ${chip.label} filter`}
            onClick={chip.onRemove}
            className="rounded-full p-0.5 opacity-75 hover:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            <X className="h-3 w-3" aria-hidden />
          </button>
        </span>
      ))}
      <button
        type="button"
        data-testid="clear-all-filters"
        onClick={onClearAll}
        className="h-7 px-2 text-meta font-medium text-muted-foreground hover:text-foreground rounded transition-colors"
      >
        Clear all
      </button>
    </div>
  );
}
