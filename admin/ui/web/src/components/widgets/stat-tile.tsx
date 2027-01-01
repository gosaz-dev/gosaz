import { cn } from "@/lib/utils";
import { StatusBadge } from "@/components/ui/status-badge";
import { forwardRef, Suspense, lazy } from "react";
import { Minus, TrendingDown, TrendingUp } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { Skeleton } from "@/components/ui/skeleton";

// The sparkline pulls in recharts, so it is loaded lazily: StatTile instances
// without chartData (the common case) never download the charts code.
const StatSparkline = lazy(() =>
  import("./stat-sparkline").then((m) => ({ default: m.StatSparkline }))
);

export interface StatTileProps extends React.HTMLAttributes<HTMLElement> {
  label: string;
  value: string | number;
  description?: string;
  /** Signed percentage change. Positive renders success, negative renders danger, zero renders neutral. */
  delta?: number;
  icon?: LucideIcon;
  /** Recharts rows for the sparkline. */
  chartData?: Array<Record<string, unknown>>;
  /** Key in chartData to plot. Defaults to "value". */
  chartKey?: string;
}

export const StatTile = forwardRef<HTMLElement, StatTileProps>(
  (
    {
      label,
      value,
      description,
      delta,
      icon: Icon,
      chartData,
      chartKey = "value",
      className,
      ...props
    },
    ref
  ) => {
    const deltaTone =
      delta === undefined || delta === 0
        ? "neutral"
        : delta > 0
          ? "success"
          : "danger";

    const deltaDirectionText =
      delta === undefined || delta === 0
        ? "no change"
        : delta > 0
          ? "increase"
          : "decrease";

    const formattedDelta =
      delta === undefined
        ? ""
        : delta > 0
          ? `+${Math.abs(delta)}%`
          : delta < 0
            ? `-${Math.abs(delta)}%`
            : "0%";

    const valueStr = String(value);
    const isLongValue = valueStr.length >= 11;

    return (
      <article
        ref={ref}
        className={cn(
          "group flex min-w-0 flex-col justify-between gap-2.5 rounded-lg border border-border bg-surface-2 px-4 pb-3.5 pt-3.5 transition-colors duration-fast ease-out hover:border-border-strong",
          className
        )}
        {...props}
      >
        <div className="flex items-start justify-between gap-2">
          <p className="min-w-0 break-words text-micro uppercase tracking-[0.08em] text-subtle-foreground">
            {label}
          </p>
          {Icon && (
            <span className="shrink-0 text-subtle-foreground">
              <Icon className="h-4 w-4" aria-hidden />
            </span>
          )}
        </div>

        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <p
            className={cn(
              "min-w-0 font-mono font-semibold leading-tight tracking-tight tabular-nums text-foreground",
              isLongValue ? "text-lead sm:text-title" : "text-title sm:text-display"
            )}
          >
            {value}
          </p>
          {delta !== undefined && (
            <StatusBadge tone={deltaTone}>
              {delta > 0 ? (
                <TrendingUp className="h-3 w-3" aria-hidden />
              ) : delta < 0 ? (
                <TrendingDown className="h-3 w-3" aria-hidden />
              ) : (
                <Minus className="h-3 w-3" aria-hidden />
              )}
              <span className="sr-only">{deltaDirectionText}</span>
              <span className="font-mono tabular-nums">{formattedDelta}</span>
            </StatusBadge>
          )}
        </div>

        {chartData && chartData.length > 0 && (
          <Suspense fallback={<Skeleton className="h-10 w-full" />}>
            <StatSparkline data={chartData} dataKey={chartKey} />
          </Suspense>
        )}

        {description && (
          <p className="min-w-0 break-words text-meta text-subtle-foreground">
            {description}
          </p>
        )}
      </article>
    );
  }
);

StatTile.displayName = "StatTile";
