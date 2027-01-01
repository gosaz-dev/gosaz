import { useMemo, useState } from "react";
import { Link } from "@tanstack/react-router";
import { ChevronDown, ChevronRight, Database, Plus, Search, X } from "lucide-react";
import { cn } from "../../lib/utils";
import type { ModelListMetadata } from "../../api/types";
import { ModelIcon } from "../../components/ModelIcon";
import { EmptyState } from "../../components/ui/empty-state";
import { Input } from "../../components/ui/input";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "../../components/ui/tooltip";
import {
  groupModels,
  type ConfigWithGroups,
  type ModelListWithGroup,
} from "../schema/schemaUtils";

export type ModelsPanelConfig = ConfigWithGroups;

export interface ModelsPanelProps {
  models: ModelListMetadata[];
  config?: ModelsPanelConfig;
  search: string;
  onSearchChange: (value: string) => void;
}

export function ModelsPanel({
  models,
  config,
  search,
  onSearchChange,
}: ModelsPanelProps) {
  const safeModels = useMemo(
    () => (Array.isArray(models) ? (models as ModelListWithGroup[]) : []),
    [models]
  );
  const [panelCollapsed, setPanelCollapsed] = useState(false);
  const [collapsedGroups, setCollapsedGroups] = useState<Record<string, boolean>>({});
  const trimmedSearch = search.trim().toLowerCase();

  const filteredGroups = useMemo(() => {
    const groups = groupModels(safeModels, config);
    if (!trimmedSearch) return groups;
    return groups
      .map((group) => ({
        ...group,
        models: group.models.filter((model) => {
          const name = (model.name ?? "").toLowerCase();
          const verbose = (model.verbose_name ?? "").toLowerCase();
          const plural = (model.verbose_name_plural ?? "").toLowerCase();
          return (
            name.includes(trimmedSearch) ||
            verbose.includes(trimmedSearch) ||
            plural.includes(trimmedSearch) ||
            group.label.toLowerCase().includes(trimmedSearch)
          );
        }),
      }))
      .filter((group) => group.models.length > 0);
  }, [safeModels, config, trimmedSearch]);

  const filteredCount = useMemo(
    () => filteredGroups.reduce((sum, group) => sum + group.models.length, 0),
    [filteredGroups]
  );

  const showGroupHeadings =
    filteredGroups.length > 1 ||
    (filteredGroups.length === 1 && filteredGroups[0].label !== "");

  return (
    <TooltipProvider>
      <section
        aria-labelledby="models-panel-heading"
        className="min-w-0 rounded-lg border border-border bg-surface-2"
      >
        <header
          className={cn(
            "flex items-center justify-between gap-2.5 px-4 py-3",
            !panelCollapsed && "border-b border-border"
          )}
        >
          <div className="flex items-center gap-2">
            <h2 id="models-panel-heading" className="m-0">
              <button
                type="button"
                aria-expanded={!panelCollapsed}
                onClick={() => setPanelCollapsed((v) => !v)}
                className="inline-flex items-center gap-1.5 rounded-sm text-ui font-semibold text-foreground hover:text-primary transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                {panelCollapsed ? (
                  <ChevronRight className="h-4 w-4 text-muted-foreground" aria-hidden />
                ) : (
                  <ChevronDown className="h-4 w-4 text-muted-foreground" aria-hidden />
                )}
                <span>Models</span>
              </button>
            </h2>
            <span className="font-mono text-meta tabular-nums text-subtle-foreground">
              {safeModels.length}
            </span>
          </div>
          <Link
            to="/registry"
            className="inline-flex items-center gap-1 rounded-sm px-2 py-1 text-meta font-medium text-muted-foreground transition-colors duration-fast hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            <span>Schema</span>
            <ChevronRight className="h-3.5 w-3.5" aria-hidden />
          </Link>
        </header>

        {!panelCollapsed && (
        <>
        <div className="border-b border-border px-4 py-2.5">
          <div className="relative">
            <label htmlFor="dashboard-model-filter" className="sr-only">
              Filter models
            </label>
            <Search
              className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-subtle-foreground"
              aria-hidden
            />
            <Input
              id="dashboard-model-filter"
              type="text"
              value={search}
              onChange={(event) => onSearchChange(event.target.value)}
              placeholder="Filter models…"
              className="h-8 border-border bg-surface-1 pl-8 pr-8 text-body"
            />
            {search && (
              <Tooltip>
                <TooltipTrigger asChild>
                  <button
                    type="button"
                    aria-label="Clear model filter"
                    onClick={() => onSearchChange("")}
                    className="absolute right-2 top-1/2 -translate-y-1/2 rounded-sm p-0.5 text-subtle-foreground transition-colors duration-fast hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  >
                    <X className="h-3.5 w-3.5" aria-hidden />
                  </button>
                </TooltipTrigger>
                <TooltipContent>Clear filter</TooltipContent>
              </Tooltip>
            )}
          </div>
          {trimmedSearch && (
            <p
              className="mt-1.5 text-meta text-subtle-foreground"
              aria-live="polite"
            >
              {filteredCount} of {safeModels.length} models shown
            </p>
          )}
        </div>

        {filteredCount === 0 ? (
          <EmptyState
            icon={Database}
            title={
              safeModels.length === 0
                ? "No models registered"
                : "No matching models"
            }
            description={
              safeModels.length === 0
                ? "Register a model in your Gosaz admin configuration to manage it here."
                : `No models matched "${search}".`
            }
            className="py-10"
          />
        ) : (
          <div className="max-h-[420px] overflow-y-auto divide-y divide-border">
            {filteredGroups.map((group) => {
              const groupKey = group.label || "__ungrouped";
              const groupCollapsed = !trimmedSearch && Boolean(collapsedGroups[groupKey]);
              return (
              <div key={groupKey}>
                {showGroupHeadings && (
                  <div className="sticky top-0 z-10 flex items-center justify-between gap-2 border-b border-border bg-surface-sunken px-4 py-1.5">
                    <h3 className="m-0 min-w-0 flex-1">
                      <button
                        type="button"
                        aria-expanded={!groupCollapsed}
                        onClick={() =>
                          setCollapsedGroups((prev) => ({
                            ...prev,
                            [groupKey]: !prev[groupKey],
                          }))
                        }
                        className="flex w-full items-center gap-1.5 text-left text-micro uppercase tracking-[0.08em] text-subtle-foreground hover:text-foreground transition-colors"
                      >
                        <ChevronRight
                          className={cn(
                            "h-3 w-3 shrink-0 transition-transform duration-fast",
                            !groupCollapsed && "rotate-90"
                          )}
                          aria-hidden
                        />
                        <span className="truncate">{group.label || "General"}</span>
                      </button>
                    </h3>
                    <span className="shrink-0 font-mono text-meta tabular-nums text-subtle-foreground">
                      {group.models.length}
                    </span>
                  </div>
                )}
                {!groupCollapsed && (
                <ul className="divide-y divide-border">
                  {group.models.map((model) => {
                    const displayLabel =
                      model.verbose_name_plural ||
                      model.verbose_name ||
                      model.name;
                    const singularLabel = model.verbose_name || model.name;
                    return (
                      <li
                        key={model.name}
                        className="flex items-center gap-2 px-4 transition-colors duration-fast hover:bg-surface-sunken"
                      >
                        <Link
                          to="/$model"
                          params={{ model: model.name }}
                          className="flex min-w-0 flex-1 items-center gap-2.5 py-2.5 text-body text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                        >
                          <span
                            aria-hidden="true"
                            className="shrink-0 text-subtle-foreground"
                          >
                            <ModelIcon name={model.icon} className="h-4 w-4" />
                          </span>
                          <span className="min-w-0 break-words font-medium">
                            {displayLabel}
                          </span>
                          <span className="ml-auto shrink-0 font-mono text-meta tabular-nums text-subtle-foreground">
                            {(model.count ?? 0).toLocaleString()}
                          </span>
                        </Link>
                        {model.permissions?.add && (
                          <Tooltip>
                            <TooltipTrigger asChild>
                              <Link
                                to="/$model/create"
                                params={{ model: model.name }}
                                aria-label={`New ${singularLabel}`}
                                className="grid h-7 w-7 shrink-0 place-items-center rounded-sm text-subtle-foreground transition-colors duration-fast hover:bg-surface-3 hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                              >
                                <Plus className="h-3.5 w-3.5" aria-hidden />
                              </Link>
                            </TooltipTrigger>
                            <TooltipContent>
                              New {singularLabel}
                            </TooltipContent>
                          </Tooltip>
                        )}
                      </li>
                    );
                  })}
                </ul>
                )}
              </div>
              );
            })}
          </div>
        )}
        </>
        )}
      </section>
    </TooltipProvider>
  );
}
