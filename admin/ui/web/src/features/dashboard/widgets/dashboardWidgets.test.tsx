import React from "react";
import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import StatsWidget from "./StatsWidget";
import ActivityWidget from "./ActivityWidget";
import DashboardChartWidget from "./ChartWidget";

vi.mock("recharts", async (importOriginal) => {
  const actual = await importOriginal<typeof import("recharts")>();
  return {
    ...actual,
    ResponsiveContainer: ({ children }: { children: React.ReactElement }) =>
      React.cloneElement(children, { width: 640, height: 300 } as React.Attributes),
  };
});

describe("Dashboard widgets (D-02, D-13, D-14)", () => {
  it("StatsWidget handles numeric trend without throwing TypeError", () => {
    render(
      <StatsWidget
        data={null}
        config={{
          id: "s1",
          type: "stats",
          title: "Orders",
          params: { value: 42, trend: -5 },
        }}
      />
    );
    expect(screen.getByText("42")).toBeInTheDocument();
    expect(screen.getByText("-5")).toBeInTheDocument();
  });

  it("ActivityWidget shows EmptyState when activities omitted and handles missing user safely", () => {
    const { rerender } = render(
      <ActivityWidget
        data={null}
        config={{ id: "a1", type: "activity", title: "Activity", params: {} }}
      />
    );
    expect(screen.getByText("No recent activity")).toBeInTheDocument();
    expect(screen.queryByText(/Hamid Rabedi/)).not.toBeInTheDocument();

    rerender(
      <ActivityWidget
        data={null}
        config={{
          id: "a2",
          type: "activity",
          title: "Activity",
          params: {
            activities: [
              { id: "1", user: null, action: "Updated settings", time: "2m ago" },
            ],
          },
        }}
      />
    );
    expect(screen.getByText("System")).toBeInTheDocument();
    expect(screen.getByText("Updated settings")).toBeInTheDocument();
  });

  it("Dashboard ChartWidget shows EmptyState when data omitted and uses flat fill (no linearGradient)", () => {
    const { container, rerender } = render(
      <DashboardChartWidget
        data={null}
        config={{ id: "c1", type: "chart", title: "Trend", params: {} }}
      />
    );
    expect(screen.getByText("No data for this period")).toBeInTheDocument();

    rerender(
      <DashboardChartWidget
        data={null}
        config={{
          id: "c2",
          type: "chart",
          title: "Trend",
          params: {
            data: [
              { name: "Mon", value: 10 },
              { name: "Tue", value: 20 },
            ],
          },
        }}
      />
    );
    expect(container.querySelector("linearGradient")).toBeNull();
    expect(container.querySelector(".recharts-area")).toBeInTheDocument();
  });
});
