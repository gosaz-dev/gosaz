import { Search, X } from "lucide-react";
import { ModelIcon } from "../../components/ModelIcon";
import { Input } from "../../components/ui/input";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "../../components/ui/tooltip";
import { cn } from "../../lib/utils";
import type { ModelGroup } from "./schemaUtils";

interface SchemaModelListProps {
  totalCount: number;
  filteredCount: number;
  groupedModels: ModelGroup[];
  selectedModelName: string;
  filterQuery: string;
  onFilterChange: (value: string) => void;
  onSelectModel: (modelName: string) => void;
}

export function SchemaModelList({
  totalCount,
  filteredCount,
  groupedModels,
  selectedModelName,
  filterQuery,
  onFilterChange,
  onSelectModel,
}: SchemaModelListProps) {
  return (
    <TooltipProvider>
      <nav
        aria-label="Models"
        className="border-b border-border bg-surface-2 p-3 md:sticky md:top-[var(--topbar-height)] md:max-h-[calc(100vh-var(--topbar-height)-2rem)] md:overflow-y-auto md:border-b-0 md:border-r"
      >
        <div className="relative mb-3">
          <Search
            className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-subtle-foreground"
            aria-hidden
          />
          <Input
            type="text"
            value={filterQuery}
            onChange={(e) => onFilterChange(e.target.value)}
            placeholder={`Filter ${totalCount} models`}
            aria-label="Filter models"
            className="h-8 bg-surface-1 pl-8 pr-7 text-body"
          />
          {filterQuery && (
            <Tooltip>
              <TooltipTrigger asChild>
                <button
                  type="button"
                  onClick={() => onFilterChange("")}
                  aria-label="Clear model filter"
                  className="absolute right-1.5 top-1/2 grid h-5 w-5 -translate-y-1/2 place-items-center rounded-sm text-subtle-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  <X className="h-3.5 w-3.5" aria-hidden />
                </button>
              </TooltipTrigger>
              <TooltipContent>Clear filter</TooltipContent>
            </Tooltip>
          )}
        </div>

        {filteredCount === 0 ? (
          <p className="px-2 py-4 text-meta text-subtle-foreground">
            No models match &ldquo;{filterQuery}&rdquo;.
          </p>
        ) : (
          <div className="space-y-3">
            {groupedModels.map((group) => (
              <div key={group.label || "ungrouped"} className="space-y-0.5">
                {group.label !== "" && (
                  <div className="px-2 pb-1 pt-1 text-micro uppercase text-subtle-foreground">
                    {group.label}
                  </div>
                )}
                {group.models.map((m) => {
                  const isSelected = m.name === selectedModelName;
                  const label =
                    m.verbose_name_plural || m.verbose_name || m.name;
                  return (
                    <button
                      key={m.name}
                      type="button"
                      onClick={() => onSelectModel(m.name)}
                      aria-current={isSelected ? "true" : undefined}
                      className={cn(
                        "flex min-h-8 w-full items-center gap-2 rounded-sm px-2 py-1 text-left text-body transition-colors duration-fast focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
                        isSelected
                          ? "bg-primary-soft font-medium text-primary-ink"
                          : "text-muted-foreground hover:bg-surface-1 hover:text-foreground"
                      )}
                    >
                      <ModelIcon
                        name={m.icon}
                        className={cn(
                          "h-3.5 w-3.5 shrink-0",
                          isSelected
                            ? "text-primary-ink"
                            : "text-subtle-foreground"
                        )}
                      />
                      <span className="min-w-0 flex-1 break-words leading-snug">
                        {label}
                      </span>
                      <span className="ml-auto shrink-0 font-mono text-meta tabular-nums text-subtle-foreground">
                        {(m.count ?? 0).toLocaleString()}
                      </span>
                    </button>
                  );
                })}
              </div>
            ))}
          </div>
        )}
      </nav>
    </TooltipProvider>
  );
}
