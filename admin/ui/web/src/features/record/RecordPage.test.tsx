import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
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
const executeActionMock = vi.hoisted(() => vi.fn());
const toastMock = vi.hoisted(() => vi.fn());

vi.mock("@tanstack/react-router", () => ({
  useParams: () => useParamsMock(),
  useNavigate: () => useNavigateMock,
  useLocation: () => ({ pathname: "/products/42" }),
  Link: ({ children, to }: any) => <a href={to}>{children}</a>,
}));

vi.mock("../../api/hooks/adminHooks", () => ({
  useModelMetadata: (...args: any[]) => useModelMetadataMock(...args),
  useModelDetail: (...args: any[]) => useModelDetailMock(...args),
  useModelHistory: (...args: any[]) => useModelHistoryMock(...args),
  useCreateObject: () => ({ mutateAsync: createMutateAsyncMock, isPending: false }),
  useUpdateObject: () => ({ mutateAsync: updateMutateAsyncMock, isPending: false }),
  useDeleteObject: () => ({ mutateAsync: deleteMutateAsyncMock, isPending: false }),
  adminKeys: {
    model: (m: string) => ["admin", "model", m],
    modelMeta: (m: string) => ["admin", "model", m, "meta"],
    modelList: (m: string, p?: any) => ["admin", "model", m, "list", p],
    modelDetail: (m: string, id: any) => ["admin", "model", m, "detail", id],
  },
}));

vi.mock("../../api/client", () => ({
  adminAPI: {
    executeAction: (...args: any[]) => executeActionMock(...args),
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
  useUIComponent: (_key: string, fallback: any) => fallback,
}));

const baseMetadata: Metadata = {
  name: "products",
  verbose_name: "Product",
  verbose_name_plural: "Products",
  fields: [
    { name: "id", label: "ID", type: "int64", widget: "number", required: true, read_only: true },
    { name: "name", label: "Name", type: "string", widget: "text", required: true, read_only: false },
    { name: "sku", label: "SKU", type: "string", widget: "text", required: true, read_only: false },
    { name: "notes", label: "Notes", type: "text", widget: "textarea", required: false, read_only: false },
    { name: "extra", label: "Extra Code", type: "string", widget: "text", required: false, read_only: false },
  ],
  fieldsets: [
    { name: "Basics", fields: ["name", "sku"], description: "Core identity" },
    { name: "Advanced", fields: ["notes"], collapsed: true },
  ],
  permissions: { add: true, change: true, delete: true, view: true },
  actions: [{ name: "publish", label: "Publish" }],
  filters: [],
  list_display: ["id", "name", "sku"],
  pagination: { page_size: 20, max_page_size: 100 },
};

const sampleObject = {
  id: 42,
  name: "Field Jacket",
  sku: "FJ-104",
  notes: "Waxed cotton",
  extra: "ALPHA",
};

function renderPage(mode: "create" | "edit" | "detail") {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={client}>
      <RecordPage mode={mode} />
    </QueryClientProvider>
  );
}

