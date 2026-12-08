import { useState, useMemo } from "react";
import type { HistoryEntry } from "@/api/types";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { EmptyValue } from "@/components/ui/empty-state";
import {
  History,
  Clock,
  PlusCircle,
  RefreshCw,
  Trash2,
  ArrowRight,
  Search,
  SlidersHorizontal,
} from "lucide-react";
import { cn } from "@/lib/utils";

interface AuditHistoryViewerProps {
  entries?: HistoryEntry[];
  isLoading?: boolean;
  modelName?: string;
  objectId?: string | number;
}

export interface ParsedFieldChange {
  field: string;
  oldValue?: string;
  newValue?: string;
  rawText?: string;
}

const LONG_VALUE_THRESHOLD = 60;

function serializeStatValue(val: unknown): string | undefined {
  if (val === undefined || val === null || val === "") {
    return undefined;
  }
  if (typeof val === "object") {
    try {
      return JSON.stringify(val);
    } catch {
      return String(val);
    }
  }
  return String(val);
}

function normalizeAuditAction(action?: string): string {
  const normalized = (action || "").toLowerCase();
  if (normalized === "add" || normalized === "create") return "add";
  if (normalized === "change" || normalized === "update") return "change";
  if (normalized === "delete") return "delete";
  return normalized;
}

export function parseChangeStats(changeStats?: string): ParsedFieldChange[] {
  if (!changeStats) return [];

  try {
    const parsed = JSON.parse(changeStats);

    if (Array.isArray(parsed)) {
      return parsed.map((item) => ({
        field: "change",
        rawText: serializeStatValue(item) ?? "",
      }));
    }

    if (parsed && typeof parsed === "object") {
      return Object.entries(parsed).map(([field, details]) => {
        if (details && typeof details === "object" && !Array.isArray(details)) {
          const detailObj = details as Record<string, any>;
          const hasDiffKeys =
            "from" in detailObj ||
            "old" in detailObj ||
            "before" in detailObj ||
            "to" in detailObj ||
            "new" in detailObj ||
            "after" in detailObj;

          if (hasDiffKeys) {
            const oldVal =
              detailObj.from ?? detailObj.old ?? detailObj.before ?? undefined;
            const newVal =
              detailObj.to ?? detailObj.new ?? detailObj.after ?? undefined;

            return {
              field,
              oldValue: serializeStatValue(oldVal),
              newValue: serializeStatValue(newVal),
            };
          }
        }
        return {
          field,
          rawText: serializeStatValue(details),
        };
      });
    }

    return [{ field: "note", rawText: serializeStatValue(parsed) }];
  } catch {
    // If not JSON, check for "field: old -> new" patterns
    const arrowMatch = changeStats.split(";").map((part) => part.trim());
    return arrowMatch.map((item) => {
      const match = item.match(/^([^:]+):\s*(.*)\s*->\s*(.*)$/);
      if (match) {
        return {
          field: match[1].trim(),
          oldValue: match[2].trim() || undefined,
          newValue: match[3].trim() || undefined,
        };
      }
      return { field: "note", rawText: item };
    });
  }
}

function formatRelativeTime(timestamp: string): string {
  try {
    const date = new Date(timestamp);
    if (isNaN(date.getTime())) return timestamp;

    const now = new Date();
    const diffSeconds = Math.floor((now.getTime() - date.getTime()) / 1000);

    if (diffSeconds < 60) return "just now";
    if (diffSeconds < 3600) {
      const mins = Math.floor(diffSeconds / 60);
      return `${mins}m ago`;
    }
    if (diffSeconds < 86400) {
      const hours = Math.floor(diffSeconds / 3600);
      return `${hours}h ago`;
    }
    if (diffSeconds < 604800) {
      const days = Math.floor(diffSeconds / 86400);
      return `${days}d ago`;
    }
    return date.toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: date.getFullYear() !== now.getFullYear() ? "numeric" : undefined,
    });
  } catch {
    return timestamp;
  }
}

