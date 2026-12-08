import { describe, expect, it, vi, beforeEach } from "vitest";
import { act, render, screen, fireEvent } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import ModelListPage from "./ModelListPage";
import { DENSITY_STORAGE_KEY } from "../components/layout/DensityToggle";

const useNavigateMock = vi.hoisted(() => vi.fn());
const useParamsMock = vi.hoisted(() => vi.fn());
const useModelMetadataMock = vi.hoisted(() => vi.fn());
const useModelListMock = vi.hoisted(() => vi.fn());
const useDeleteObjectMock = vi.hoisted(() => vi.fn());
const useBulkDeleteMock = vi.hoisted(() => vi.fn());
const useSavedViewsMock = vi.hoisted(() => vi.fn());
const useSaveSavedViewMock = vi.hoisted(() => vi.fn());
const useDeleteSavedViewMock = vi.hoisted(() => vi.fn());
const useModelDetailMock = vi.hoisted(() => vi.fn());
const useModelHistoryMock = vi.hoisted(() => vi.fn());
const useLogoutMock = vi.hoisted(() => vi.fn());

vi.mock("@tanstack/react-router", () => ({
  useNavigate: () => useNavigateMock,
  useParams: () => useParamsMock(),
  useLocation: () => ({ pathname: "/products" }),
  Link: ({ children, to, params, onClick }: any) => (
    <a href={to.replace("$model", params?.model).replace("$id", params?.id)} onClick={onClick}>
      {children}
    </a>
  ),
}));

vi.mock("../api/hooks/adminHooks", () => ({
  useModelMetadata: (...args: any[]) => useModelMetadataMock(...args),
  useModelList: (...args: any[]) => useModelListMock(...args),
  useModelDetail: (...args: any[]) => useModelDetailMock(...args),
  useModelHistory: (...args: any[]) => useModelHistoryMock(...args),
  useDeleteObject: (...args: any[]) => useDeleteObjectMock(...args),
  useBulkDelete: (...args: any[]) => useBulkDeleteMock(...args),
  useSavedViews: (...args: any[]) => useSavedViewsMock(...args),
  useSaveSavedView: (...args: any[]) => useSaveSavedViewMock(...args),
  useDeleteSavedView: (...args: any[]) => useDeleteSavedViewMock(...args),
  useLogout: (...args: any[]) => useLogoutMock(...args),
  useModels: () => ({ data: { models: [] } }),
  useConfig: () => ({ data: {} }),
  adminKeys: {
    model: () => ["admin", "model"],
    savedViews: () => ["admin", "saved-views"],
  },
}));

vi.mock("../hooks/use-toast", () => ({
  useToast: () => ({ toast: vi.fn() }),
}));

vi.mock("../hooks/useUIComponent", () => ({
  useUIComponent: (_override: any, defaultComp: any) => defaultComp,
}));

