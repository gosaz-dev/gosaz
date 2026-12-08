import {
  LineChart,
  Line,
  AreaChart,
  Area,
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  Legend,
} from "recharts";
import { BarChart3 } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { EmptyState } from "../ui/empty-state";
import {
  chartColor,
  capChartSeries,
  axisProps,
  gridProps,
  ChartTooltip,
  CHART_MIN_HEIGHT,
  CHART_OTHER_COLOR,
  MAX_CHART_SERIES,
  renderChartLegendLabel,
} from "../../lib/chart-theme";

interface SeriesConfig {
  key: string;
  color?: string;
  name: string;
}

interface ChartWidgetProps {
  title: string;
  data?: Record<string, unknown>[] | null;
  dataKey?: string;
  xAxisKey?: string;
  lines?: SeriesConfig[];
  areas?: SeriesConfig[];
  bars?: SeriesConfig[];
  type?: "line" | "area" | "bar";
  height?: number;
  showLegend?: boolean;
  showGrid?: boolean;
  format?: "currency" | "number" | "percent" | "none";
}

function resolveSeries(
  rows: Record<string, unknown>[],
  rawSeries: SeriesConfig[]
): { data: Record<string, unknown>[]; series: SeriesConfig[] } {
  if (rawSeries.length <= MAX_CHART_SERIES) {
    return {
      data: rows,
      series: rawSeries.map((item, idx) => ({
        ...item,
        color: item.color ?? chartColor(idx),
      })),
    };
  }

  const capped = capChartSeries(
    rows,
    rawSeries.map((s) => s.key),
    MAX_CHART_SERIES
  );
  const kept = rawSeries.slice(0, MAX_CHART_SERIES).map((item, idx) => ({
    ...item,
    color: item.color ?? chartColor(idx),
  }));

  return {
    data: capped.data,
    series: [
      ...kept,
      {
        key: capped.otherKey,
        name: capped.otherKey,
        color: CHART_OTHER_COLOR,
      },
    ],
  };
}

export function ChartWidget({
  title,
  data,
  dataKey = "value",
  xAxisKey = "name",
  lines,
  areas,
  bars,
  type = "line",
  height = 300,
  showLegend = true,
  showGrid = true,
  format = "none",
}: ChartWidgetProps) {
  const safeData: Record<string, unknown>[] = Array.isArray(data)
    ? data.filter(
        (row): row is Record<string, unknown> =>
          row !== null && typeof row === "object" && !Array.isArray(row)
      )
    : [];

  const formatValue = (value: number): string => {
    switch (format) {
      case "currency":
        return new Intl.NumberFormat("en-US", {
          style: "currency",
          currency: "USD",
          minimumFractionDigits: 0,
          maximumFractionDigits: 0,
        }).format(value);
      case "number":
        return new Intl.NumberFormat("en-US").format(value);
      case "percent":
        return `${value.toFixed(1)}%`;
      default:
        return String(value);
    }
  };

  const renderTooltip = (tooltipProps: {
    active?: boolean;
    label?: unknown;
    payload?: ReadonlyArray<{
      name?: unknown;
      value?: unknown;
      color?: string;
    }>;
  }) => {
    const formattedPayload =
      format !== "none" && tooltipProps.payload
        ? tooltipProps.payload.map((entry) => ({
            ...entry,
            value:
              typeof entry.value === "number"
                ? formatValue(entry.value)
                : entry.value,
          }))
        : tooltipProps.payload;

    return <ChartTooltip {...tooltipProps} payload={formattedPayload} />;
  };

  const renderChart = () => {
    switch (type) {
      case "area": {
        const { data: chartData, series } = resolveSeries(
          safeData,
          areas ?? [{ key: dataKey, name: dataKey }]
        );
        const shouldShowLegend = showLegend && series.length > 1;
        return (
          <AreaChart
            data={chartData}
            margin={{ top: 8, right: 16, left: 0, bottom: 0 }}
          >
            {showGrid && <CartesianGrid {...gridProps} />}
            <XAxis dataKey={xAxisKey} {...axisProps} />
            <YAxis
              tickFormatter={format !== "none" ? formatValue : undefined}
              {...axisProps}
            />
            <Tooltip
              content={renderTooltip}
              cursor={{ stroke: "hsl(var(--border-strong))" }}
            />
            {shouldShowLegend && <Legend formatter={renderChartLegendLabel} />}
            {series.map((area, idx) => {
              const color = area.color ?? chartColor(idx);
              return (
                <Area
                  key={area.key}
                  type="monotone"
                  dataKey={area.key}
                  stroke={color}
                  strokeWidth={2}
                  fill={color}
                  fillOpacity={0.14}
                  name={area.name}
                />
              );
            })}
          </AreaChart>
        );
      }

      case "bar": {
        const { data: chartData, series } = resolveSeries(
          safeData,
          bars ?? [{ key: dataKey, name: dataKey }]
        );
        const shouldShowLegend = showLegend && series.length > 1;
        return (
          <BarChart
            data={chartData}
            margin={{ top: 8, right: 16, left: 0, bottom: 0 }}
          >
            {showGrid && <CartesianGrid {...gridProps} />}
            <XAxis dataKey={xAxisKey} {...axisProps} />
            <YAxis
              tickFormatter={format !== "none" ? formatValue : undefined}
              {...axisProps}
            />
            <Tooltip
              content={renderTooltip}
              cursor={{ fill: "hsl(var(--surface-sunken))" }}
            />
            {shouldShowLegend && <Legend formatter={renderChartLegendLabel} />}
            {series.map((bar, idx) => {
              const color = bar.color ?? chartColor(idx);
              return (
                <Bar
                  key={bar.key}
                  dataKey={bar.key}
                  fill={color}
                  name={bar.name}
                  radius={[4, 4, 0, 0]}
                />
              );
            })}
          </BarChart>
        );
      }

      case "line":
      default: {
        const { data: chartData, series } = resolveSeries(
          safeData,
          lines ?? [{ key: dataKey, name: dataKey }]
        );
        const shouldShowLegend = showLegend && series.length > 1;
        return (
          <LineChart
            data={chartData}
            margin={{ top: 8, right: 16, left: 0, bottom: 0 }}
          >
            {showGrid && <CartesianGrid {...gridProps} />}
            <XAxis dataKey={xAxisKey} {...axisProps} />
            <YAxis
              tickFormatter={format !== "none" ? formatValue : undefined}
              {...axisProps}
            />
            <Tooltip
              content={renderTooltip}
              cursor={{ stroke: "hsl(var(--border-strong))" }}
            />
            {shouldShowLegend && <Legend formatter={renderChartLegendLabel} />}
            {series.map((line, idx) => {
              const color = line.color ?? chartColor(idx);
              return (
                <Line
                  key={line.key}
                  type="monotone"
                  dataKey={line.key}
                  stroke={color}
                  strokeWidth={2}
                  dot={false}
                  activeDot={{ r: 4, strokeWidth: 2, fill: color }}
                  name={line.name}
                />
              );
            })}
          </LineChart>
        );
      }
    }
  };

  return (
    <Card className="border-border bg-surface-2">
      <CardHeader className="flex flex-row items-center justify-between border-b border-border px-4 py-3">
        <CardTitle className="text-ui font-semibold text-foreground">
          {title}
        </CardTitle>
      </CardHeader>
      <CardContent className="p-4">
        {safeData.length === 0 ? (
          <EmptyState
            icon={BarChart3}
            title="No data for this period"
            description="Chart data will appear here once records are available."
            className="py-10"
          />
        ) : (
          <div style={{ height: Math.max(height, CHART_MIN_HEIGHT) }}>
            <ResponsiveContainer width="100%" height="100%">
              {renderChart()}
            </ResponsiveContainer>
          </div>
        )}
      </CardContent>
    </Card>
  );
}

