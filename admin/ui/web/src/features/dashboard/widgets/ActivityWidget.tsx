import { Activity } from "lucide-react";
import type { WidgetProps } from "../../../lib/widgets";
import { EmptyState } from "../../../components/ui/empty-state";

interface ActivityItem {
  id?: string | number;
  user?: string | null;
  action?: string | null;
  time?: string | null;
  avatar?: string;
}

function getInitials(user: string): string {
  const parts = user
    .trim()
    .split(/[\s_.-]+/)
    .filter(Boolean);
  if (parts.length === 0) return "SY";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return `${parts[0][0]}${parts[1][0]}`.toUpperCase();
}

export default function ActivityWidget({ config }: WidgetProps) {
  const rawActivities = config.params?.activities;
  const activities: ActivityItem[] = Array.isArray(rawActivities)
    ? rawActivities.filter(
        (item): item is ActivityItem =>
          item !== null && typeof item === "object"
      )
    : [];

  if (activities.length === 0) {
    return (
      <EmptyState
        icon={Activity}
        title="No recent activity"
        description="Activity events will appear here when available."
        className="py-8"
      />
    );
  }

  return (
    <div className="mt-2 space-y-4">
      {activities.map((item, idx) => {
        const userName =
          typeof item.user === "string" && item.user.trim() !== ""
            ? item.user.trim()
            : "System";
        const actionText =
          typeof item.action === "string" ? item.action : "";
        const timeText = typeof item.time === "string" ? item.time : "";

        return (
          <div
            key={item.id ?? idx}
            className="group flex items-start gap-3"
          >
            <div className="relative">
              <div
                aria-hidden="true"
                className="flex h-8 w-8 items-center justify-center rounded-full bg-surface-sunken text-micro font-semibold text-muted-foreground"
              >
                {getInitials(userName)}
              </div>
              {idx !== activities.length - 1 && (
                <div
                  aria-hidden="true"
                  className="absolute left-1/2 top-8 h-4 w-px -translate-x-1/2 bg-border"
                />
              )}
            </div>
            <div className="min-w-0 flex-1 space-y-1">
              <p className="break-words text-body font-medium leading-none text-foreground">
                {userName}{" "}
                <span className="font-normal text-muted-foreground">
                  {actionText}
                </span>
              </p>
              {timeText && (
                <p className="font-mono text-meta tabular-nums text-subtle-foreground">
                  {timeText}
                </p>
              )}
            </div>
          </div>
        );
      })}
    </div>
  );
}
