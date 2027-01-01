import type React from "react";
import type { FilterMetadata } from "../../api/types";
import { fieldTypeKind } from "../../lib/field-types";
import { Button } from "../ui/button";
import { DateInput } from "../ui/date-input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "../ui/select";

import { cn } from "../../lib/utils";
import { DebouncedFilterInput } from "./DebouncedFilterInput";

type ListFilterPanelProps = {
  filters: FilterMetadata[];
  activeFilters: Record<string, any>;
  setActiveFilters: React.Dispatch<React.SetStateAction<Record<string, any>>>;
  resetPage: () => void;
  className?: string;
  onClose?: () => void;
};

// 0 and false are real filter values; only missing or empty means "All".
function hasFilterValue(value: unknown): boolean {
  return value !== undefined && value !== null && value !== "";
}

export function ListFilterPanel({
  filters,
  activeFilters,
  setActiveFilters,
  resetPage,
  className,
  onClose,
}: ListFilterPanelProps) {
  const setFilterValue = (key: string, value: string) => {
    setActiveFilters((previous) => {
      const next = { ...previous };
      if (value !== "") next[key] = value;
      else delete next[key];
      return next;
    });
    resetPage();
  };

  return (
    <div className={cn("p-4 bg-background rounded-lg border border-border-subtle", className)}>
      <div className="flex items-center justify-between gap-2 border-b border-border-subtle pb-3 mb-4">
        <p className="text-body font-semibold text-foreground">
          Filters
        </p>
        <div className="flex items-center gap-2">
          <Button
            variant="ghost"
            size="sm"
            data-testid="reset-filters"
            className="h-7 px-2.5 text-meta text-muted-foreground hover:text-foreground"
            onClick={() => {
              setActiveFilters({});
              resetPage();
            }}
          >
            Reset filters
          </Button>
          {onClose && (
            <Button
              variant="outline"
              size="sm"
              data-testid="close-filters"
              className="h-7 px-2.5 text-meta"
              onClick={onClose}
            >
              Done
            </Button>
          )}
        </div>
      </div>
      <div className="grid grid-cols-1 md:grid-cols-3 lg:grid-cols-4 gap-4">
        {filters.map((filter) => {
          const rawType = String(filter.type ?? "").toLowerCase();
          const kind = fieldTypeKind(filter.type);
          const isChoice = rawType === "choice";
          const isDateRange =
            rawType === "date_range" || kind === "date" || kind === "datetime";
          const isBoolean = kind === "boolean";
          const isNumber = kind === "integer" || kind === "float";

          if (isDateRange) {
            return (
              <fieldset
                key={filter.name}
                className="space-y-1.5 border-0 p-0 m-0 min-w-0 md:col-span-2"
              >
                <legend className="text-meta font-semibold text-foreground/90">
                  {filter.label}
                </legend>
                <div className="flex flex-col sm:flex-row gap-2">
                  <div className="flex-1 min-w-0 space-y-1">
                    <label
                      htmlFor={`filter-${filter.name}-from`}
                      className="block text-micro text-muted-foreground"
                    >
                      <span className="sr-only">{filter.label} </span>From
                    </label>
                    <DateInput
                      id={`filter-${filter.name}-from`}
                      type="date"
                      className="h-9 min-w-[150px] text-meta"
                      value={activeFilters[`${filter.name}__gte`] ?? ""}
                      onValueChange={(next) =>
                        setFilterValue(`${filter.name}__gte`, next)
                      }
                    />
                  </div>
                  <div className="flex-1 min-w-0 space-y-1">
                    <label
                      htmlFor={`filter-${filter.name}-to`}
                      className="block text-micro text-muted-foreground"
                    >
                      <span className="sr-only">{filter.label} </span>To
                    </label>
                    <DateInput
                      id={`filter-${filter.name}-to`}
                      type="date"
                      className="h-9 min-w-[150px] text-meta"
                      value={activeFilters[`${filter.name}__lte`] ?? ""}
                      onValueChange={(next) =>
                        setFilterValue(`${filter.name}__lte`, next)
                      }
                    />
                  </div>
                </div>
              </fieldset>
            );
          }

          if (isNumber) {
            return (
              <fieldset
                key={filter.name}
                className="space-y-1.5 border-0 p-0 m-0 min-w-0"
              >
                <legend className="text-meta font-semibold text-muted-foreground">
                  {filter.label}
                </legend>
                <div className="flex items-center gap-2">
                  <div className="flex-1 min-w-0">
                    <label
                      htmlFor={`filter-${filter.name}-min`}
                      className="sr-only"
                    >
                      {filter.label} minimum
                    </label>
                    <DebouncedFilterInput
                      id={`filter-${filter.name}-min`}
                      data-testid={`filter-${filter.name}-min`}
                      type="number"
                      inputMode="decimal"
                      placeholder="Min"
                      className="h-9 text-ui"
                      value={String(activeFilters[`${filter.name}__gte`] ?? "")}
                      onCommit={(value) =>
                        setFilterValue(`${filter.name}__gte`, value)
                      }
                    />
                  </div>
                  <span aria-hidden className="text-meta text-muted-foreground">
                    –
                  </span>
                  <div className="flex-1 min-w-0">
                    <label
                      htmlFor={`filter-${filter.name}-max`}
                      className="sr-only"
                    >
                      {filter.label} maximum
                    </label>
                    <DebouncedFilterInput
                      id={`filter-${filter.name}-max`}
                      data-testid={`filter-${filter.name}-max`}
                      type="number"
                      inputMode="decimal"
                      placeholder="Max"
                      className="h-9 text-ui"
                      value={String(activeFilters[`${filter.name}__lte`] ?? "")}
                      onCommit={(value) =>
                        setFilterValue(`${filter.name}__lte`, value)
                      }
                    />
                  </div>
                </div>
              </fieldset>
            );
          }

          return (
            <div key={filter.name} className="space-y-1.5">
              <label
                htmlFor={`filter-${filter.name}`}
                className="text-meta font-semibold text-muted-foreground"
              >
                {filter.label}
              </label>
              {isChoice ? (
                <Select
                  value={
                    hasFilterValue(activeFilters[filter.name])
                      ? String(activeFilters[filter.name])
                      : "__all__"
                  }
                  onValueChange={(v) =>
                    setFilterValue(filter.name, v === "__all__" ? "" : v)
                  }
                >
                  <SelectTrigger
                    id={`filter-${filter.name}`}
                    data-testid={`filter-${filter.name}`}
                  >
                    <SelectValue placeholder="All" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__all__">All</SelectItem>
                    {filter.choices?.map((c) => (
                      <SelectItem key={String(c.value)} value={String(c.value)}>
                        {c.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              ) : isBoolean ? (
                <Select
                  value={
                    hasFilterValue(activeFilters[filter.name])
                      ? String(activeFilters[filter.name])
                      : "__all__"
                  }
                  onValueChange={(v) =>
                    setFilterValue(filter.name, v === "__all__" ? "" : v)
                  }
                >
                  <SelectTrigger
                    id={`filter-${filter.name}`}
                    data-testid={`filter-${filter.name}`}
                  >
                    <SelectValue placeholder="All" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__all__">All</SelectItem>
                    <SelectItem value="true">Yes</SelectItem>
                    <SelectItem value="false">No</SelectItem>
                  </SelectContent>
                </Select>
              ) : (
                <DebouncedFilterInput
                  id={`filter-${filter.name}`}
                  data-testid={`filter-${filter.name}`}
                  type="text"
                  placeholder={filter.label}
                  className="h-9 text-ui"
                  value={String(activeFilters[filter.name] ?? "")}
                  onCommit={(value) => setFilterValue(filter.name, value)}
                />
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