interface SalesChartProps {
  data?: { date: string; sales: number; orders: number }[];
  height?: number;
}

export function SalesChart({ data, height = 300 }: SalesChartProps) {
  const safeData = Array.isArray(data) ? data : [];

  if (safeData.length === 0) {
    return (
      <ChartWidget
        title="Sales & Orders"
        data={[]}
        xAxisKey="date"
        lines={[{ key: "sales", color: chartColor(0), name: "Sales" }]}
        type="line"
        height={height}
        format="currency"
      />
    );
  }

  return (
    <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <ChartWidget
        title="Sales"
        data={safeData}
        xAxisKey="date"
        lines={[{ key: "sales", color: chartColor(0), name: "Sales" }]}
        type="line"
        height={height}
        format="currency"
        showLegend={false}
      />
      <ChartWidget
        title="Orders"
        data={safeData}
        xAxisKey="date"
        lines={[{ key: "orders", color: chartColor(1), name: "Orders" }]}
        type="line"
        height={height}
        format="number"
        showLegend={false}
      />
    </div>
  );
}

interface RevenueChartProps {
  data?: { date: string; revenue: number }[];
  height?: number;
}

export function RevenueChart({ data, height = 300 }: RevenueChartProps) {
  return (
    <ChartWidget
      title="Revenue Trend"
      data={data ?? []}
      xAxisKey="date"
      areas={[{ key: "revenue", color: chartColor(0), name: "Revenue" }]}
      type="area"
      height={height}
      format="currency"
      showLegend={false}
    />
  );
}

interface TrafficChartProps {
  data?: { date: string; visitors: number; pageViews: number }[];
  height?: number;
}

export function TrafficChart({ data, height = 300 }: TrafficChartProps) {
  return (
    <ChartWidget
      title="Traffic Overview"
      data={data ?? []}
      xAxisKey="date"
      bars={[
        { key: "visitors", color: chartColor(0), name: "Visitors" },
        { key: "pageViews", color: chartColor(1), name: "Page Views" },
      ]}
      type="bar"
      height={height}
      format="number"
    />
  );
}
