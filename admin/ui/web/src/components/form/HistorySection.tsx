import { useState } from "react";
import { ChevronDown, ChevronRight, Loader2 } from "lucide-react";
import { cn } from "../../lib/utils";
import {
  parseChangeStats,
  type ParsedFieldChange,
} from "../history/AuditHistoryViewer";

export const formatTimestamp = (timestamp?: string) => {
  if (!timestamp) return "Unknown time";
  const date = new Date(timestamp);
  if (Number.isNaN(date.getTime())) return timestamp;
  return date.toLocaleString();
};

export const formatParsedChange = (change: ParsedFieldChange): string => {
  if (change.oldValue !== undefined || change.newValue !== undefined) {
    return `${change.field}: ${change.oldValue ?? "∅"} → ${change.newValue ?? "∅"}`;
  }
  if (change.rawText !== undefined) {
    if (change.field && change.field !== "note" && change.field !== "change") {
      return `${change.field} → ${change.rawText}`;
    }
    return change.rawText;
  }
  return change.field;
};

export const formatChangeStats = (changeStats?: string): string[] => {
  return parseChangeStats(changeStats).map(formatParsedChange);
};

export const getActionLabel = (action?: string) => {
  switch (action) {
    case "add":
    case "create":
      return "Created";
    case "change":
    case "update":
      return "Updated";
    case "delete":
      return "Deleted";
    default:
      return action ? action : "Updated";
  }
};

interface HistorySectionProps {
  historyData: any;
  historyLoading: boolean;
  sectionId?: string;
  headingId?: string;
  className?: string;
}

export function HistorySection({
  historyData,
  historyLoading,
  sectionId = "section-history",
  headingId = "section-history-heading",
  className,
}: HistorySectionProps) {
  const entries = historyData?.entries ?? [];
  const [collapsed, setCollapsed] = useState(false);
  const bodyId = `${sectionId}-body`;

  return (
    <section
      id={sectionId}
      aria-labelledby={headingId}
      data-record-section
      className={cn(
        "rounded-lg border border-border bg-surface-2 scroll-mt-20",
        className
      )}
    >
      <header
        className={cn(
          "flex flex-wrap items-center justify-between gap-2.5 px-5 py-3.5",
          !collapsed && "border-b border-border-subtle"
        )}
      >
        <div className="flex flex-wrap items-center gap-2.5">
          <h2 id={headingId} className="m-0">
            <button
              type="button"
              aria-expanded={!collapsed}
              aria-controls={bodyId}
              onClick={() => setCollapsed((v) => !v)}
              className="inline-flex items-center gap-2 rounded-sm text-left font-display text-lead font-semibold text-foreground hover:text-primary transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              {collapsed ? (
                <ChevronRight
                  className="h-4 w-4 shrink-0 text-muted-foreground"
                  aria-hidden
                />
              ) : (
                <ChevronDown
                  className="h-4 w-4 shrink-0 text-muted-foreground"
                  aria-hidden
                />
              )}
              <span>History</span>
            </button>
          </h2>
          <span className="rounded-sm bg-surface-sunken px-1.5 py-0.5 font-mono text-micro tabular-nums text-subtle-foreground">
            {entries.length}
          </span>
          <p className="text-meta text-muted-foreground">
            From the audit log
          </p>
        </div>
      </header>

      {!collapsed && <div id={bodyId} className="p-5">
        {historyLoading ? (
          <div className="flex items-center gap-2 text-body text-muted-foreground">
            <Loader2 className="h-4 w-4 animate-spin" />
            <span>Loading history…</span>
          </div>
        ) : entries.length > 0 ? (
          <ul className="relative m-0 list-none space-y-4 p-0 before:absolute before:bottom-1.5 before:left-[5px] before:top-1.5 before:w-px before:bg-border-strong">
            {entries.map((entry: any) => {
              const parsedChanges = parseChangeStats(entry.change_stats);
              const userLabel =
                entry.user_name || entry.user_id || "System";
              const action = String(entry.action || "change").toLowerCase();
              const isAdd = action === "add" || action === "create";
              const isDelete = action === "delete";

              return (
                <li key={entry.id} className="relative pl-6">
                  <span
                    aria-hidden="true"
                    className={cn(
                      "absolute left-0 top-1 h-[11px] w-[11px] rounded-full border-2 bg-surface-2",
                      isAdd
                        ? "border-success"
                        : isDelete
                          ? "border-danger"
                          : "border-info"
                    )}
                  />
                  <div className="space-y-1.5">
                    <div className="flex flex-wrap items-center gap-2 text-body">
                      <span className="font-medium text-foreground">
                        {userLabel}
                      </span>
                      <span className="text-muted-foreground">
                        {getActionLabel(entry.action)}
                      </span>
                      <span className="font-mono text-meta tabular-nums text-subtle-foreground">
                        {formatTimestamp(entry.timestamp)}
                      </span>
                    </div>

                    {entry.object_repr && (
                      <p className="font-mono text-meta text-muted-foreground">
                        {entry.object_repr}
                      </p>
                    )}

                    {parsedChanges.length > 0 ? (
                      <div className="mt-1.5 overflow-hidden rounded border border-border-subtle bg-surface-sunken font-mono text-meta">
                        {parsedChanges.map((change, index) => {
                          const hasDiff =
                            change.oldValue !== undefined ||
                            change.newValue !== undefined;
                          const isFlatMap =
                            !hasDiff &&
                            change.rawText !== undefined &&
                            change.field !== "note" &&
                            change.field !== "change";

                          return (
                            <div
                              key={`${entry.id}-change-${index}`}
                              className="border-b border-border-subtle px-2.5 py-1.5 last:border-b-0"
                            >
                              {hasDiff ? (
                                <span>
                                  <span className="font-medium text-foreground">
                                    {change.field}
                                  </span>
                                  :{" "}
                                  <s className="text-danger decoration-danger/50">
                                    {change.oldValue ?? "∅"}
                                  </s>{" "}
                                  →{" "}
                                  <ins className="text-success no-underline">
                                    {change.newValue ?? "∅"}
                                  </ins>
                                </span>
                              ) : isFlatMap ? (
                                <span>
                                  <span className="font-medium text-foreground">
                                    {change.field}
                                  </span>{" "}
                                  →{" "}
                                  <ins className="text-success no-underline">
                                    {change.rawText}
                                  </ins>
                                </span>
                              ) : (
                                <span className="text-muted-foreground">
                                  {change.rawText}
                                </span>
                              )}
                            </div>
                          );
                        })}
                      </div>
                    ) : (
                      <p className="text-meta text-muted-foreground">
                        No change details recorded.
                      </p>
                    )}
                  </div>
                </li>
              );
            })}
          </ul>
        ) : (
          <p className="text-body text-muted-foreground">
            No history events recorded yet.
          </p>
        )}
      </div>}
    </section>
  );
}
