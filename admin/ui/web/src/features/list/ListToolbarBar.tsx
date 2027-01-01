import { useEffect, useRef } from "react";
import { Menu, Rows3, Search, SlidersHorizontal, X } from "lucide-react";
import type { FilterMetadata } from "../../api/types";
import { Button } from "../../components/ui/button";
import { Input } from "../../components/ui/input";
import { ListFilterPanel } from "../../components/list/ListFilterPanel";
import { cn } from "../../lib/utils";
import { FilterChips } from "./FilterChips";
import type { ListDensity } from "./useListState";

export interface ListToolbarBarProps {
  searchInputRef: React.RefObject<HTMLInputElement | null>;
  searchLabel: string;
  searchInput: string;
  onSearchChange: (value: string) => void;
  filters: FilterMetadata[];
  activeFilters: Record<string, any>;
  setActiveFilters: React.Dispatch<React.SetStateAction<Record<string, any>>>;
  onRemoveFilter: (key: string) => void;
  onClearAll: () => void;
  resetPage: () => void;
  isFilterOpen: boolean;
  setIsFilterOpen: React.Dispatch<React.SetStateAction<boolean>>;
  density: ListDensity;
  setDensity: (density: ListDensity) => void;
}

/**
 * Command-density list toolbar: search input, "Add filter" popover trigger,
 * active filter chips, and comfortable/compact density toggle.
 */
export function ListToolbarBar({
  searchInputRef,
  searchLabel,
  searchInput,
  onSearchChange,
  filters,
  activeFilters,
  setActiveFilters,
  onRemoveFilter,
  onClearAll,
  resetPage,
  isFilterOpen,
  setIsFilterOpen,
  density,
  setDensity,
}: ListToolbarBarProps) {
  const filterPopoverRef = useRef<HTMLDivElement>(null);
  const activeFilterCount = Object.values(activeFilters).filter(
    (v) => v !== "" && v !== null && v !== undefined
  ).length;

  useEffect(() => {
    if (!isFilterOpen) return;
    const onPointerDown = (e: MouseEvent) => {
      const target = e.target as HTMLElement | null;
      if (!target) return;
      if (filterPopoverRef.current?.contains(target)) return;
      if (target.closest('[data-testid="filter-button"], [role="listbox"], [data-date-popover="true"]')) return;
      setIsFilterOpen(false);
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !e.defaultPrevented) {
        if (document.querySelector('[role="listbox"], [data-date-popover="true"]')) return;
        e.preventDefault();
        setIsFilterOpen(false);
      }
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [isFilterOpen, setIsFilterOpen]);

  return (
    <div className="relative flex flex-wrap items-center gap-2">
      <div className="relative w-full sm:w-64">
        <label htmlFor="list-search" className="sr-only">
          Search {searchLabel}
        </label>
        <Search className="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          ref={searchInputRef}
          id="list-search"
          data-testid="search-input"
          placeholder={`Search ${searchLabel.toLowerCase()}…`}
          value={searchInput}
          onChange={(e) => onSearchChange(e.target.value)}
          className="h-8 pl-8 pr-8 text-body"
        />
        {searchInput && (
          <button
            type="button"
            aria-label="Clear search"
            data-testid="clear-search"
            onClick={() => onSearchChange("")}
            className="absolute right-2 top-1/2 -translate-y-1/2 rounded p-0.5 text-muted-foreground hover:text-foreground"
          >
            <X className="h-3.5 w-3.5" />
          </button>
        )}
      </div>

      <Button
        type="button"
        data-testid="filter-button"
        variant={isFilterOpen ? "secondary" : "outline"}
        size="sm"
        className="h-8 gap-1.5 text-meta"
        disabled={filters.length === 0}
        onClick={() => setIsFilterOpen((v) => !v)}
        aria-expanded={isFilterOpen}
      >
        <SlidersHorizontal className="h-3.5 w-3.5" />
        <span>Add filter</span>
        {activeFilterCount > 0 && (
          <span className="ml-0.5 rounded-full bg-primary-soft px-1.5 font-mono text-micro text-primary-ink tabular-nums">
            {activeFilterCount}
          </span>
        )}
      </Button>

      <FilterChips
        search={searchInput}
        activeFilters={activeFilters}
        filters={filters}
        onRemoveFilter={onRemoveFilter}
        onClearSearch={() => onSearchChange("")}
        onClearAll={onClearAll}
      />

      <div
        className="ml-auto hidden sm:inline-flex items-center rounded-md border border-border bg-surface-2 overflow-hidden"
        role="group"
        aria-label="Row density"
      >
        <button
          type="button"
          aria-pressed={density === "comfortable"}
          onClick={() => setDensity("comfortable")}
          title="Comfortable density"
          aria-label="Comfortable density"
          className={cn(
            "h-7 px-2 text-muted-foreground hover:text-foreground",
            density === "comfortable" && "bg-surface-sunken text-foreground"
          )}
        >
          <Rows3 className="h-3.5 w-3.5" />
        </button>
        <button
          type="button"
          aria-pressed={density === "compact"}
          onClick={() => setDensity("compact")}
          title="Compact density"
          aria-label="Compact density"
          className={cn(
            "h-7 px-2 border-l border-border text-muted-foreground hover:text-foreground",
            density === "compact" && "bg-surface-sunken text-foreground"
          )}
        >
          <Menu className="h-3.5 w-3.5" />
        </button>
      </div>

      {isFilterOpen && filters.length > 0 && (
        <div
          ref={filterPopoverRef}
          role="region"
          aria-label="Filter options"
          className="absolute left-0 top-full z-30 mt-2 w-full max-w-3xl rounded-lg border border-border bg-surface-3 shadow-overlay"
        >
          <ListFilterPanel
            filters={filters}
            activeFilters={activeFilters}
            setActiveFilters={setActiveFilters}
            resetPage={resetPage}
            className="border-0 bg-transparent"
            onClose={() => setIsFilterOpen(false)}
          />
        </div>
      )}
    </div>
  );
}