function formatExactDate(timestamp: string): string {
  try {
    const date = new Date(timestamp);
    if (isNaN(date.getTime())) return timestamp;
    return date.toLocaleString(undefined, {
      month: "short",
      day: "numeric",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
    });
  } catch {
    return timestamp;
  }
}

function isLongValue(val?: string): boolean {
  return Boolean(
    val && (val.length > LONG_VALUE_THRESHOLD || val.includes("\n"))
  );
}

function ChangeDiffRow({ change }: { change: ParsedFieldChange }) {
  const [expanded, setExpanded] = useState(false);
  const expandable =
    isLongValue(change.rawText) ||
    isLongValue(change.oldValue) ||
    isLongValue(change.newValue);

  const preview = (val: string) =>
    expanded || val.length <= LONG_VALUE_THRESHOLD
      ? val
      : `${val.slice(0, LONG_VALUE_THRESHOLD)}…`;

  return (
    <div className="rounded border border-border-subtle bg-surface-sunken px-3 py-2 text-meta flex flex-col gap-1.5">
      <div className="flex items-center justify-between gap-2">
        <span className="font-mono font-semibold text-foreground">
          {change.field}
        </span>
        {expandable && (
          <button
            type="button"
            aria-expanded={expanded}
            onClick={() => setExpanded((prev) => !prev)}
            className="text-micro uppercase text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-sm"
          >
            {expanded ? "Show less" : "Show full"}
          </button>
        )}
      </div>

      {change.rawText !== undefined ? (
        expanded ? (
          <pre className="m-0 max-h-48 overflow-auto whitespace-pre-wrap break-words rounded border border-border-subtle bg-surface-2 p-2 font-mono text-meta text-foreground">
            {change.rawText}
          </pre>
        ) : (
          <span className="font-mono text-muted-foreground break-words">
            {preview(change.rawText)}
          </span>
        )
      ) : (
        <div
          className={cn(
            "flex gap-2 text-meta",
            expanded ? "flex-col items-stretch" : "flex-wrap items-center"
          )}
        >
          {change.oldValue !== undefined ? (
            expanded ? (
              <pre className="m-0 max-h-48 overflow-auto whitespace-pre-wrap break-words rounded bg-danger-surface px-2 py-1 font-mono text-meta text-danger line-through">
                {change.oldValue}
              </pre>
            ) : (
              <span className="line-through text-danger font-mono bg-danger-surface px-1.5 py-0.5 rounded text-meta break-all">
                {preview(change.oldValue)}
              </span>
            )
          ) : (
            <EmptyValue />
          )}

          <ArrowRight
            className="h-3 w-3 text-muted-foreground shrink-0"
            aria-hidden
          />

          {change.newValue !== undefined ? (
            expanded ? (
              <pre className="m-0 max-h-48 overflow-auto whitespace-pre-wrap break-words rounded bg-success-surface px-2 py-1 font-mono text-meta text-success">
                {change.newValue}
              </pre>
            ) : (
              <span className="text-success font-mono bg-success-surface px-1.5 py-0.5 rounded text-meta font-medium break-all">
                {preview(change.newValue)}
              </span>
            )
          ) : (
            <EmptyValue />
          )}
        </div>
      )}
    </div>
  );
}

