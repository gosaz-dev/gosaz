import { cn } from "./utils";

/** Ordered categorical ramp. Index 0 is the iris accent. Both themes, via CSS vars. */
export const CHART_COLORS = [
  "hsl(var(--chart-1))",
  "hsl(var(--chart-2))",
  "hsl(var(--chart-3))",
  "hsl(var(--chart-4))",
  "hsl(var(--chart-5))",
  "hsl(var(--chart-6))",
] as const;

export const MAX_CHART_SERIES = CHART_COLORS.length;

/** Neutral color for overflow / "Other" bucket; never cycles back to --chart-1. */
export const CHART_OTHER_COLOR = "hsl(var(--neutral))";

/** Pick a series color by index without silently cycling modulo 6. */
export function chartColor(index: number): string {
  if (index >= 0 && index < CHART_COLORS.length) {
    return CHART_COLORS[index];
  }
  return CHART_OTHER_COLOR;
}

export interface CappedSeriesResult {
  data: Record<string, unknown>[];
  keys: string[];
  hasOther: boolean;
  otherKey: string;
}

/**
 * Enforces Appendix D's 6-series cap: keeps the first 6 series in fixed order
 * and folds any 7th+ series into an "Other" bucket summed per row.
 */
export function capChartSeries(
  rows: Record<string, unknown>[],
  seriesKeys: string[],
  maxSeries: number = MAX_CHART_SERIES
): CappedSeriesResult {
  if (seriesKeys.length <= maxSeries) {
    return {
      data: rows,
      keys: seriesKeys,
      hasOther: false,
      otherKey: "Other",
    };
  }

  const keptKeys = seriesKeys.slice(0, maxSeries);
  const overflowKeys = seriesKeys.slice(maxSeries);
  const otherKey = keptKeys.includes("Other") ? "Other series" : "Other";

  const foldedData = rows.map((row) => {
    let otherSum = 0;
    for (const key of overflowKeys) {
      const raw = row[key];
      const num = typeof raw === "number" ? raw : Number(raw);
      if (Number.isFinite(num)) {
        otherSum += num;
      }
    }
    return {
      ...row,
      [otherKey]: otherSum,
    };
  });

  return {
    data: foldedData,
    keys: [...keptKeys, otherKey],
    hasOther: true,
    otherKey,
  };
}

/** Minimum height so axis labels are never cramped (VB-04). */
export const CHART_MIN_HEIGHT = 280;

/** Shared <XAxis> / <YAxis> props. */
export const axisProps = {
  stroke: "hsl(var(--muted-foreground))",
  tick: {
    fill: "hsl(var(--muted-foreground))",
    fontSize: 12,
    fontFamily: "var(--font-mono)",
  },
  tickLine: false,
  axisLine: false,
} as const;

/** Shared <CartesianGrid> props. */
export const gridProps = {
  stroke: "hsl(var(--grid-line))",
  strokeDasharray: "3 3",
  vertical: false,
} as const;

/** Shared Recharts Legend formatter: text stays in muted-foreground, never series color. */
export function renderChartLegendLabel(value: string) {
  return <span className="text-meta text-muted-foreground">{value}</span>;
}

export function ChartTooltip({ active, payload, label, className }: any) {
  if (!active || !payload?.length) return null;
  return (
    <div
      className={cn(
        "rounded border border-border bg-surface-3 px-2 py-1.5 shadow-overlay",
        className
      )}
    >
      {label !== undefined && label !== null && (
        <p className="mb-1 text-micro uppercase text-muted-foreground">
          {String(label)}
        </p>
      )}
      {payload.map((entry: any, i: number) => (
        <div key={i} className="flex items-center gap-2 text-meta">
          <span
            aria-hidden
            className="h-2 w-2 shrink-0 rounded-full"
            style={{ background: entry.color ?? chartColor(i) }}
          />
          <span className="text-muted-foreground">{entry.name}</span>
          <span className="ml-auto font-mono tabular-nums text-foreground">
            {String(entry.value)}
          </span>
        </div>
      ))}
    </div>
  );
}
