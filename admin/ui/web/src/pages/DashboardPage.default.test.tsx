import React from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, within } from "@testing-library/react";
import DashboardPage from "./DashboardPage";

const useMetadataMock = vi.hoisted(() => vi.fn());

vi.mock("@tanstack/react-router", () => ({
  useNavigate: () => vi.fn(),
  Link: ({ children }: { children: React.ReactNode }) => <>{children}</>,
}));
vi.mock("../api/hooks/adminHooks", () => ({
  useConfig: () => ({
    data: {
      dashboard: {
        Title: "Dashboard",
        Layout: {
          type: "grid",
          props: { cols: 12 },
          children: [{
            type: "card",
            props: { title: "Welcome", colSpan: 12 },
            children: [{ type: "text", props: { text: "Welcome to Gosaz Admin" } }],
          }],
        },
      },
    },
    isLoading: false,
    error: null,
  }),
  useMetadata: () => useMetadataMock(),
  useActivity: () => ({
    data: { results: [], count: 0, limit: 8, offset: 0 },
    isLoading: false,
    isError: false,
    error: null,
  }),
}));
vi.mock("../components/layout/AdminLayout", () => ({
  default: ({ children }: { children: React.ReactNode }) => <main>{children}</main>,
}));

describe("Default dashboard", () => {
  beforeEach(() => {
    useMetadataMock.mockReturnValue({
      data: {
        models: [
          {
            name: "orders",
            verbose_name: "Order",
            verbose_name_plural: "Orders",
            count: 7,
            permissions: { view: true, add: true, change: true, delete: true },
          },
        ],
        plugins: [],
      },
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    });
  });
  it("shows model and record summaries without an analytics chart", () => {
    const { container } = render(<DashboardPage />);
    expect(screen.getByText("Total records")).toBeInTheDocument();
    const catalog = screen.getByRole("region", { name: "Models" });
    expect(within(catalog).getByText("Orders")).toBeInTheDocument();
    expect(within(catalog).getByText("7")).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Configured dashboard widgets" })).toBeInTheDocument();
    expect(container.querySelector(".recharts-wrapper")).toBeNull();
  });

  it("opens the command palette from the Create action and filters models", () => {
    const openSearch = vi.fn();
    (window as Window & { __gosazOpenSearch?: () => void }).__gosazOpenSearch =
      openSearch;

    render(<DashboardPage />);

    fireEvent.click(screen.getByRole("button", { name: /create/i }));
    expect(openSearch).toHaveBeenCalledTimes(1);

    const filterInput = screen.getByLabelText("Filter models");
    fireEvent.change(filterInput, { target: { value: "nonexistent" } });
    expect(screen.getByText("No matching models")).toBeInTheDocument();

    delete (window as Window & { __gosazOpenSearch?: () => void })
      .__gosazOpenSearch;
  });

  it("renders an error alert with Retry when metadata fails to load", () => {
    const refetchMeta = vi.fn();
    useMetadataMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: { response: { status: 500, data: { message: "Meta query failed" } } },
      refetch: refetchMeta,
    });

    render(<DashboardPage />);

    const alert = screen.getByRole("alert");
    expect(alert).toBeInTheDocument();
    expect(screen.getByText("HTTP 500")).toBeInTheDocument();
    expect(screen.getByText("Meta query failed")).toBeInTheDocument();
    expect(screen.queryByText("No models registered")).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(refetchMeta).toHaveBeenCalledTimes(1);
  });
});