describe("ModelListPage", () => {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });

  const mockMetadata = {
    name: "products",
    verbose_name: "Product",
    verbose_name_plural: "Products",
    description: "Product management",
    list_display: ["id", "title", "price"],
    fields: [
      { name: "id", label: "ID", type: "integer", widget: "number", required: true, read_only: true },
      { name: "title", label: "Title", type: "text", widget: "text", required: true, read_only: false },
      { name: "price", label: "Price", type: "number", widget: "number", required: true, read_only: false },
    ],
    permissions: { view: true, add: true, change: true, delete: true },
    actions: [{ name: "publish", label: "Publish Products" }],
    filters: [],
    pagination: { page_size: 20, max_page_size: 100 },
  };

  const mockListData = {
    count: 2,
    total_pages: 1,
    page: 1,
    page_size: 20,
    results: [
      { id: 1, title: "Laptop Pro", price: 1299 },
      { id: 2, title: "Wireless Mouse", price: 49 },
    ],
  };

  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    delete document.documentElement.dataset.density;
    window.history.replaceState(null, "", "/products");
    useParamsMock.mockReturnValue({ model: "products" });
    useModelMetadataMock.mockReturnValue({ data: mockMetadata, isLoading: false, error: null });
    useModelListMock.mockReturnValue({ data: mockListData, isLoading: false, error: null });
    useDeleteObjectMock.mockReturnValue({ mutateAsync: vi.fn(), isPending: false });
    useBulkDeleteMock.mockReturnValue({ mutateAsync: vi.fn(), isPending: false });
    useSavedViewsMock.mockReturnValue({ data: { views: [] } });
    useSaveSavedViewMock.mockReturnValue({ mutateAsync: vi.fn(), isPending: false });
    useDeleteSavedViewMock.mockReturnValue({ mutateAsync: vi.fn(), isPending: false });
    useModelDetailMock.mockReturnValue({
      data: { id: 1, title: "Laptop Pro", price: 1299 },
      isLoading: false,
      error: null,
    });
    useModelHistoryMock.mockReturnValue({ data: { entries: [] }, isLoading: false });
    useLogoutMock.mockReturnValue({ mutate: vi.fn(), isPending: false });
  });

  it("renders table rows and column headers", () => {
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );
    expect(screen.getAllByText("Products").length).toBeGreaterThan(0);
    expect(screen.getByText("Laptop Pro")).toBeInTheDocument();
    expect(screen.getByText("Wireless Mouse")).toBeInTheDocument();
  });

  it("enables bulk actions when items are selected", () => {
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    const selectAllCheckbox = screen.getByTestId("select-all");
    fireEvent.click(selectAllCheckbox);

    expect(screen.getByText("2 selected")).toBeInTheDocument();
  });

  it("shows bulk delete button when items are selected and delete permission is true", () => {
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    const selectAllCheckbox = screen.getByTestId("select-all");
    fireEvent.click(selectAllCheckbox);

    const bulkDeleteBtn = screen.getByTestId("bulk-delete-button");
    expect(bulkDeleteBtn).toBeInTheDocument();
    expect(bulkDeleteBtn).toHaveTextContent("Delete (2)");
  });

  it("keeps row selections while navigating between table pages", () => {
    useModelListMock.mockImplementation((_model: string, params: { page: number }) => ({
      data: {
        count: 4, total_pages: 2, page: params.page, page_size: 2,
        results: params.page === 1
          ? [{ id: 1, title: "First" }, { id: 2, title: "Second" }]
          : [{ id: 3, title: "Third" }, { id: 4, title: "Fourth" }],
      },
      isLoading: false, error: null,
    }));
    render(<QueryClientProvider client={queryClient}><ModelListPage /></QueryClientProvider>);

    fireEvent.click(screen.getByTestId("select-1"));
    fireEvent.click(screen.getByTestId("pagination-next"));
    expect(screen.getByText("1 selected")).toBeInTheDocument();
    expect(screen.getByTestId("select-all")).not.toBeChecked();
    fireEvent.click(screen.getByTestId("select-all"));
    expect(screen.getByText("3 selected")).toBeInTheDocument();
    fireEvent.click(screen.getByTestId("pagination-prev"));
    expect(screen.getByTestId("select-1")).toBeChecked();
    expect(screen.getByTestId("select-2")).not.toBeChecked();
  });

  it("confirms Delete Selected with the current selection count", () => {
    render(<QueryClientProvider client={queryClient}><ModelListPage /></QueryClientProvider>);
    fireEvent.click(screen.getByTestId("select-1"));
    fireEvent.click(screen.getByTestId("bulk-delete-button"));
    expect(screen.getByTestId("bulk-delete-dialog")).toHaveTextContent("Delete 1 Product");
    expect(screen.getByTestId("bulk-delete-dialog")).toHaveTextContent("delete 1 selected records");
    fireEvent.click(screen.getByTestId("bulk-delete-dialog-cancel"));
    fireEvent.click(screen.getByTestId("select-2"));
    fireEvent.click(screen.getByTestId("bulk-delete-button"));
    expect(screen.getByTestId("bulk-delete-dialog")).toHaveTextContent("Delete 2 Products");
  });

  it("toggles column sorting when header sort buttons are clicked", () => {
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    const sortButton = screen.getByTestId("sort-title");
    expect(sortButton).toHaveAttribute("title", "Sort by Title");
    fireEvent.click(sortButton);

    // The list query should now include ascending ordering for title.
    const calls = useModelListMock.mock.calls;
    const lastParams = calls[calls.length - 1][1];
    expect(lastParams.ordering).toBe("title");

    fireEvent.click(sortButton);
    const calls2 = useModelListMock.mock.calls;
    expect(calls2[calls2.length - 1][1].ordering).toBe("-title");
  });

  it("only enables sorting and direct record navigation for configured columns", () => {
    useModelMetadataMock.mockReturnValue({
      data: { ...mockMetadata, sortable_by: ["title"], list_display_links: ["price"] },
      isLoading: false,
      error: null,
    });
    render(<QueryClientProvider client={queryClient}><ModelListPage /></QueryClientProvider>);

    expect(screen.queryByTestId("sort-id")).not.toBeInTheDocument();
    expect(screen.queryByTestId("sort-price")).not.toBeInTheDocument();
    fireEvent.click(screen.getByTestId("sort-title"));
    expect(useModelListMock.mock.lastCall?.[1].ordering).toBe("title");

    fireEvent.click(screen.getByText("Laptop Pro"));
    expect(screen.getByTestId("record-inspector")).toBeInTheDocument();
    fireEvent.keyDown(document.body, { key: "Escape" });
    const recordLink = screen.getByRole("link", { name: "1299" });
    expect(recordLink).toHaveAttribute("href", "/products/1");
    fireEvent.click(recordLink);
    expect(screen.queryByTestId("record-inspector")).not.toBeInTheDocument();
  });

  it("saves the search currently in the toolbar", () => {
    const save = vi.fn().mockResolvedValue({});
    useSaveSavedViewMock.mockReturnValue({ mutateAsync: save, isPending: false });
    render(<QueryClientProvider client={queryClient}><ModelListPage /></QueryClientProvider>);

    fireEvent.change(screen.getByTestId("search-input"), { target: { value: "desk lamp" } });
    fireEvent.click(screen.getByTestId("save-view-button"));
    fireEvent.change(screen.getByTestId("save-view-name"), { target: { value: "Desk lamps" } });
    fireEvent.click(screen.getByTestId("save-view-confirm"));
    expect(save).toHaveBeenCalledWith(expect.objectContaining({ name: "Desk lamps", search: "desk lamp" }));
  });

  it("renders pagination status, page-size control and prev/next buttons", () => {
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    expect(screen.getByTestId("pagination-status")).toHaveTextContent(
      /of 2$/
    );
    expect(screen.getByTestId("page-size-select")).toBeInTheDocument();
    const prev = screen.getByTestId("pagination-prev");
    const next = screen.getByTestId("pagination-next");
    expect(prev).toBeDisabled();
    // Single page of results: next is disabled too.
    expect(next).toBeDisabled();
  });

  it("opens the save-view dialog instead of a native prompt", () => {
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    expect(
      screen.queryByTestId("save-view-dialog")
    ).not.toBeInTheDocument();
    fireEvent.click(screen.getByTestId("save-view-button"));
    expect(screen.getByTestId("save-view-dialog")).toBeInTheDocument();
    expect(screen.getByTestId("save-view-name")).toBeInTheDocument();
    expect(screen.getByTestId("save-view-confirm")).toBeDisabled();
  });

  it("shows a retry button when the list query fails", () => {
    useModelListMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: new Error("boom"),
      refetch: vi.fn(),
    });
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    expect(screen.getByText("Could not load records")).toBeInTheDocument();
    expect(screen.getByTestId("list-retry")).toBeInTheDocument();
  });

  it("renders server error message instead of axios status text and keeps retry for 5xx", () => {
    useModelListMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: {
        message: "Request failed with status code 500",
        response: { status: 500, data: { error: { message: "Database timeout" } } },
      },
      refetch: vi.fn(),
    });
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 1, name: "Could not load records" })
    ).toBeInTheDocument();
    expect(screen.getByText("Database timeout")).toBeInTheDocument();
    expect(screen.queryByText(/Request failed with status code/)).not.toBeInTheDocument();
    expect(screen.getByTestId("list-retry")).toBeInTheDocument();
  });

  it("renders permission denied without retry for 403 list error", () => {
    useModelListMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: {
        message: "Request failed with status code 403",
        response: { status: 403, data: { code: "forbidden", message: "Forbidden" } },
      },
      refetch: vi.fn(),
    });
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByText("You don't have permission to view Products.")
    ).toBeInTheDocument();
    expect(screen.queryByTestId("list-retry")).not.toBeInTheDocument();
  });

  it("renders not-found error state without retry for 404 list error", () => {
    useModelListMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: {
        message: "Request failed with status code 404",
        response: { status: 404, data: { message: "Model endpoint not found" } },
      },
      refetch: vi.fn(),
    });
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 1 })).toBeInTheDocument();
    expect(screen.getByText("Model endpoint not found")).toBeInTheDocument();
    expect(screen.queryByTestId("list-retry")).not.toBeInTheDocument();
  });

  it("renders ErrorState inside AdminLayout instead of a blank page when metadata fails", () => {
    useModelMetadataMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: {
        message: "Request failed with status code 404",
        response: { status: 404, data: { message: "Not found" } },
      },
      refetch: vi.fn(),
    });
    useModelListMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    });
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 1, name: "Model not found" })
    ).toBeInTheDocument();
    expect(
      screen.getByText('No model named "products" is registered.')
    ).toBeInTheDocument();
  });

  it("keeps previous rows and search input mounted with aria-busy while refetching", () => {
    useModelListMock.mockReturnValue({
      data: mockListData,
      isLoading: false,
      isFetching: true,
      error: null,
      refetch: vi.fn(),
    });
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    expect(screen.getByTestId("search-input")).toBeInTheDocument();
    expect(screen.getByText("Laptop Pro")).toBeInTheDocument();
    expect(screen.queryByLabelText("Loading records")).not.toBeInTheDocument();
    expect(screen.getByTestId("list-table-region")).toHaveAttribute("aria-busy", "true");
  });

  it("offers to clear search and filters when nothing matches", () => {
    vi.useFakeTimers();
    try {
      useModelListMock.mockReturnValue({
        data: { count: 0, total_pages: 0, page: 1, page_size: 20, results: [] },
        isLoading: false,
        error: null,
      });
      render(
        <QueryClientProvider client={queryClient}>
          <ModelListPage />
        </QueryClientProvider>
      );

      fireEvent.change(screen.getByTestId("search-input"), {
        target: { value: "zzz-no-match" },
      });
      act(() => {
        vi.advanceTimersByTime(400);
      });
      expect(screen.getByText("No results found")).toBeInTheDocument();
      expect(screen.getByTestId("clear-filters")).toBeInTheDocument();
    } finally {
      vi.useRealTimers();
    }
  });

  it("clears the search input via the clear button", () => {
    vi.useFakeTimers();
    try {
      render(
        <QueryClientProvider client={queryClient}>
          <ModelListPage />
        </QueryClientProvider>
      );

      const input = screen.getByTestId("search-input") as HTMLInputElement;
      fireEvent.change(input, { target: { value: "lap" } });
      expect(screen.getByTestId("clear-search")).toBeInTheDocument();
      fireEvent.click(screen.getByTestId("clear-search"));
      expect(input.value).toBe("");
    } finally {
      vi.useRealTimers();
    }
  });

  it("opens inspector on row click, syncs ?open param, and closes on Esc returning focus to the row", () => {
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    const row = screen.getByText("Laptop Pro").closest("tr")!;
    fireEvent.click(row);

    expect(screen.getByTestId("record-inspector")).toBeInTheDocument();
    expect(window.location.search).toContain("open=1");

    fireEvent.keyDown(document.body, { key: "Escape" });
    expect(screen.queryByTestId("record-inspector")).not.toBeInTheDocument();
    expect(window.location.search).not.toContain("open=");
    expect(row).toHaveFocus();
  });

  it("opens inspector initially from ?open=2 query parameter", () => {
    window.history.replaceState(null, "", "/products?open=2");
    useModelDetailMock.mockReturnValue({
      data: { id: 2, title: "Wireless Mouse", price: 49 },
      isLoading: false,
      error: null,
    });

    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    const inspector = screen.getByTestId("record-inspector");
    expect(inspector).toBeInTheDocument();
    expect(inspector).toHaveTextContent("Wireless Mouse");
  });

  it("navigates to full record on Ctrl/Cmd-click of a row", () => {
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    const row = screen.getByText("Laptop Pro").closest("tr")!;
    fireEvent.click(row, { ctrlKey: true });

    expect(useNavigateMock).toHaveBeenCalledWith({
      to: "/$model/$id",
      params: { model: "products", id: "1" },
    });
    expect(screen.queryByTestId("record-inspector")).not.toBeInTheDocument();
  });

  it("requires confirmation with count and label for dangerous bulk actions", () => {
    useModelMetadataMock.mockReturnValue({
      data: {
        ...mockMetadata,
        actions: [{ name: "archive", label: "Archive Products", dangerous: true }],
      },
      isLoading: false,
      error: null,
    });

    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    fireEvent.click(screen.getByTestId("select-1"));
    fireEvent.click(screen.getByTestId("bulk-action-archive"));

    const dialog = screen.getByTestId("bulk-action-dialog");
    expect(dialog).toHaveTextContent("Archive Products");
    expect(dialog).toHaveTextContent("1 selected record");
  });

  it("restores saved search, filters, ordering, and display", () => {
    useSavedViewsMock.mockReturnValue({
      data: {
        views: [
          {
            id: "v1",
            name: "Expensive",
            search: "laptop",
            filters: { status: "active" },
            ordering: ["-price"],
            display: ["title"],
            created_at: "",
            updated_at: "",
          },
        ],
      },
    });

    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    fireEvent.click(screen.getByTestId("view-tab-v1"));
    const calls = useModelListMock.mock.calls;
    const lastParams = calls[calls.length - 1][1];
    expect(lastParams.ordering).toBe("-price");
    expect(lastParams.status).toBe("active");
    expect(screen.getByTestId("search-input")).toHaveValue("laptop");
    expect(lastParams.search).toBe("laptop");
    fireEvent.click(screen.getByTestId("view-tab-all"));
    expect(screen.getByTestId("search-input")).toHaveValue("");
    expect(useModelListMock.mock.lastCall?.[1].search).toBeUndefined();
    fireEvent.click(screen.getByTestId("view-tab-v1"));
    expect(screen.queryByTestId("sort-price")).not.toBeInTheDocument();
    expect(screen.getByTestId("sort-title")).toBeInTheDocument();
  });

  it("syncs list toolbar density toggle with DensityToggle, GlobalSearch, localStorage, and html[data-density]", () => {
    render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    const toolbarCompact = screen.getByRole("button", { name: "Compact density" });
    const toolbarComfortable = screen.getByRole("button", { name: "Comfortable density" });
    const topbarToggle = screen.getByTestId("density-toggle");

    expect(document.documentElement.dataset.density).toBeUndefined();
    expect(toolbarComfortable).toHaveAttribute("aria-pressed", "true");
    expect(topbarToggle).toHaveAttribute("aria-pressed", "false");

    fireEvent.click(toolbarCompact);

    expect(document.documentElement.dataset.density).toBe("compact");
    expect(localStorage.getItem(DENSITY_STORAGE_KEY)).toBe("compact");
    expect(toolbarCompact).toHaveAttribute("aria-pressed", "true");
    expect(topbarToggle).toHaveAttribute("aria-pressed", "true");

    fireEvent.click(screen.getByTestId("global-search-trigger"));
    expect(screen.getByText("Switch to comfortable density")).toBeInTheDocument();

    fireEvent.click(topbarToggle);

    expect(document.documentElement.dataset.density).toBeUndefined();
    expect(localStorage.getItem(DENSITY_STORAGE_KEY)).toBe("comfortable");
    expect(toolbarComfortable).toHaveAttribute("aria-pressed", "true");
    expect(toolbarCompact).toHaveAttribute("aria-pressed", "false");
    expect(topbarToggle).toHaveAttribute("aria-pressed", "false");
  });

  it("resets filters, pagination, and search without cross-model leakage when switching models", () => {
    window.history.replaceState(null, "", "/products?search=shirt&page=2&status=active");
    useParamsMock.mockReturnValue({ model: "products" });

    const { rerender } = render(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    expect(useModelListMock).toHaveBeenCalledWith("products", {
      page: 2,
      page_size: 20,
      search: "shirt",
      ordering: undefined,
      status: "active",
    });

    // Navigate to /orders
    window.history.replaceState(null, "", "/orders");
    useParamsMock.mockReturnValue({ model: "orders" });
    useModelMetadataMock.mockReturnValue({
      data: { ...mockMetadata, name: "orders", verbose_name: "Order", verbose_name_plural: "Orders" },
      isLoading: false,
      error: null,
    });
    useModelListMock.mockClear();

    rerender(
      <QueryClientProvider client={queryClient}>
        <ModelListPage />
      </QueryClientProvider>
    );

    expect(useModelListMock).toHaveBeenCalled();
    for (const [modelArg, paramsArg] of useModelListMock.mock.calls) {
      expect(modelArg).toBe("orders");
      expect(paramsArg).toEqual({
        page: 1,
        page_size: 20,
        search: undefined,
        ordering: undefined,
      });
    }
    expect(window.location.pathname + window.location.search).toBe("/orders");
    expect(screen.getByTestId("search-input")).toHaveValue("");
  });
});
