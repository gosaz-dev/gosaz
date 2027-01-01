import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { formatDistanceToNowStrict } from "date-fns";
import { Activity, ChevronDown, ChevronRight } from "lucide-react";
import { useActivity } from "../../api/hooks/adminHooks";
import { getApiErrorStatus, parseApiError } from "../../api/errors";
import type { HistoryEntry } from "../../api/types";
import { parseChangeStats } from "../../components/history/AuditHistoryViewer";
import { Button } from "../../components/ui/button";
import { EmptyState } from "../../components/ui/empty-state";
import { ErrorState } from "../../components/ui/error-state";
import { Skeleton } from "../../components/ui/skeleton";
import { cn } from "../../lib/utils";
import { formatActionVerb, getInitials } from "../activity/activityGrouping";

function getActorName(entry: HistoryEntry): string {
  const name = entry.user_name?.trim();
  if (name) return name;
  const userId = entry.user_id?.trim();
  if (!userId) return "System";
  return /^\d+$/.test(userId) ? `Staff #${userId}` : userId;
}

function formatReadableAction(action?: string): string {
  if (!action) return formatActionVerb(action);
  const trimmed = action.trim();
  if (trimmed.includes(".")) {
    const parts = trimmed.split(".").filter(Boolean);
    const verb = parts[parts.length - 1]?.replace(/[_-]+/g, " ") || trimmed;
    const domain = parts.slice(0, -1).join(" ").replace(/[_-]+/g, " ");
    return domain ? `${verb} (${domain})` : verb;
  }
  return formatActionVerb(trimmed);
}

function formatRelativeTime(timestamp?: string): string {
  if (!timestamp) return "";
  const parsed = new Date(timestamp);
  if (Number.isNaN(parsed.getTime())) return timestamp;
  return formatDistanceToNowStrict(parsed, { addSuffix: true });
}

function summarizeChangeStats(changeStats?: string): string | null {
  if (!changeStats || !changeStats.trim()) return null;
  const parsed = parseChangeStats(changeStats);
  if (parsed.length === 0) return null;

  if (parsed.length === 1) {
    const single = parsed[0];
    if (single.rawText) {
      return single.rawText;
    }
    if (single.oldValue !== undefined && single.newValue !== undefined) {
      return `${single.field}: ${single.oldValue} -> ${single.newValue}`;
    }
    if (single.newValue !== undefined) {
      return `${single.field}: ${single.newValue}`;
    }
    if (single.oldValue !== undefined) {
      return `${single.field}: ${single.oldValue}`;
    }
    return `1 field changed (${single.field})`;
  }

  const fieldNames = parsed.map((item) => item.field).filter(Boolean);
  const preview = fieldNames.slice(0, 3).join(", ");
  const suffix = fieldNames.length > 3 ? ", …" : "";
  return `${parsed.length} fields changed${preview ? ` (${preview}${suffix})` : ""}`;
}

function isNotFoundError(error: unknown): boolean {
  const status = getApiErrorStatus(error);
  if (status === 404) return true;
  if (status === undefined && error instanceof Error) {
    return /\b404\b/.test(error.message);
  }
  return false;
}

