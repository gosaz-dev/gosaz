import {
  ResponsiveContainer,
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
} from "recharts";
import { BarChart3 } from "lucide-react";
import type { WidgetProps } from "../../../lib/widgets";
import { EmptyState } from "../../../components/ui/empty-state";
import {
  CHART_MIN_HEIGHT,
  ChartTooltip,
  axisProps,
  chartColor,
  gridProps,
} from "../../../lib/chart-theme";

export default function ChartWidget({ config }: WidgetProps) {
  const rawData = config.params?.data;
  const data = Array.isArray(rawData)
    ? rawData.filter(
        (row): row is Record<string, unknown> =>
          row !== null && typeof row === "object" && !Array.isArray(row)
      )
    : [];

  const color =
    typeof config.params?.color === "string" && config.params.color.trim() !== ""
      ? config.params.color
      : chartColor(0);

  const height =
    typeof config.params?.height === "number"
      ? Math.max(config.params.height, CHART_MIN_HEIGHT)
      : CHART_MIN_HEIGHT;

  if (data.length === 0) {
    return (
      <EmptyState
        icon={BarChart3}
        title="No data for this period"
        description="Chart data will appear here once records are available."
        className="py-10"
      />
    );
  }

  return (
    <div className="mt-4 w-full" style={{ height }}>
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={data}>
          <CartesianGrid {...gridProps} />
          <XAxis dataKey="name" {...axisProps} dy={8} />
          <YAxis {...axisProps} />
          <Tooltip
            content={<ChartTooltip />}
            cursor={{ stroke: "hsl(var(--border-strong))" }}
          />
          <Area
            type="monotone"
            dataKey="value"
            stroke={color}
            strokeWidth={2}
            fill={color}
            fillOpacity={0.14}
          />
        </AreaChart>
      </ResponsiveContainer>
    </div>
  );
}
