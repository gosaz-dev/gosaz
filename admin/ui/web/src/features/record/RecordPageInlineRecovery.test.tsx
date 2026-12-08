import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import RecordPage from "./RecordPage";
import { adminAPI } from "../../api/client";
import type { Metadata } from "../../api/types";

const useParamsMock = vi.hoisted(() => vi.fn());
const useNavigateMock = vi.hoisted(() => vi.fn());
const useModelMetadataMock = vi.hoisted(() => vi.fn());
const useModelDetailMock = vi.hoisted(() => vi.fn());
const useModelHistoryMock = vi.hoisted(() => vi.fn());
const createMutateAsyncMock = vi.hoisted(() => vi.fn());
const updateMutateAsyncMock = vi.hoisted(() => vi.fn());
const deleteMutateAsyncMock = vi.hoisted(() => vi.fn());
const toastMock = vi.hoisted(() => vi.fn());

vi.mock("@tanstack/react-router", () => ({
  useParams: () => useParamsMock(),
  useNavigate: () => useNavigateMock,
  useLocation: () => ({ pathname: "/orders/new" }),
  Link: ({ children, to }: { children?: React.ReactNode; to?: string }) => (
    <a href={to}>{children}</a>
  ),
}));

vi.mock("../../api/hooks/adminHooks", () => ({
  useModelMetadata: (...args: unknown[]) => useModelMetadataMock(...args),
  useModelDetail: (...args: unknown[]) => useModelDetailMock(...args),
  useModelHistory: (...args: unknown[]) => useModelHistoryMock(...args),
  useCreateObject: () => ({ mutateAsync: createMutateAsyncMock, isPending: false }),
  useUpdateObject: () => ({ mutateAsync: updateMutateAsyncMock, isPending: false }),
  useDeleteObject: () => ({ mutateAsync: deleteMutateAsyncMock, isPending: false }),
  adminKeys: {
    model: (m: string) => ["admin", "model", m],
    modelMeta: (m: string) => ["admin", "model", m, "meta"],
    modelList: (m: string, p?: unknown) => ["admin", "model", m, "list", p],
    modelDetail: (m: string, id: unknown) => ["admin", "model", m, "detail", id],
  },
}));

vi.mock("../../api/client", () => ({
  adminAPI: {
    executeAction: vi.fn(),
    getModelMetadata: vi.fn(),
    listObjects: vi.fn(),
    createObject: vi.fn(),
    updateObject: vi.fn(),
    deleteObject: vi.fn(),
  },
}));

vi.mock("../../components/layout/AdminLayout", () => ({
  default: ({ children }: { children: React.ReactNode }) => (
    <div data-testid="layout">{children}</div>
  ),
}));

vi.mock("../../hooks/use-toast", () => ({
  useToast: () => ({ toast: toastMock }),
}));

vi.mock("../../hooks/useUIComponent", () => ({
  useUIComponent: (_key: string, fallback: unknown) => fallback,
}));

const ordersMetadata: Metadata = {
  name: "orders",
  verbose_name: "Order",
  verbose_name_plural: "Orders",
  fields: [
    { name: "id", label: "ID", type: "int64", widget: "number", required: true, read_only: true },
    { name: "reference", label: "Reference", type: "string", widget: "text", required: true, read_only: false },
  ],
  relations: [
    {
      name: "items",
      label: "Order Items",
      type: "OneToMany",
      related_model: "order_items",
      related_field: "order_id",
      inline: { related_model: "order_items", related_field: "order_id" },
    },
  ],
  permissions: { add: true, change: true, delete: true, view: true },
  actions: [],
  filters: [],
  list_display: ["id", "reference"],
  pagination: { page_size: 20, max_page_size: 100 },
};

const orderItemMetadata: Metadata = {
  name: "order_items",
  verbose_name: "Order Item",
  verbose_name_plural: "Order Items",
  fields: [
    { name: "id", label: "ID", type: "int64", widget: "number", required: true, read_only: true },
    { name: "sku", label: "Item SKU", type: "string", widget: "text", required: true, read_only: false },
    { name: "order_id", label: "Order ID", type: "int64", widget: "number", required: true, read_only: false },
  ],
  permissions: { add: true, change: true, delete: true, view: true },
  actions: [],
  filters: [],
  list_display: ["id", "sku"],
  pagination: { page_size: 20, max_page_size: 100 },
};

