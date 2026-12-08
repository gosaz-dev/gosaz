import React from "react";
import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { ChartWidget as SduiChartWidget } from "../sdui/widgets/ChartWidget";
import {
  ChartWidget,
  SalesChart,
  RevenueChart,
  TrafficChart,
} from "./chart-widget";
import { chartColor, CHART_COLORS, capChartSeries, CHART_OTHER_COLOR } from "../../lib/chart-theme";

vi.mock("recharts", async (importOriginal) => {
  const actual = await importOriginal<typeof import("recharts")>();
  return {
    ...actual,
    ResponsiveContainer: ({ children }: { children: React.ReactElement }) =>
      React.cloneElement(children, { width: 640, height: 300 } as React.Attributes),
  };
});

describe("Charts (D-02, D-13, D-14)", () => {
  it("D-02 / D-13: SDUI ChartWidget shows EmptyState on null/undefined/empty/[null] data without crashing", () => {
    const { rerender } = render(
      <SduiChartWidget title="Orders" data={null as unknown as any[]} />
    );
    expect(screen.getByText("No data for this period")).toBeInTheDocument();

    rerender(<SduiChartWidget title="Orders" data={undefined as unknown as any[]} />);
    expect(screen.getByText("No data for this period")).toBeInTheDocument();

    rerender(<SduiChartWidget title="Orders" data={[]} />);
    expect(screen.getByText("No data for this period")).toBeInTheDocument();

    rerender(<SduiChartWidget title="Orders" data={[null]} />);
    expect(screen.getByText("No data for this period")).toBeInTheDocument();
  });

  it("D-13: ChartWidget and preset charts render EmptyState when data is empty or omitted (no fake demo data)", () => {
    const { rerender } = render(<ChartWidget title="Metrics" data={[]} />);
    expect(screen.getByText("No data for this period")).toBeInTheDocument();

    rerender(<SalesChart />);
    expect(screen.getByText("No data for this period")).toBeInTheDocument();

    rerender(<RevenueChart />);
    expect(screen.getByText("No data for this period")).toBeInTheDocument();

    rerender(<TrafficChart />);
    expect(screen.getByText("No data for this period")).toBeInTheDocument();
  });

  it("D-14: chartColor never silently cycles modulo 6 and capChartSeries folds >6 series into Other", () => {
    expect(chartColor(0)).toBe(CHART_COLORS[0]);
    expect(chartColor(5)).toBe(CHART_COLORS[5]);
    expect(chartColor(6)).toBe(CHART_OTHER_COLOR);
    expect(chartColor(6)).not.toBe(CHART_COLORS[0]);

    const rows = [
      { name: "Jan", s1: 10, s2: 20, s3: 30, s4: 40, s5: 50, s6: 60, s7: 7, s8: 8 },
    ];
    const capped = capChartSeries(rows, [
      "s1",
      "s2",
      "s3",
      "s4",
      "s5",
      "s6",
      "s7",
      "s8",
    ]);
    expect(capped.hasOther).toBe(true);
    expect(capped.keys).toEqual(["s1", "s2", "s3", "s4", "s5", "s6", "Other"]);
    expect(capped.data[0].Other).toBe(15);
  });

  it("D-14: SDUI ChartWidget hides legend for single series and shows legend for >=2 series", () => {
    const { container, rerender } = render(
      <SduiChartWidget
        title="Single"
        chartType="line"
        data={[
          { name: "Mon", sales: 10 },
          { name: "Tue", sales: 20 },
        ]}
      />
    );
    expect(container.querySelector(".recharts-legend-wrapper")).toBeNull();

    rerender(
      <SduiChartWidget
        title="Multi"
        chartType="line"
        data={[
          { name: "Mon", sales: 10, refunds: 2 },
          { name: "Tue", sales: 20, refunds: 3 },
        ]}
      />
    );
    expect(container.querySelector(".recharts-legend-wrapper")).toBeInTheDocument();
  });

  it("D-14: SalesChart separates sales (currency) and orders (count) instead of mixing on one axis", () => {
    render(
      <SalesChart
        data={[
          { date: "Mon", sales: 4000, orders: 24 },
          { date: "Tue", sales: 3000, orders: 18 },
        ]}
      />
    );
    expect(screen.getByText("Sales")).toBeInTheDocument();
    expect(screen.getByText("Orders")).toBeInTheDocument();
  });
});
