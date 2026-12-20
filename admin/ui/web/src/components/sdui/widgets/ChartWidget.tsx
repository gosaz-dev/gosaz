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
    const commonProps = {
      data: chartData,
      margin: { top: 12, right: 24, left: 8, bottom: 12 },
    };
    const xAxisProps = {
      ...axisProps,
      dataKey: xAxisKey,
      interval: chartData.length <= 8 ? 0 : ("preserveStartEnd" as const),
      tickMargin: 8,
      padding: { left: 12, right: 12 },
    };
    const yAxisProps = {
      ...axisProps,
      width: 48,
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
    <Card className="col-span-full">
      {title && (
        <CardHeader>
          <CardTitle>{title}</CardTitle>
        </CardHeader>
      )}
      <CardContent>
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