describe("RecordPage create-to-edit inline recovery", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useModelHistoryMock.mockReturnValue({ data: { entries: [] }, isLoading: false });
  });

  it("preserves created inline IDs and per-row errors across create-to-edit redirect so retries do not duplicate rows", async () => {
    vi.mocked(adminAPI.getModelMetadata).mockResolvedValue(orderItemMetadata);
    vi.mocked(adminAPI.listObjects).mockResolvedValue({
      count: 1,
      total_pages: 1,
      page: 1,
      page_size: 100,
      results: [{ id: 501, sku: "ROW-1-OK", order_id: 99 }],
    });
    createMutateAsyncMock.mockResolvedValueOnce({ id: 99, reference: "ORD-99" });
    vi.mocked(adminAPI.createObject)
      .mockResolvedValueOnce({ id: 501, sku: "ROW-1-OK", order_id: 99 })
      .mockRejectedValueOnce({
        response: {
          status: 400,
          data: {
            error: {
              code: "validation_error",
              message: "Invalid item",
              details: { sku: ["SKU already exists"] },
            },
          },
        },
      })
      .mockResolvedValueOnce({ id: 502, sku: "ROW-2-FIXED", order_id: 99 });

    useParamsMock.mockReturnValue({ model: "orders" });
    useModelMetadataMock.mockReturnValue({ data: ordersMetadata, isLoading: false });
    useModelDetailMock.mockReturnValue({ data: undefined, isLoading: false, error: null });

    const client = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    const { rerender } = render(
      <QueryClientProvider client={client}>
        <RecordPage mode="create" />
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByRole("button", { name: /Add Order Items/i })).toBeEnabled();
    });

    fireEvent.change(screen.getByLabelText(/Reference/i), {
      target: { value: "ORD-99" },
    });
    fireEvent.click(screen.getByRole("button", { name: /Add Order Items/i }));
    fireEvent.click(screen.getByRole("button", { name: /Add Order Items/i }));

    const skuInputs = screen.getAllByLabelText(/Item SKU/i);
    expect(skuInputs).toHaveLength(2);
    fireEvent.change(skuInputs[0], { target: { value: "ROW-1-OK" } });
    fireEvent.change(skuInputs[1], { target: { value: "ROW-2-BAD" } });

    fireEvent.click(screen.getByTestId("submit-button"));

    await waitFor(() => {
      expect(useNavigateMock).toHaveBeenCalledWith({
        to: "/$model/$id",
        params: { model: "orders", id: "99" },
        replace: true,
      });
    });

    // Simulate route transition to edit mode for created order #99
    useParamsMock.mockReturnValue({ model: "orders", id: "99" });
    useModelDetailMock.mockReturnValue({
      data: { id: 99, reference: "ORD-99" },
      isLoading: false,
      error: null,
    });

    rerender(
      <QueryClientProvider client={client}>
        <RecordPage mode="edit" />
      </QueryClientProvider>
    );

    // Per-field error on row 2 must survive the create -> edit redirect
    await waitFor(() => {
      expect(screen.getByText("SKU already exists")).toBeInTheDocument();
    });

    // Fix row 2 and submit again
    const editSkuInputs = screen.getAllByLabelText(/Item SKU/i);
    expect(editSkuInputs[0]).toHaveValue("ROW-1-OK");
    expect(editSkuInputs[1]).toHaveValue("ROW-2-BAD");
    fireEvent.change(editSkuInputs[1], { target: { value: "ROW-2-FIXED" } });
    fireEvent.click(screen.getByTestId("submit-button"));

    await waitFor(() => {
      expect(adminAPI.createObject).toHaveBeenCalledTimes(3);
    });
    // Row 1 (already created as id 501) must NOT be POSTed a second time
    expect(adminAPI.createObject).toHaveBeenNthCalledWith(3, "order_items", {
      sku: "ROW-2-FIXED",
      order_id: "99",
    });
  });
});
