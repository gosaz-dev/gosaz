import type { FieldMetadata } from "../../api/types";
import { isNumericFieldType } from "../../lib/field-types";
import { TableHeader, TableRow, TableHead } from "../ui/table";
import { Checkbox } from "../ui/checkbox";
import { ArrowUp, ArrowDown, ArrowUpDown } from "lucide-react";
import { cn } from "../../lib/utils";

export type ListTableHeaderProps = {
  allSelected: boolean;
  someSelected: boolean;
  onSelectAll: (checked: boolean) => void;
  displayFields: string[];
  fieldsByName: Map<string, FieldMetadata>;
  sortableBy?: string[];
  sortField: string | null;
  sortDir: "asc" | "desc" | null;
  onToggleSort: (fieldName: string) => void;
};

function formatColumnLabel(label: string | undefined, fieldName: string): string {
  const raw = (label || fieldName).trim();
  if (!raw) return fieldName;
  if (raw.includes(" ")) return raw;
  // Humanize camelCase / PascalCase (e.g., FormattedTotal -> Formatted Total) and snake_case.
  return raw
    .replace(/([a-z0-9])([A-Z])/g, "$1 $2")
    .replace(/[_-]+/g, " ")
    .replace(/\b\w/g, (c) => c.toUpperCase());
}

export function ListTableHeader({
  allSelected,
  someSelected,
  onSelectAll,
  displayFields,
  fieldsByName,
  sortableBy,
  sortField,
  sortDir,
  onToggleSort,
}: ListTableHeaderProps) {
  const sortIcon = (fieldName: string) => {
    if (sortField !== fieldName)
      return (
        <ArrowUpDown
          className="h-3 w-3 opacity-0 transition-opacity duration-fast group-hover/th:opacity-60 group-focus-within/th:opacity-60"
          aria-hidden
        />
      );
    if (sortDir === "asc")
      return <ArrowUp className="h-3 w-3 text-primary" aria-hidden />;
    return <ArrowDown className="h-3 w-3 text-primary" aria-hidden />;
  };

  return (
    <TableHeader className="bg-surface-sunken sticky top-0 z-20">
      <TableRow className="hover:bg-transparent border-border-subtle">
        <TableHead className="w-[48px] h-9 pl-4 py-0 sticky left-0 z-30 bg-surface-sunken">
          <Checkbox
            data-testid="select-all"
            aria-label="Select all rows on this page"
            checked={allSelected}
            ref={(el) => {
              if (el) el.indeterminate = someSelected;
            }}
            onChange={(e) => onSelectAll(e.target.checked)}
          />
        </TableHead>
        {displayFields.map((fieldName, colIdx) => {
          const field = fieldsByName.get(fieldName);
          const colLabel = formatColumnLabel(field?.label, fieldName);
          const sortable = sortableBy?.includes(fieldName) ?? true;
          const active = sortable && sortField === fieldName;
          const isNumeric =
            colIdx > 0 &&
            (isNumericFieldType(field?.type) || fieldName === "id");
          return (
            <TableHead
              key={fieldName}
              aria-sort={
                active
                  ? sortDir === "asc"
                    ? "ascending"
                    : "descending"
                  : sortable ? "none" : undefined
              }
              className={cn(
                "group/th h-9 py-0 min-w-[120px] whitespace-nowrap bg-surface-sunken",
                isNumeric && "text-right",
                colIdx === 0 &&
                  "sticky left-[var(--sticky-id-offset)] z-30 bg-surface-sunken"
              )}
            >
              {sortable ? (
                <button
                  type="button"
                  data-testid={`sort-${fieldName}`}
                  onClick={() => onToggleSort(fieldName)}
                  title={`Sort by ${colLabel}`}
                  className={cn(
                    "inline-flex items-center gap-1.5 rounded px-1 py-0.5 -ml-1 text-meta font-semibold transition-colors duration-fast",
                    isNumeric && "ml-0 -mr-1",
                    active
                      ? "text-foreground"
                      : "text-muted-foreground hover:text-foreground"
                  )}
                >
                  {colLabel}
                  {sortIcon(fieldName)}
                </button>
              ) : (
                <span className="text-meta font-semibold text-muted-foreground">
                  {colLabel}
                </span>
              )}
            </TableHead>
          );
        })}
        <TableHead className="w-[96px] h-9 py-0 bg-surface-sunken text-meta font-semibold text-muted-foreground text-right pr-4">
          Actions
        </TableHead>
      </TableRow>
    </TableHeader>
  );
}
