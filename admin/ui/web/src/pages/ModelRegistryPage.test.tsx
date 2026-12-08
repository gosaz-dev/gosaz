import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, within } from "@testing-library/react";
import ModelRegistryPage from "./ModelRegistryPage";

const useMetadataMock = vi.hoisted(() => vi.fn());
const useModelMetadataMock = vi.hoisted(() => vi.fn());
const useNavigateMock = vi.hoisted(() => vi.fn());
const useSearchMock = vi.hoisted(() => vi.fn());

vi.mock("@tanstack/react-router", () => ({
  Link: ({ children, to, params }: any) => {
    const href = params?.model ? to.replace("$model", params.model) : to;
    return <a href={href}>{children}</a>;
  },
  useNavigate: () => useNavigateMock,
  useSearch: () => useSearchMock(),
  useLocation: () => ({ pathname: "/registry" }),
  useParams: () => ({}),
}));

vi.mock("../api/hooks/adminHooks", () => ({
  useMetadata: () => useMetadataMock(),
  useModels: () => useMetadataMock(),
  useModelMetadata: (...args: any[]) => useModelMetadataMock(...args),
  useConfig: () => ({ data: {} }),
  useLogout: () => ({ mutate: vi.fn(), isPending: false }),
}));

describe("ModelRegistryPage", () => {
  const mockModels = [
    {
      name: "products",
      verbose_name: "Product",
      verbose_name_plural: "Products",
      count: 42,
      permissions: { view: true, add: true, change: true, delete: true },
    },
    {
      name: "orders",
      verbose_name: "Order",
      verbose_name_plural: "Orders",
      count: 15,
      permissions: { view: true, add: false, change: true, delete: false },
    },
  ];

  const mockProductDetail = {
    contract_version: 1,
    name: "products",
    verbose_name: "Product",
    verbose_name_plural: "Products",
    fields: [
      {
        name: "id",
        type: "integer",
        label: "ID",
        required: false,
        read_only: true,
        primary: true,
        widget: "number",
      },
      {
        name: "sku",
        type: "string",
        label: "SKU",
        required: true,
        read_only: false,
        unique: true,
        widget: "text",
      },
      {
        name: "status",
        type: "string",
        label: "Status",
        required: true,
        read_only: false,
        widget: "select",
      },
    ],
    relations: [
      {
        name: "brand",
        type: "foreign_key",
        related_model: "brands",
        label: "Brand",
      },
    ],
    fieldsets: [
      {
        name: "Basics",
        fields: ["sku", "status"],
        description: "Core product attributes",
      },
    ],
    permissions: { view: true, add: true, change: true, delete: true },
    actions: [
      { name: "publish", label: "Publish" },
      { name: "purge", label: "Purge selected", dangerous: true },
    ],
    filters: [{ name: "status", type: "choice", label: "Status" }],
    list_display: ["id", "sku"],
    search_fields: ["sku"],
    pagination: { page_size: 20, max_page_size: 100 },
  };

  const mockOrderDetail = {
    contract_version: 1,
    name: "orders",
    verbose_name: "Order",
    verbose_name_plural: "Orders",
    fields: [
      {
        name: "id",
        type: "integer",
        label: "ID",
        required: false,
        read_only: true,
        widget: "number",
      },
    ],
    permissions: { view: true, add: false, change: true, delete: false },
    actions: [],
    filters: [],
    list_display: ["id"],
    pagination: { page_size: 20, max_page_size: 100 },
  };

  beforeEach(() => {
    vi.clearAllMocks();
    useSearchMock.mockReturnValue({});
    useMetadataMock.mockReturnValue({
      data: { models: mockModels, plugins: [] },
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    });
    useModelMetadataMock.mockImplementation((modelName: string) => ({
      data: modelName === "orders" ? mockOrderDetail : mockProductDetail,
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    }));
  });

  it("renders two-pane schema explorer with model nav, fields, relations, fieldsets, permissions, actions, and endpoints", () => {
    render(<ModelRegistryPage />);

    const modelsNav = screen.getByRole("navigation", { name: "Models" });
    expect(within(modelsNav).getByText("Products")).toBeInTheDocument();
    expect(within(modelsNav).getByText("Orders")).toBeInTheDocument();
    expect(within(modelsNav).getByText("42")).toBeInTheDocument();

    const main = within(screen.getByRole("main"));
    expect(
      main.getByRole("heading", { level: 1, name: "Product" })
    ).toBeInTheDocument();
    expect(main.getByText("42 records")).toBeInTheDocument();
    expect(main.getByRole("link", { name: /New Product/i })).toHaveAttribute(
      "href",
      "/products/create"
    );
    expect(main.getByRole("link", { name: /Open list/i })).toHaveAttribute(
      "href",
      "/products"
    );

    // Flags strictly derived from metadata
    expect(main.getByText("primary")).toBeInTheDocument();
    expect(main.getByText("readonly")).toBeInTheDocument();
    expect(main.getByText("unique")).toBeInTheDocument();
    expect(main.getByText("searchable")).toBeInTheDocument();
    expect(main.getByText("hidden-in-list")).toBeInTheDocument();
    expect(main.getByText("filterable")).toBeInTheDocument();

    // Relations, fieldsets, actions, endpoints
    expect(main.getByText("brands")).toBeInTheDocument();
    expect(main.getByText("Basics")).toBeInTheDocument();
    expect(main.getByText("Purge selected · dangerous")).toBeInTheDocument();
    expect(main.getAllByText("/admin/api/products/{id}")).toHaveLength(3);
    expect(main.getAllByText("/admin/api/products")).toHaveLength(2);
  });

  it("filters models in the Models navigation", () => {
    render(<ModelRegistryPage />);

    const modelsNav = screen.getByRole("navigation", { name: "Models" });
    const searchInput = within(modelsNav).getByLabelText("Filter models");
    fireEvent.change(searchInput, { target: { value: "prod" } });

    expect(within(modelsNav).getByText("Products")).toBeInTheDocument();
    expect(within(modelsNav).queryByText("Orders")).not.toBeInTheDocument();
  });

  it("selecting a model updates ?model and respects add permission on selected model", () => {
    const { rerender } = render(<ModelRegistryPage />);

    const modelsNav = screen.getByRole("navigation", { name: "Models" });
    fireEvent.click(within(modelsNav).getByRole("button", { name: /Orders/i }));

    expect(useNavigateMock).toHaveBeenCalledWith({
      to: "/registry",
      search: { model: "orders" },
    });

    useSearchMock.mockReturnValue({ model: "orders" });
    rerender(<ModelRegistryPage />);

    const main = within(screen.getByRole("main"));
    expect(
      main.getByRole("heading", { level: 1, name: "Order" })
    ).toBeInTheDocument();
    expect(
      main.queryByRole("link", { name: /New Order/i })
    ).not.toBeInTheDocument();
  });

  it("D-09: displays parsed server error messages via ErrorState instead of raw Axios strings", () => {
    useMetadataMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: {
        message: "Request failed with status code 403",
        response: {
          status: 403,
          data: { error: { message: "Schema explorer access denied" } },
        },
      },
      refetch: vi.fn(),
    });

    const { rerender } = render(<ModelRegistryPage />);
    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(screen.getByText("Schema explorer access denied")).toBeInTheDocument();
    expect(
      screen.queryByText(/Request failed with status code/i)
    ).not.toBeInTheDocument();

    // Detail error also uses ErrorState with server message
    useMetadataMock.mockReturnValue({
      data: { models: mockModels, plugins: [] },
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    });
    useModelMetadataMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: {
        message: "Request failed with status code 403",
        response: {
          status: 403,
          data: {
            error: { message: "You don't have permission to access this model" },
          },
        },
      },
      refetch: vi.fn(),
    });

    rerender(<ModelRegistryPage />);
    expect(
      screen.getByText("You don't have permission to access this model")
    ).toBeInTheDocument();
  });

  it("D-10, D-17, D-21, D-23, D-24: tolerates null metadata pieces, uses overflow-clip + type=text + th scopes, hides Open list without view permission, and handles unknown ?model=", () => {
    useSearchMock.mockReturnValue({ model: "nonexistent_model" });
    useMetadataMock.mockReturnValue({
      data: {
        models: [
          {
            name: "hidden_records",
            verbose_name: undefined as any,
            verbose_name_plural: undefined as any,
            count: undefined as any,
            permissions: { view: false, add: false, change: false, delete: false },
          },
        ],
        plugins: [],
      },
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    });
    useModelMetadataMock.mockReturnValue({
      data: {
        contract_version: 1,
        name: "hidden_records",
        verbose_name: undefined as any,
        verbose_name_plural: undefined as any,
        fields: null as any,
        relations: [
          {
            name: "owner",
            type: null as any,
            related_model: "users",
            label: "Owner",
          },
        ],
        fieldsets: [{ name: "General", fields: null as any }],
        permissions: null as any,
        actions: null as any,
        ordering: null as any,
      },
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    });

    const { container } = render(<ModelRegistryPage />);

    // D-24: unknown ?model= shows "Model not found" notice and clears the param
    expect(screen.getByText(/Model not found/i)).toBeInTheDocument();
    expect(screen.getByText(/nonexistent_model/)).toBeInTheDocument();
    expect(useNavigateMock).toHaveBeenCalledWith({
      to: "/registry",
      search: {},
      replace: true,
    });

    // D-24: "Open list" hidden when permissions.view is false
    expect(
      screen.queryByRole("link", { name: /Open list/i })
    ).not.toBeInTheDocument();

    // D-17: outer layout uses overflow-clip (not overflow-hidden) and sticky nav offsets below topbar
    const layoutGrid = container.querySelector(".overflow-clip");
    expect(layoutGrid).toBeInTheDocument();
    const nav = screen.getByRole("navigation", { name: "Models" });
    expect(nav.className).toContain("md:top-[var(--topbar-height)]");

    // D-23: model filter input uses type="text" (single clear button)
    const filterInput = within(nav).getByLabelText("Filter models");
    expect(filterInput).toHaveAttribute("type", "text");

    // D-21: Relations table has proper <th scope="col"> headers and Permissions uses sr-only text
    const tables = screen.getAllByRole("table");
    expect(tables.length).toBeGreaterThanOrEqual(2);
    const relationHeaders = within(tables[1]).getAllByRole("columnheader");
    expect(relationHeaders.map((h) => h.textContent)).toEqual([
      "Relation",
      "Type",
      "Target",
    ]);
    relationHeaders.forEach((h) => expect(h).toHaveAttribute("scope", "col"));

    const deniedLabels = screen.getAllByText("denied");
    expect(deniedLabels.length).toBeGreaterThanOrEqual(4);
    deniedLabels.forEach((el) => expect(el).toHaveClass("sr-only"));
  });
});
