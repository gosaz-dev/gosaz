import { describe, expect, it, vi, beforeEach } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import type { useNavigate } from "@tanstack/react-router";
import { RecordInspector } from "./RecordInspector";
import type { Metadata } from "../../api/types";

const useModelDetailMock = vi.hoisted(() => vi.fn());
const useModelHistoryMock = vi.hoisted(() => vi.fn());

vi.mock("../../api/hooks/adminHooks", () => ({
  useModelDetail: (...args: any[]) => useModelDetailMock(...args),
  useModelHistory: (...args: any[]) => useModelHistoryMock(...args),
}));

const METADATA: Metadata = {
  name: "orders",
  verbose_name: "Order",
  verbose_name_plural: "Orders",
  list_display: ["id", "number", "status"],
  fields: [
    { name: "id", label: "ID", type: "integer", widget: "number", required: true, read_only: true },
    { name: "number", label: "Order", type: "string", widget: "text", required: true, read_only: false },
    {
      name: "status",
      label: "Status",
      type: "string",
      widget: "select",
      required: true,
      read_only: false,
      choices: [{ value: "paid", label: "Paid" }],
    },
  ],
  permissions: { add: true, change: true, delete: true, view: true },
  actions: [],
  filters: [],
  pagination: { page_size: 20, max_page_size: 100 },
};

describe("RecordInspector", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useModelDetailMock.mockReturnValue({
      data: { id: 42, number: "ORD-42", status: "paid" },
      isLoading: false,
      error: null,
    });
    useModelHistoryMock.mockReturnValue({
      data: {
        entries: Array.from({ length: 7 }, (_, i) => ({
          id: i + 1,
          timestamp: "2026-11-29T10:00:00Z",
          user_name: `User ${i + 1}`,
          action: "update",
          change_stats: `change ${i + 1}`,
        })),
      },
      isLoading: false,
    });
  });

  it("renders a complementary region with heading, fields, quick actions, and last 5 history entries", () => {
    const navigate = vi.fn() as unknown as ReturnType<typeof useNavigate>;
    const onClose = vi.fn();
    const onDelete = vi.fn();

    render(
      <RecordInspector
        modelName="orders"
        recordId="42"
        metadata={METADATA}
        navigate={navigate}
        onClose={onClose}
        onDelete={onDelete}
      />
    );

    const region = screen.getByRole("complementary");
    expect(region).toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 2 })).toHaveTextContent("Order #42");
    expect(region).toHaveTextContent("ORD-42");
    expect(region).toHaveTextContent("Paid");

    const historyItems = screen.getByTestId("inspector-history").querySelectorAll("li");
    expect(historyItems).toHaveLength(5);

    fireEvent.click(screen.getByTestId("inspector-open-full"));
    expect(navigate).toHaveBeenCalledWith({
      to: "/$model/$id",
      params: { model: "orders", id: "42" },
    });

    fireEvent.click(screen.getByTestId("inspector-delete"));
    expect(onDelete).toHaveBeenCalledWith("42");

    fireEvent.click(screen.getByTestId("inspector-close"));
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("routes 'Open full record' to the view page when permissions.change is false", () => {
    const navigate = vi.fn() as unknown as ReturnType<typeof useNavigate>;
    render(
      <RecordInspector
        modelName="orders"
        recordId="42"
        metadata={{
          ...METADATA,
          permissions: { add: false, change: false, delete: false, view: true },
        }}
        navigate={navigate}
        onClose={vi.fn()}
        onDelete={vi.fn()}
      />
    );

    fireEvent.click(screen.getByTestId("inspector-open-full"));
    expect(navigate).toHaveBeenCalledWith({
      to: "/$model/$id/view",
      params: { model: "orders", id: "42" },
    });
  });
});
