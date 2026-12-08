import React from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { RecentActivityPanel } from "./RecentActivityPanel";
import type { ActivityResponse } from "../../api/types";

const mockUseActivity = vi.fn();

vi.mock("@tanstack/react-router", () => ({
  Link: ({
    to,
    children,
    className,
  }: {
    to: string;
    children: React.ReactNode;
    className?: string;
  }) => (
    <a href={to} className={className}>
      {children}
    </a>
  ),
}));

vi.mock("../../api/hooks/adminHooks", () => ({
  useActivity: (...args: unknown[]) => mockUseActivity(...args),
}));

describe("RecentActivityPanel", () => {
  beforeEach(() => {
    mockUseActivity.mockReset();
  });

  it("renders activity rows from useActivity and links to /activity", () => {
    const recentIso = new Date(Date.now() - 5 * 60 * 1000).toISOString();
    const response: ActivityResponse = {
      count: 2,
      limit: 8,
      offset: 0,
      results: [
        {
          id: 1,
          timestamp: recentIso,
          user_name: "Jonas Berg",
          action: "update",
          model_name: "Order",
          object_id: "24869",
          object_repr: "ORD-24869",
          change_stats: "status: pending -> fulfilled",
        },
        {
          id: 2,
          timestamp: recentIso,
          user_name: "Mira Roth",
          action: "created",
          model_name: "Product",
          object_id: "42",
          object_repr: "Linen overshirt",
        },
      ],
    };

    mockUseActivity.mockReturnValue({
      data: response,
      isLoading: false,
      isError: false,
      error: null,
    });

    render(<RecentActivityPanel />);

    expect(mockUseActivity).toHaveBeenCalledWith({ limit: 8 });
    expect(
      screen.getByRole("heading", { name: "Recent activity" })
    ).toBeInTheDocument();

    const viewAll = screen.getByRole("link", { name: /view all/i });
    expect(viewAll).toHaveAttribute("href", "/activity");

    expect(screen.getByText("JB")).toBeInTheDocument();
    expect(screen.getByText("Jonas Berg")).toBeInTheDocument();
    expect(screen.getByText("ORD-24869")).toBeInTheDocument();
    expect(screen.getByText("status: pending -> fulfilled")).toBeInTheDocument();

    expect(screen.getByText("MR")).toBeInTheDocument();
    expect(screen.getByText("Mira Roth")).toBeInTheDocument();
    expect(screen.getByText("Linen overshirt")).toBeInTheDocument();

    const times = document.querySelectorAll("time");
    expect(times).toHaveLength(2);
    expect(times[0].textContent).toMatch(/ago/i);
  });

  it("renders the empty state when results are empty", () => {
    mockUseActivity.mockReturnValue({
      data: { results: [], count: 0, limit: 8, offset: 0 },
      isLoading: false,
      isError: false,
      error: null,
    });

    render(<RecentActivityPanel />);

    expect(screen.getByText("No recent activity")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: /view all/i })).toHaveAttribute(
      "href",
      "/activity"
    );
  });

  it("renders the empty state when the query errors with 404 (older servers)", () => {
    mockUseActivity.mockReturnValue({
      data: undefined,
      isLoading: false,
      isError: true,
      error: Object.assign(new Error("Request failed with status code 404"), {
        response: { status: 404 },
      }),
      refetch: vi.fn(),
    });

    render(<RecentActivityPanel />);

    expect(screen.getByText("No recent activity")).toBeInTheDocument();
    expect(screen.queryByText(/404/i)).not.toBeInTheDocument();
  });

  it("D-07: parses JSON change_stats into human-readable summary instead of printing raw JSON", () => {
    const recentIso = new Date(Date.now() - 2 * 60 * 1000).toISOString();
    mockUseActivity.mockReturnValue({
      data: {
        count: 2,
        limit: 8,
        offset: 0,
        results: [
          {
            id: 10,
            timestamp: recentIso,
            user_name: "Ada Lovelace",
            action: "update",
            model_name: "Product",
            object_id: "1",
            object_repr: "Widget",
            change_stats: JSON.stringify({
              price: { old: "72.00", new: "68.00" },
              stock: { old: 10, new: 25 },
              status: { old: "draft", new: "active" },
            }),
          },
          {
            id: 11,
            timestamp: recentIso,
            user_name: "Ada Lovelace",
            action: "change",
            model_name: "Product",
            object_id: "2",
            object_repr: "Gadget",
            change_stats: JSON.stringify({
              price: { old: "50.00", new: "45.00" },
            }),
          },
        ],
      },
      isLoading: false,
      isError: false,
      error: null,
      refetch: vi.fn(),
    });

    render(<RecentActivityPanel />);

    expect(screen.queryByText(/\{"price"/)).not.toBeInTheDocument();
    expect(screen.getByText(/3 fields changed/i)).toBeInTheDocument();
    expect(screen.getByText("price: 50.00 -> 45.00")).toBeInTheDocument();
  });

  it("D-07: renders compact ErrorState with server message on 403/500/network errors", () => {
    const refetch = vi.fn();
    mockUseActivity.mockReturnValue({
      data: undefined,
      isLoading: false,
      isError: true,
      error: {
        message: "Request failed with status code 403",
        response: {
          status: 403,
          data: { error: { message: "Audit log access denied" } },
        },
      },
      refetch,
    });

    render(<RecentActivityPanel />);

    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(screen.getByText("Audit log access denied")).toBeInTheDocument();
    expect(screen.queryByText("No recent activity")).not.toBeInTheDocument();
    expect(
      screen.queryByText(/Request failed with status code/i)
    ).not.toBeInTheDocument();
  });
});
