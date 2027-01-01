import React from "react";
import {
  LineChart,
  Line,
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
  AreaChart,
  Area,
} from "recharts";
import { BarChart3 } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "../../ui/card";
import { EmptyState } from "../../ui/empty-state";
import {
  CHART_COLORS,
  CHART_OTHER_COLOR,
  CHART_MIN_HEIGHT,
  axisProps,
  gridProps,
  ChartTooltip,
  capChartSeries,
  chartColor,
  formatAxisCategoryLabel,
  formatCompactAxisNumber,
  renderChartLegendLabel,
} from "../../../lib/chart-theme";

interface ChartWidgetProps {
  title?: string;
  chartType?: "line" | "bar" | "area";
  data?: unknown;
  dataKeys?: string[];
  xAxisKey?: string;
  height?: number;
  colors?: string[];
}

export const ChartWidget: React.FC<ChartWidgetProps> = ({
  title,
  chartType = "line",
  data,
  dataKeys,
  xAxisKey = "name",
  height = 300,
  colors = [...CHART_COLORS],
}) => {
  const safeData: Record<string, unknown>[] = Array.isArray(data)
    ? data.filter(
        (row): row is Record<string, unknown> =>
          row !== null && typeof row === "object" && !Array.isArray(row)
      )
    : [];

  const rawKeys = Array.isArray(dataKeys)
    ? dataKeys.filter((k): k is string => typeof k === "string" && k.length > 0)
    : safeData.length > 0
      ? Object.keys(safeData[0]).filter((k) => k !== xAxisKey)
      : [];

  const { data: chartData, keys, hasOther, otherKey } = capChartSeries(
    safeData,
    rawKeys
  );

  const isEmpty = chartData.length === 0 || keys.length === 0;
  const shouldShowLegend = keys.length > 1;

  const resolveColor = (key: string, index: number): string => {
    if (hasOther && key === otherKey) {
      return CHART_OTHER_COLOR;
    }
    if (index < colors.length && colors[index]) {
      return colors[index];
    }
    return chartColor(index);
  };

  const renderChart = () => {
    const longestLabel = chartData.reduce(
      (max, row) => Math.max(max, String(row[xAxisKey] ?? "").length),
      0
    );
    const shouldAngleXAxis =
      chartType === "bar" && (chartData.length > 5 || longestLabel > 10);

    const commonProps = {
      data: chartData,
      margin: {
        top: 10,
        right: 16,
        left: shouldAngleXAxis ? 20 : 4,
        bottom: shouldAngleXAxis ? 28 : 8,
      },
    };
    const xAxisProps = {
      ...axisProps,
      dataKey: xAxisKey,
      interval:
        chartData.length <= 10 ? 0 : ("preserveStartEnd" as const),
      tickMargin: shouldAngleXAxis ? 10 : 8,
      height: shouldAngleXAxis ? 56 : 30,
      angle: shouldAngleXAxis ? -28 : 0,
      textAnchor: shouldAngleXAxis ? ("end" as const) : ("middle" as const),
      tickFormatter: (val: unknown) =>
        formatAxisCategoryLabel(val, shouldAngleXAxis ? 13 : 16),
      padding:
        chartType === "bar" ? { left: 4, right: 4 } : { left: 12, right: 12 },
    };
    const yAxisProps = {
      ...axisProps,
      width: 48,
      tickFormatter: formatCompactAxisNumber,
    };

    switch (chartType) {
      case "bar":
        return (
          <BarChart {...commonProps}>
            <CartesianGrid {...gridProps} />
            <XAxis {...xAxisProps} />
            <YAxis {...yAxisProps} />
            <Tooltip
              content={<ChartTooltip />}
              cursor={{ fill: "hsl(var(--surface-sunken))" }}
            />
            {shouldShowLegend && <Legend formatter={renderChartLegendLabel} />}
            {keys.map((key, index) => (
              <Bar
                key={key}
                dataKey={key}
                fill={resolveColor(key, index)}
                radius={[4, 4, 0, 0]}
              />
            ))}
          </BarChart>
        );
      case "area":
        return (
          <AreaChart {...commonProps}>
            <CartesianGrid {...gridProps} />
            <XAxis {...xAxisProps} />
            <YAxis {...yAxisProps} />
            <Tooltip
              content={<ChartTooltip />}
              cursor={{ stroke: "hsl(var(--border-strong))" }}
            />
            {shouldShowLegend && <Legend formatter={renderChartLegendLabel} />}
            {keys.map((key, index) => {
              const color = resolveColor(key, index);
              return (
                <Area
                  key={key}
                  type="monotone"
                  dataKey={key}
                  stroke={color}
                  fill={color}
                  fillOpacity={0.14}
                />
              );
            })}
          </AreaChart>
        );
      default:
        return (
          <LineChart {...commonProps}>
            <CartesianGrid {...gridProps} />
            <XAxis {...xAxisProps} />
            <YAxis {...yAxisProps} />
            <Tooltip
              content={<ChartTooltip />}
              cursor={{ stroke: "hsl(var(--border-strong))" }}
            />
            {shouldShowLegend && <Legend formatter={renderChartLegendLabel} />}
            {keys.map((key, index) => (
              <Line
                key={key}
                type="monotone"
                dataKey={key}
                stroke={resolveColor(key, index)}
                strokeWidth={2}
                dot={{ r: 3 }}
                activeDot={{ r: 5 }}
              />
            ))}
          </LineChart>
        );
    }
  };

  return (
    <Card className="col-span-full h-full border-border bg-surface-2">
      {title && (
        <CardHeader className="border-b border-border-subtle px-5 py-3.5">
          <CardTitle className="text-ui font-semibold text-foreground">
            {title}
          </CardTitle>
        </CardHeader>
      )}
      <CardContent className="p-5">
        {isEmpty ? (
          <EmptyState
            icon={BarChart3}
            title="No data for this period"
            description="Chart data will appear here once records are available."
            className="py-10"
          />
        ) : (
          <div
            style={{
              width: "100%",
              height: Math.max(height, CHART_MIN_HEIGHT),
            }}
          >
            <ResponsiveContainer>{renderChart()}</ResponsiveContainer>
          </div>
        )}
      </CardContent>
    </Card>
  );
};
