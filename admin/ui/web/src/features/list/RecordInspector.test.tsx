import { useState } from "react";
import { afterEach, describe, expect, it, vi, beforeEach } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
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
  const originalMatchMedia = window.matchMedia;

  beforeEach(() => {
    vi.clearAllMocks();
    useModelDetailMock.mockReturnValue({
      data: { id: 42, number: "ORD-42", status: "paid" },
      isLoading: false,
      error: null,
      refetch: vi.fn(),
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

  afterEach(() => {
    Object.defineProperty(window, "matchMedia", {
      writable: true,
      value: originalMatchMedia,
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

  it("renders an unset foreign key stored as 0 as empty instead of #0", () => {
    useModelDetailMock.mockReturnValue({
      data: { id: 42, number: "ORD-42", status: "paid", customer_id: 0 },
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    });
    const metadata: Metadata = {
      ...METADATA,
      list_display: ["id", "number", "customer_id"],
      fields: [
        ...METADATA.fields,
        { name: "customer_id", label: "Customer", type: "integer", widget: "foreign_key", required: false, read_only: false },
      ],
      relations: [{ name: "customer", type: "foreign_key", related_model: "customers", label: "Customer" }],
    };
    render(
      <RecordInspector
        modelName="orders"
        recordId="42"
        metadata={metadata}
        navigate={vi.fn() as unknown as ReturnType<typeof useNavigate>}
        onClose={vi.fn()}
        onDelete={vi.fn()}
      />
    );
    expect(screen.getByText("Customer")).toBeInTheDocument();
    expect(screen.queryByText("#0")).toBeNull();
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

  it("renders detail load errors with role='alert' and a Retry button wired to refetch", () => {
    const refetch = vi.fn();
    useModelDetailMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: new Error("Network failure"),
      refetch,
    });

    render(
      <RecordInspector
        modelName="orders"
        recordId="42"
        metadata={METADATA}
        navigate={vi.fn() as unknown as ReturnType<typeof useNavigate>}
        onClose={vi.fn()}
        onDelete={vi.fn()}
      />
    );

    const alert = screen.getByRole("alert");
    expect(alert).toHaveTextContent(/could not load record details/i);

    const retryBtn = screen.getByRole("button", { name: /retry/i });
    fireEvent.click(retryBtn);
    expect(refetch).toHaveBeenCalledOnce();
  });

  it("renders as a modal dialog on narrow viewports (<1100px), moves focus inside on open, and returns focus on close", async () => {
    Object.defineProperty(window, "matchMedia", {
      writable: true,
      value: vi.fn().mockImplementation((query: string) => ({
        matches: query.includes("max-width: 1099"),
        media: query,
        onchange: null,
        addListener: vi.fn(),
        removeListener: vi.fn(),
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
        dispatchEvent: vi.fn(),
      })),
    });

    function NarrowHarness() {
      const [open, setOpen] = useState(false);
      return (
        <div>
          <button type="button" onClick={() => setOpen(true)}>
            Inspect order
          </button>
          {open && (
            <RecordInspector
              modelName="orders"
              recordId="42"
              metadata={METADATA}
              navigate={vi.fn() as unknown as ReturnType<typeof useNavigate>}
              onClose={() => setOpen(false)}
              onDelete={vi.fn()}
            />
          )}
        </div>
      );
    }

    render(<NarrowHarness />);

    const trigger = screen.getByRole("button", { name: "Inspect order" });
    trigger.focus();
    expect(trigger).toHaveFocus();

    fireEvent.click(trigger);

    const dialog = screen.getByRole("dialog", { name: /Order #42/i });
    expect(dialog).toBeInTheDocument();
    expect(screen.queryByRole("complementary")).not.toBeInTheDocument();
    expect(dialog.contains(document.activeElement)).toBe(true);

    fireEvent.keyDown(dialog, { key: "Escape" });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    await waitFor(() => {
      expect(trigger).toHaveFocus();
    });

    // Re-open and close via Close button -> focus must also return to trigger
    fireEvent.click(trigger);
    const reopenedDialog = screen.getByRole("dialog", { name: /Order #42/i });
    expect(reopenedDialog.contains(document.activeElement)).toBe(true);
    fireEvent.click(screen.getByTestId("inspector-close"));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    await waitFor(() => {
      expect(trigger).toHaveFocus();
    });
  });
});