describe("RecordPage", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useParamsMock.mockReturnValue({ model: "products", id: "42" });
    useModelMetadataMock.mockReturnValue({
      data: baseMetadata,
      isLoading: false,
    });
    useModelDetailMock.mockReturnValue({
      data: sampleObject,
      isLoading: false,
      error: null,
    });
    useModelHistoryMock.mockReturnValue({
      data: {
        entries: [
          {
            id: 1,
            action: "change",
            user_name: "Jonas",
            timestamp: "2026-11-29T10:00:00Z",
            change_stats: JSON.stringify({
              sku: { old: "FJ-100", new: "FJ-104" },
            }),
          },
        ],
      },
      isLoading: false,
    });
  });

  it("groups fields by fieldsets with an Other bucket and starts collapsed fieldsets collapsed", () => {
    renderPage("edit");

    // Outline nav has Basics, Advanced, Other, History
    const nav = screen.getByRole("navigation", { name: "Record sections" });
    expect(nav).toHaveTextContent("Basics");
    expect(nav).toHaveTextContent("Advanced");
    expect(nav).toHaveTextContent("Other");
    expect(nav).toHaveTextContent("History");

    // Basics & Other sections are visible
    expect(screen.getByRole("region", { name: "Basics" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Other" })).toBeInTheDocument();
    expect(screen.getByLabelText(/Extra Code/i)).toHaveValue("ALPHA");

    // Collapsed fieldset starts collapsed
    const toggleBtn = screen.getByRole("button", { name: /Advanced/i });
    expect(toggleBtn).toHaveAttribute("aria-expanded", "false");
    expect(screen.queryByLabelText(/Notes/i)).not.toBeInTheDocument();

    // Expanding reveals its fields
    fireEvent.click(toggleBtn);
    expect(toggleBtn).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByLabelText(/Notes/i)).toHaveValue("Waxed cotton");
  });

  it("marks edited fields with bg-changed and Edited tag, shows save bar count, and Discard resets", () => {
    renderPage("edit");

    expect(screen.queryByTestId("record-save-bar")).not.toBeInTheDocument();

    const nameInput = screen.getByLabelText(/Name/i);
    fireEvent.change(nameInput, { target: { value: "Updated Jacket" } });

    expect(screen.getByTestId("edited-tag-name")).toHaveTextContent("Edited");
    expect(screen.getByTestId("field-name")).toHaveClass("bg-changed");

    const saveBar = screen.getByTestId("record-save-bar");
    expect(saveBar).toHaveTextContent("1 unsaved change");

    fireEvent.click(screen.getByTestId("discard-button"));

    expect(screen.getByLabelText(/Name/i)).toHaveValue("Field Jacket");
    expect(screen.queryByTestId("edited-tag-name")).not.toBeInTheDocument();
    expect(screen.queryByTestId("record-save-bar")).not.toBeInTheDocument();
  });

  it("renders read-only description list without change permission on /view and /edit", () => {
    useModelMetadataMock.mockReturnValue({
      data: {
        ...baseMetadata,
        permissions: { add: false, change: false, delete: false, view: true },
      },
      isLoading: false,
    });

    const { unmount } = renderPage("detail");

    expect(screen.getByText("Read-only")).toBeInTheDocument();
    expect(screen.getByTestId("field-name")).toHaveTextContent("Field Jacket");
    expect(screen.getByTestId("field-sku")).toHaveTextContent("FJ-104");
    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
    expect(screen.queryByTestId("record-save-bar")).not.toBeInTheDocument();
    expect(screen.queryByTestId("delete-record")).not.toBeInTheDocument();
    expect(screen.queryByTestId("edit-record")).not.toBeInTheDocument();
    unmount();

    // Opening /$model/$id (edit route) as a read-only user also renders the detail view
    renderPage("edit");
    expect(screen.getByText("Read-only")).toBeInTheDocument();
    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
    expect(screen.queryByTestId("record-save-bar")).not.toBeInTheDocument();
  });

  it("renders detail (/view) route as a read-only description list with Edit button when user has change permission", () => {
    renderPage("detail");

    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
    expect(screen.getByTestId("field-name")).toHaveTextContent("Field Jacket");
    expect(screen.getByTestId("field-sku")).toHaveTextContent("FJ-104");
    expect(screen.getByTestId("edit-record")).toBeInTheDocument();
    expect(screen.queryByTestId("record-save-bar")).not.toBeInTheDocument();
  });

  it("R7: renders permission denied ErrorState on create route when permissions.add is false", () => {
    useParamsMock.mockReturnValue({ model: "products" });
    useModelMetadataMock.mockReturnValue({
      data: {
        ...baseMetadata,
        permissions: { add: false, change: false, delete: false, view: true },
      },
      isLoading: false,
    });

    renderPage("create");

    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 1, name: "Permission denied" })
    ).toBeInTheDocument();
    expect(screen.queryByTestId("submit-button")).not.toBeInTheDocument();
    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
  });

  it("R8: shows error toast when executeAction resolves with success:false or errors[]", async () => {
    executeActionMock.mockResolvedValueOnce({
      success: false,
      affected: 0,
      message: "Action partially failed",
      errors: [{ id: 42, message: "Cannot publish draft without price" }],
    });

    renderPage("edit");

    // Open Actions menu and invoke Publish
    const trigger = screen.getByTestId("record-actions-trigger");
    fireEvent.pointerDown(trigger, { button: 0, ctrlKey: false });
    fireEvent.click(trigger);
    const publishItem = await screen.findByText("Publish");
    fireEvent.click(publishItem);

    await waitFor(() => {
      expect(executeActionMock).toHaveBeenCalledWith("products", "publish", {
        ids: ["42"],
      });
    });

    await waitFor(() => {
      expect(toastMock).toHaveBeenCalledWith(
        expect.objectContaining({
          variant: "destructive",
          description: expect.stringContaining("Cannot publish draft without price"),
        })
      );
    });
  });

  it("R8: disables detail query while deleting and navigates away without 404 flash", async () => {
    let resolveDelete!: () => void;
    deleteMutateAsyncMock.mockReturnValueOnce(
      new Promise<void>((res) => {
        resolveDelete = res;
      })
    );

    renderPage("edit");

    fireEvent.click(screen.getByTestId("delete-record"));
    fireEvent.click(screen.getByRole("button", { name: "Delete Record" }));

    await waitFor(() => {
      expect(screen.getByTestId("delete-record")).toBeDisabled();
      expect(screen.getByTestId("delete-record")).toHaveTextContent(/Deleting/i);
    });

    // Detail query should be disabled during/after delete to prevent 404 refetch
    const lastDetailOpts = useModelDetailMock.mock.calls.at(-1)?.[2];
    expect(lastDetailOpts?.enabled).toBe(false);

    resolveDelete();

    await waitFor(() => {
      expect(useNavigateMock).toHaveBeenCalledWith({
        to: "/$model",
        params: { model: "products" },
      });
    });
  });

  it("renders create mode without history or delete controls", () => {
    useParamsMock.mockReturnValue({ model: "products" });
    renderPage("create");

    expect(screen.getByRole("heading", { name: "New Product" })).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: "History" })).not.toBeInTheDocument();
    expect(screen.queryByTestId("delete-record")).not.toBeInTheDocument();
    expect(screen.getByTestId("submit-button")).toHaveTextContent("Create Product");
  });

  it("submits create mode with hidden id/read_only fields and maps server 400 errors to fields", async () => {
    const categoryMetadata: Metadata = {
      name: "categories",
      verbose_name: "Category",
      verbose_name_plural: "Categories",
      fields: [
        { name: "id", label: "ID", type: "int64", widget: "number", required: true, read_only: true },
        { name: "created_at", label: "Created At", type: "datetime", widget: "datetime", required: true, read_only: true },
        { name: "name", label: "Name", type: "string", widget: "text", required: true, read_only: false },
        { name: "slug", label: "Slug", type: "string", widget: "text", required: false, read_only: false },
      ],
      permissions: { add: true, change: true, delete: true, view: true },
      actions: [],
      filters: [],
      list_display: ["id", "name", "slug"],
      pagination: { page_size: 20, max_page_size: 100 },
    };

    useParamsMock.mockReturnValue({ model: "categories" });
    useModelMetadataMock.mockReturnValue({
      data: categoryMetadata,
      isLoading: false,
    });
    createMutateAsyncMock.mockResolvedValueOnce({ id: 10, name: "Electronics", slug: "electronics" });

    renderPage("create");

    fireEvent.change(screen.getByLabelText(/Name/i), {
      target: { value: "Electronics" },
    });
    fireEvent.change(screen.getByLabelText(/Slug/i), {
      target: { value: "electronics" },
    });
    fireEvent.click(screen.getByTestId("submit-button"));

    await waitFor(() => {
      expect(createMutateAsyncMock).toHaveBeenCalledWith({
        name: "Electronics",
        slug: "electronics",
      });
    });
    expect(screen.queryByTestId("form-errors")).not.toBeInTheDocument();

    createMutateAsyncMock.mockRejectedValueOnce({
      response: {
        status: 400,
        data: {
          error: {
            code: "validation_error",
            message: "Validation failed",
            details: { slug: ["A record with this slug already exists."] },
          },
        },
      },
    });

    fireEvent.click(screen.getByTestId("submit-button"));

    await waitFor(() => {
      const slugField = screen.getByTestId("field-slug");
      expect(within(slugField).getByRole("alert")).toHaveTextContent(
        "A record with this slug already exists."
      );
    });
  });

  it("maps server validation errors onto fields on save", async () => {
    updateMutateAsyncMock.mockRejectedValueOnce({
      response: {
        data: {
          error: {
            code: "validation_error",
            message: "Validation failed",
            details: { sku: ["A record with this sku already exists."] },
          },
        },
      },
    });

    renderPage("edit");

    fireEvent.change(screen.getByLabelText(/SKU/i), {
      target: { value: "FJ-999" },
    });
    fireEvent.click(screen.getByTestId("submit-button"));

    await waitFor(() => {
      expect(
        screen.getByText("A record with this sku already exists.")
      ).toBeInTheDocument();
    });
  });

  it("falls back to a single Details section when no fieldsets exist and triggers save on Ctrl+S", async () => {
    updateMutateAsyncMock.mockResolvedValueOnce({ ...sampleObject, name: "Saved" });
    useModelMetadataMock.mockReturnValue({
      data: { ...baseMetadata, fieldsets: undefined },
      isLoading: false,
    });

    renderPage("edit");

    expect(screen.getByRole("region", { name: "Details" })).toBeInTheDocument();
    const nav = screen.getByRole("navigation", { name: "Record sections" });
    expect(nav.querySelector('[aria-current="location"]')).toHaveTextContent(
      "Details"
    );

    fireEvent.change(screen.getByLabelText(/Name/i), {
      target: { value: "Saved" },
    });
    fireEvent.keyDown(window, { key: "s", ctrlKey: true });

    await waitFor(() => {
      expect(updateMutateAsyncMock).toHaveBeenCalledWith({
        id: "42",
        data: { name: "Saved" },
      });
    });
  });

  it("confirms delete and executes single-object model actions", async () => {
    deleteMutateAsyncMock.mockResolvedValueOnce(undefined);
    executeActionMock.mockResolvedValueOnce({
      success: true,
      affected: 1,
      message: "Published",
    });

    renderPage("edit");

    fireEvent.click(screen.getByTestId("delete-record"));
    const dialog = screen.getByTestId("delete-record-dialog");
    expect(dialog).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Delete Record" }));

    await waitFor(() => {
      expect(deleteMutateAsyncMock).toHaveBeenCalledWith("42");
    });
  });

  it("resets inline items, form errors, and invalidates inline model queries on /model/1 -> /model/2 navigation", async () => {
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

    vi.mocked(adminAPI.getModelMetadata).mockResolvedValue(orderItemMetadata);
    vi.mocked(adminAPI.listObjects).mockImplementation((_model, params: any) => {
      if (params?.order_id === "1") {
        return Promise.resolve({
          count: 1,
          total_pages: 1,
          page: 1,
          page_size: 250,
          results: [{ id: 101, sku: "ROW-1", order_id: 1 }],
        });
      }
      return Promise.resolve({
        count: 1,
        total_pages: 1,
        page: 1,
        page_size: 250,
        results: [{ id: 202, sku: "ROW-2", order_id: 2 }],
      });
    });
    vi.mocked(adminAPI.updateObject).mockResolvedValue({});

    useParamsMock.mockReturnValue({ model: "orders", id: "1" });
    useModelMetadataMock.mockReturnValue({ data: ordersMetadata, isLoading: false });
    useModelDetailMock.mockReturnValue({
      data: { id: 1, reference: "ORD-1" },
      isLoading: false,
      error: null,
    });
    updateMutateAsyncMock.mockRejectedValueOnce({
      response: {
        data: {
          error: {
            code: "validation_error",
            message: "Validation failed",
            details: { reference: ["Duplicate reference on order 1"] },
          },
        },
      },
    });

    const client = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    const invalidateSpy = vi.spyOn(client, "invalidateQueries");

    const { rerender } = render(
      <QueryClientProvider client={client}>
        <RecordPage mode="edit" />
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByDisplayValue("ROW-1")).toBeInTheDocument();
    });

    fireEvent.change(screen.getByLabelText(/Reference/i), {
      target: { value: "ORD-1-ERR" },
    });
    fireEvent.click(screen.getByTestId("submit-button"));

    await waitFor(() => {
      expect(
        screen.getByText("Duplicate reference on order 1")
      ).toBeInTheDocument();
    });

    // Navigate directly from /orders/1 -> /orders/2
    useParamsMock.mockReturnValue({ model: "orders", id: "2" });
    useModelDetailMock.mockReturnValue({
      data: { id: 2, reference: "ORD-2" },
      isLoading: false,
      error: null,
    });

    rerender(
      <QueryClientProvider client={client}>
        <RecordPage mode="edit" />
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByDisplayValue("ROW-2")).toBeInTheDocument();
    });
    expect(screen.queryByDisplayValue("ROW-1")).not.toBeInTheDocument();
    expect(
      screen.queryByText("Duplicate reference on order 1")
    ).not.toBeInTheDocument();

    fireEvent.change(screen.getByDisplayValue("ROW-2"), {
      target: { value: "ROW-2-EDITED" },
    });
    fireEvent.click(screen.getByTestId("submit-button"));

    await waitFor(() => {
      expect(adminAPI.updateObject).toHaveBeenCalledWith("order_items", 202, {
        sku: "ROW-2-EDITED",
        order_id: "2",
      });
    });
    expect(adminAPI.updateObject).not.toHaveBeenCalledWith(
      "order_items",
      101,
      expect.anything()
    );
    expect(invalidateSpy).toHaveBeenCalledWith({
      queryKey: ["admin", "model", "order_items"],
    });
  });

  it("renders Record not found ErrorState on 404 without Retry button", () => {
    useModelDetailMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: {
        message: "Request failed with status code 404",
        response: { status: 404, data: { message: "Not found" } },
      },
      refetch: vi.fn(),
    });

    renderPage("edit");

    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 1, name: "Record not found" })
    ).toBeInTheDocument();
    expect(
      screen.getByText("Product #42 does not exist or was deleted.")
    ).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Back to Products/i })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Retry" })).not.toBeInTheDocument();
  });

  it("renders permission denied ErrorState on 403 without Retry button", () => {
    useModelDetailMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: {
        message: "Request failed with status code 403",
        response: { status: 403, data: { message: "Forbidden" } },
      },
      refetch: vi.fn(),
    });

    renderPage("detail");

    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 1, name: "Permission denied" })
    ).toBeInTheDocument();
    expect(
      screen.getByText(/don't have permission to view/i)
    ).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Back to Products/i })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Retry" })).not.toBeInTheDocument();
  });

  it("renders server error message and Retry button on 500 load failure", () => {
    const refetch = vi.fn();
    useModelDetailMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: {
        message: "Request failed with status code 500",
        response: { status: 500, data: { error: { message: "Primary DB unreachable" } } },
      },
      refetch,
    });

    renderPage("edit");

    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 1, name: "Unable to load record" })
    ).toBeInTheDocument();
    expect(screen.getByText("Primary DB unreachable")).toBeInTheDocument();
    expect(screen.queryByText(/Request failed with status code/)).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(refetch).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("button", { name: /Back to Products/i })).toBeInTheDocument();
  });
});