export function AuditHistoryViewer({
  entries = [],
  isLoading = false,
  modelName,
  objectId,
}: AuditHistoryViewerProps) {
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedActionFilter, setSelectedActionFilter] = useState<string>("all");

  const hasActiveFilter =
    searchQuery.trim() !== "" || selectedActionFilter !== "all";

  const clearFilters = () => {
    setSearchQuery("");
    setSelectedActionFilter("all");
  };

  const filteredEntries = useMemo(() => {
    return entries.filter((entry) => {
      if (selectedActionFilter !== "all") {
        if (
          normalizeAuditAction(entry.action) !==
          normalizeAuditAction(selectedActionFilter)
        ) {
          return false;
        }
      }

      if (searchQuery.trim() !== "") {
        const query = searchQuery.toLowerCase();
        const user = (entry.user_name || entry.user_id || "system").toLowerCase();
        const action = (entry.action || "").toLowerCase();
        const stats = (entry.change_stats || "").toLowerCase();
        const repr = (entry.object_repr || "").toLowerCase();

        return (
          user.includes(query) ||
          action.includes(query) ||
          stats.includes(query) ||
          repr.includes(query)
        );
      }

      return true;
    });
  }, [entries, selectedActionFilter, searchQuery]);

  if (isLoading) {
    return (
      <div
        role="status"
        className="flex flex-col items-center justify-center p-12 space-y-4"
      >
        <RefreshCw className="h-6 w-6 text-primary animate-spin" aria-hidden />
        <p className="text-body font-medium text-muted-foreground">
          Loading audit trail history…
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header and Controls */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 pb-3 border-b border-border-subtle">
        <div>
          <div className="flex items-center gap-2">
            <History className="h-5 w-5 text-primary" aria-hidden />
            <h3 className="font-display text-lead font-semibold text-foreground">
              Audit Trail &amp; Change History
            </h3>
            <Badge variant="secondary" className="text-meta font-mono tabular-nums">
              {entries.length} {entries.length === 1 ? "event" : "events"}
            </Badge>
          </div>
          <p className="text-meta text-muted-foreground mt-0.5">
            Immutable log of creations, modifications, and administrative operations.
          </p>
        </div>

        {/* Filter controls */}
        <div className="flex flex-wrap items-center gap-2">
          <div className="relative w-full md:w-56">
            <Search
              className="absolute left-2.5 top-1/2 -translate-y-1/2 h-3.5 w-3.5 text-muted-foreground"
              aria-hidden
            />
            <Input
              aria-label="Search audit history"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search history..."
              className="h-command pl-8 text-meta bg-surface-2 border-border"
            />
          </div>

          <div
            role="group"
            aria-label="Filter by action"
            className="flex items-center gap-1 bg-surface-sunken p-0.5 rounded border border-border-subtle"
          >
            <Button
              type="button"
              variant={selectedActionFilter === "all" ? "secondary" : "ghost"}
              size="sm"
              aria-pressed={selectedActionFilter === "all"}
              className="h-7 px-2.5 text-meta font-medium"
              onClick={() => setSelectedActionFilter("all")}
            >
              All
            </Button>
            <Button
              type="button"
              variant={selectedActionFilter === "add" ? "secondary" : "ghost"}
              size="sm"
              aria-pressed={selectedActionFilter === "add"}
              className="h-7 px-2.5 text-meta font-medium text-success"
              onClick={() => setSelectedActionFilter("add")}
            >
              Created
            </Button>
            <Button
              type="button"
              variant={selectedActionFilter === "change" ? "secondary" : "ghost"}
              size="sm"
              aria-pressed={selectedActionFilter === "change"}
              className="h-7 px-2.5 text-meta font-medium text-info"
              onClick={() => setSelectedActionFilter("change")}
            >
              Updated
            </Button>
            <Button
              type="button"
              variant={selectedActionFilter === "delete" ? "secondary" : "ghost"}
              size="sm"
              aria-pressed={selectedActionFilter === "delete"}
              className="h-7 px-2.5 text-meta font-medium text-danger"
              onClick={() => setSelectedActionFilter("delete")}
            >
              Deleted
            </Button>
          </div>

          {hasActiveFilter && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="h-command text-meta"
              onClick={clearFilters}
            >
              Clear filters
            </Button>
          )}
        </div>
      </div>

      {/* History Items */}
      {filteredEntries.length === 0 ? (
        <div className="rounded-lg border border-dashed border-border p-10 text-center bg-surface-1">
          <div className="mx-auto flex h-10 w-10 items-center justify-center rounded-lg border border-border-subtle bg-surface-sunken">
            <Clock className="h-5 w-5 text-muted-foreground" aria-hidden />
          </div>
          <h4 className="mt-3 text-ui font-semibold text-foreground">
            {entries.length === 0
              ? "No audit history recorded yet"
              : "No matching history entries"}
          </h4>
          <p className="mt-1 text-meta text-muted-foreground max-w-sm mx-auto">
            {entries.length === 0
              ? `All state transitions for ${modelName || "this record"} #${objectId || ""} will be captured automatically by the Gosaz Audit System.`
              : "Try adjusting your search query or action filter."}
          </p>
          {hasActiveFilter && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="mt-4 h-command text-meta"
              onClick={clearFilters}
            >
              Clear filters
            </Button>
          )}
        </div>
      ) : (
        <div className="relative pl-6 space-y-5 before:absolute before:left-3 before:top-2 before:bottom-2 before:w-px before:bg-border-strong">
          {filteredEntries.map((entry, index) => {
            const action = normalizeAuditAction(entry.action || "change");
            const isAdd = action === "add";
            const isDelete = action === "delete";
            const userLabel =
              entry.user_name || entry.user_id || "System Administrator";
            const changes = parseChangeStats(entry.change_stats);

            return (
              <div key={entry.id || index} className="relative">
                {/* Timeline node icon */}
                <div
                  aria-hidden="true"
                  className={cn(
                    "absolute -left-[25px] top-1.5 flex h-6 w-6 items-center justify-center rounded-full border",
                    isAdd
                      ? "border-success/20 bg-success-surface text-success"
                      : isDelete
                        ? "border-danger/20 bg-danger-surface text-danger"
                        : "border-info/20 bg-info-surface text-info"
                  )}
                >
                  {isAdd ? (
                    <PlusCircle className="h-3.5 w-3.5" />
                  ) : isDelete ? (
                    <Trash2 className="h-3.5 w-3.5" />
                  ) : (
                    <RefreshCw className="h-3.5 w-3.5" />
                  )}
                </div>

                {/* Event Card */}
                <div className="rounded-lg border border-border-subtle bg-surface-2 p-4">
                  <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
                    <div className="flex items-center gap-2 flex-wrap">
                      <div className="flex items-center gap-1.5 font-medium text-meta text-foreground">
                        <div className="h-5 w-5 rounded-full bg-surface-sunken flex items-center justify-center text-micro font-bold text-muted-foreground border border-border-subtle">
                          {userLabel.charAt(0).toUpperCase()}
                        </div>
                        <span>{userLabel}</span>
                      </div>

                      <Badge
                        variant="outline"
                        className={cn(
                          "text-micro font-semibold uppercase tracking-wider px-2 py-0.5",
                          isAdd &&
                            "border-success/20 bg-success-surface text-success",
                          isDelete &&
                            "border-danger/20 bg-danger-surface text-danger",
                          !isAdd &&
                            !isDelete &&
                            "border-info/20 bg-info-surface text-info"
                        )}
                      >
                        {isAdd ? "Created" : isDelete ? "Deleted" : "Updated"}
                      </Badge>

                      {entry.object_repr && (
                        <span className="text-meta text-muted-foreground truncate max-w-xs font-mono">
                          ({entry.object_repr})
                        </span>
                      )}
                    </div>

                    <div className="flex items-center gap-1.5 text-meta font-mono tabular-nums text-muted-foreground shrink-0">
                      <Clock className="h-3 w-3" aria-hidden />
                      <time
                        dateTime={entry.timestamp}
                        title={formatExactDate(entry.timestamp)}
                      >
                        {formatRelativeTime(entry.timestamp)}
                      </time>
                    </div>
                  </div>

                  {/* Changes Diff Display */}
                  {changes.length > 0 && (
                    <div className="mt-3 pt-3 border-t border-border-subtle space-y-2">
                      <div className="flex items-center gap-1.5 text-micro font-semibold text-muted-foreground uppercase">
                        <SlidersHorizontal className="h-3 w-3" aria-hidden />
                        <span>Modified Properties ({changes.length})</span>
                      </div>
                      <div className="grid grid-cols-1 md:grid-cols-2 gap-2">
                        {changes.map((change, cIdx) => (
                          <ChangeDiffRow key={cIdx} change={change} />
                        ))}
                      </div>
                    </div>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