export function RecentActivityPanel() {
  const { data, isLoading, isError, error, refetch } = useActivity({ limit: 8 });
  const [collapsed, setCollapsed] = useState(false);
  const entries = data?.results ?? [];
  const hasError = Boolean(isError || error);
  const treatAsEmpty = hasError && isNotFoundError(error);
  const showError = hasError && !treatAsEmpty;

  return (
    <section
      aria-labelledby="recent-activity-heading"
      className="min-w-0 rounded-lg border border-border bg-surface-2"
    >
      <header
        className={cn(
          "flex items-center justify-between gap-2.5 px-4 py-3",
          !collapsed && "border-b border-border"
        )}
      >
        <h2 id="recent-activity-heading" className="m-0">
          <button
            type="button"
            aria-expanded={!collapsed}
            onClick={() => setCollapsed((v) => !v)}
            className="inline-flex items-center gap-1.5 rounded-sm text-ui font-semibold text-foreground hover:text-primary transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            {collapsed ? (
              <ChevronRight className="h-4 w-4 text-muted-foreground" aria-hidden />
            ) : (
              <ChevronDown className="h-4 w-4 text-muted-foreground" aria-hidden />
            )}
            <span>Recent activity</span>
          </button>
        </h2>
        <Link
          to={"/activity" as never}
          className="inline-flex items-center gap-1 rounded-sm px-2 py-1 text-meta font-medium text-muted-foreground transition-colors duration-fast hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <span>View all</span>
          <ChevronRight className="h-3.5 w-3.5" aria-hidden />
        </Link>
      </header>

      {!collapsed && (isLoading && !hasError ? (
        <ul
          className="divide-y divide-border"
          role="status"
          aria-label="Loading recent activity"
        >
          {Array.from({ length: 4 }).map((_, index) => (
            <li
              key={index}
              className="grid grid-cols-[1.5rem_minmax(0,1fr)_auto] items-center gap-2.5 px-4 py-3"
            >
              <Skeleton variant="circular" className="h-6 w-6" />
              <div className="space-y-1.5">
                <Skeleton className="h-3.5 w-3/4" />
                <Skeleton className="h-3 w-1/3" />
              </div>
              <Skeleton className="h-3 w-12" />
            </li>
          ))}
        </ul>
      ) : showError ? (
        <ErrorState
          headingLevel="h2"
          status={getApiErrorStatus(error)}
          title="Could not load recent activity"
          description={
            parseApiError(error, "Unable to load recent activity.").message
          }
          className="min-h-0 py-8"
          action={
            typeof refetch === "function" ? (
              <Button variant="outline" size="sm" onClick={() => refetch()}>
                Retry
              </Button>
            ) : undefined
          }
        />
      ) : treatAsEmpty || entries.length === 0 ? (
        <EmptyState
          icon={Activity}
          title="No recent activity"
          description="Audit events will appear here as records are created, updated, or deleted."
          className="py-10"
        />
      ) : (
        <ul className="divide-y divide-border">
          {entries.map((entry) => {
            const actor = getActorName(entry);
            const isSystem = actor.toLowerCase() === "system";
            const initials = actor.startsWith("Staff #") ? "ST" : getInitials(actor);
            const actionText = formatReadableAction(entry.action);
            const modelText = entry.model_name?.trim() || "";
            const objectText =
              entry.object_repr?.trim() ||
              (entry.object_id ? `#${entry.object_id}` : "");
            const relativeTime = formatRelativeTime(entry.timestamp);
            const changeSummary = summarizeChangeStats(entry.change_stats);

            return (
              <li
                key={entry.id}
                className="grid grid-cols-[1.5rem_minmax(0,1fr)_auto] items-start gap-2.5 px-4 py-2.5"
              >
                <div
                  aria-hidden="true"
                  className={cn(
                    "grid h-6 w-6 shrink-0 place-items-center rounded-full text-micro font-semibold",
                    isSystem
                      ? "bg-surface-sunken text-muted-foreground"
                      : "bg-primary-soft text-primary-ink"
                  )}
                >
                  {initials}
                </div>
                <div className="min-w-0">
                  <p className="break-words text-body text-muted-foreground">
                    <span className="font-medium text-foreground">{actor}</span>{" "}
                    <span>{actionText}</span>
                    {modelText && (
                      <>
                        {" "}
                        <span className="text-foreground">{modelText}</span>
                      </>
                    )}
                    {objectText && (
                      <>
                        {" "}
                        <span className="font-mono font-medium text-foreground">
                          {objectText}
                        </span>
                      </>
                    )}
                  </p>
                  {changeSummary && (
                    <p className="mt-0.5 break-words text-meta text-subtle-foreground">
                      {changeSummary}
                    </p>
                  )}
                </div>
                {relativeTime && (
                  <time
                    dateTime={entry.timestamp}
                    className="shrink-0 font-mono text-meta tabular-nums text-subtle-foreground"
                  >
                    {relativeTime}
                  </time>
                )}
              </li>
            );
          })}
        </ul>
      ))}
    </section>
  );
}
