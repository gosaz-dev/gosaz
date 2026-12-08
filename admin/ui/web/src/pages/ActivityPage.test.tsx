import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, within } from "@testing-library/react";
import ActivityPage from "./ActivityPage";

const useActivityMock = vi.hoisted(() => vi.fn());
const useMetadataMock = vi.hoisted(() => vi.fn());
const useNavigateMock = vi.hoisted(() => vi.fn());
const useSearchMock = vi.hoisted(() => vi.fn());

vi.mock("@tanstack/react-router", () => ({
  Link: ({ children, to, params }: any) => {
    let href = to;
    if (params?.model) href = href.replace("$model", params.model);
    if (params?.id) href = href.replace("$id", params.id);
    return <a href={href}>{children}</a>;
  },
  useNavigate: () => useNavigateMock,
  useSearch: () => useSearchMock(),
  useLocation: () => ({ pathname: "/activity" }),
  useParams: () => ({}),
}));

vi.mock("../api/hooks/adminHooks", () => ({
  useActivity: (...args: any[]) => useActivityMock(...args),
  useMetadata: () => useMetadataMock(),
  useModels: () => useMetadataMock(),
  useConfig: () => ({ data: {} }),
  useLogout: () => ({ mutate: vi.fn(), isPending: false }),
}));

describe("ActivityPage", () => {
  const models = [
    {
      name: "products",
      verbose_name: "Product",
      verbose_name_plural: "Products",
      count: 10,
      permissions: { view: true, add: true, change: true, delete: true },
    },
    {
      name: "orders",
      verbose_name: "Order",
      verbose_name_plural: "Orders",
      count: 5,
      permissions: { view: true, add: true, change: true, delete: true },
    },
  ];

  beforeEach(() => {
    vi.clearAllMocks();
    useSearchMock.mockReturnValue({});
    useMetadataMock.mockReturnValue({
      data: { models, plugins: [] },
      isLoading: false,
      error: null,
    });
  });

  it("groups entries by day (Today, Yesterday, older locale date) and renders diffs with <s> and <ins>", () => {
    const now = new Date();
    const todayIso = new Date(
      now.getFullYear(),
      now.getMonth(),
      now.getDate(),
      14,
      15,
      0
    ).toISOString();
    const yesterday = new Date(
      now.getFullYear(),
      now.getMonth(),
      now.getDate() - 1,
      9,
      30,
      0
    );
    const older = new Date(
      now.getFullYear(),
      now.getMonth(),
      now.getDate() - 5,
      11,
      0,
      0
    );
    const expectedOlderLabel = older.toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: older.getFullYear() !== now.getFullYear() ? "numeric" : undefined,
    });

    useActivityMock.mockReturnValue({
      data: {
        results: [
          {
            id: 1,
            timestamp: todayIso,
            user_name: "Mira Roth",
            model_name: "products",
            object_id: "7",
            object_repr: "Linen overshirt",
            action: "change",
            change_stats: JSON.stringify({
              price: { old: "72.00", new: "68.00" },
              stock: { old: 12, new: 40 },
            }),
          },
          {
            id: 2,
            timestamp: yesterday.toISOString(),
            user_name: "Jonas Berg",
            model_name: "orders",
            object_id: "99",
            object_repr: "ORD-99",
            action: "add",
          },
          {
            id: 3,
            timestamp: older.toISOString(),
            model_name: "products",
            object_id: "4",
            object_repr: "Old SKU",
            action: "delete",
          },
        ],
        count: 3,
        limit: 50,
        offset: 0,
      },
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    });

    render(<ActivityPage />);

    const main = within(screen.getByRole("main"));
    expect(
      main.getByRole("heading", { level: 1, name: "Activity" })
    ).toBeInTheDocument();

    // Day groups
    const todaySection = main.getByRole("region", { name: "Today" });
    expect(within(todaySection).getByText("1 change")).toBeInTheDocument();
    expect(within(todaySection).getByText("MR")).toBeInTheDocument();

    const yesterdaySection = main.getByRole("region", { name: "Yesterday" });
    expect(within(yesterdaySection).getByText("1 change")).toBeInTheDocument();

    const olderSection = main.getByRole("region", { name: expectedOlderLabel });
    expect(within(olderSection).getByText("1 change")).toBeInTheDocument();

    // Links to /$model/$id/view when object still exists, plain text when deleted
    expect(
      within(todaySection).getByRole("link", { name: "Linen overshirt" })
    ).toHaveAttribute("href", "/products/7/view");
    expect(
      within(olderSection).queryByRole("link", { name: "Old SKU" })
    ).not.toBeInTheDocument();
    expect(within(olderSection).getByText("Old SKU")).toBeInTheDocument();

    // Diff rendering: old in <s>, new in <ins>
    const priceOld = todaySection.querySelector("s");
    const priceNew = todaySection.querySelector("ins");
    expect(priceOld).toHaveTextContent("72.00");
    expect(priceNew).toHaveTextContent("68.00");
    expect(within(todaySection).getByText("stock")).toBeInTheDocument();
  });

  it("model filter uses Radix Select, updates query args, and displays unknown URL model", () => {
    useActivityMock.mockReturnValue({
      data: { results: [], count: 0, limit: 50, offset: 0 },
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    });

    const { rerender } = render(<ActivityPage />);
    expect(useActivityMock).toHaveBeenCalledWith({
      limit: 50,
      offset: 0,
      model: undefined,
    });

    const trigger = screen.getByRole("combobox", { name: "Model" });
    fireEvent.click(trigger);
    fireEvent.click(screen.getByRole("option", { name: "Products" }));

    expect(useNavigateMock).toHaveBeenCalledWith({
      to: "/activity",
      search: { model: "products", page: undefined },
    });

    useSearchMock.mockReturnValue({ model: "products" });
    rerender(<ActivityPage />);

    expect(useActivityMock).toHaveBeenLastCalledWith({
      limit: 50,
      offset: 0,
      model: "products",
    });

    // D-18: unknown URL model stays visible instead of displaying "Any model"
    useSearchMock.mockReturnValue({ model: "legacy_model" });
    rerender(<ActivityPage />);
    expect(screen.getByRole("combobox", { name: "Model" })).toHaveTextContent(
      "legacy_model"
    );
  });

  it("D-08, D-09, D-17, D-19: redirects out-of-range page, renders ErrorState with server message, offsets sticky day header, and does not link deletion/remove entries", () => {
    // D-09: server error message via ErrorState (no raw Axios message)
    useActivityMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: {
        message: "Request failed with status code 403",
        response: {
          status: 403,
          data: { error: { message: "You lack audit log permissions" } },
        },
      },
      refetch: vi.fn(),
    });

    const { rerender } = render(<ActivityPage />);
    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(screen.getByText("You lack audit log permissions")).toBeInTheDocument();
    expect(
      screen.queryByText(/Request failed with status code/i)
    ).not.toBeInTheDocument();

    // D-08: out-of-range ?page=5 when count=60 (2 pages) redirects to last valid page
    useSearchMock.mockReturnValue({ page: 5 });
    useActivityMock.mockReturnValue({
      data: { results: [], count: 60, limit: 50, offset: 200 },
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    });

    rerender(<ActivityPage />);
    expect(useNavigateMock).toHaveBeenCalledWith({
      to: "/activity",
      search: { model: undefined, page: 2 },
      replace: true,
    });
    expect(screen.queryByText("No activity recorded yet")).not.toBeInTheDocument();

    // D-17 & D-19: deletion/remove entries are not links, sticky header uses topbar height var
    useSearchMock.mockReturnValue({});
    useActivityMock.mockReturnValue({
      data: {
        results: [
          {
            id: 21,
            timestamp: new Date().toISOString(),
            user_name: "Admin",
            model_name: "products",
            object_id: "8",
            object_repr: "Removed SKU",
            action: "deletion",
          },
          {
            id: 22,
            timestamp: new Date().toISOString(),
            user_name: "Admin",
            model_name: "products",
            object_id: "9",
            object_repr: "Purged SKU",
            action: "remove",
          },
        ],
        count: 2,
        limit: 50,
        offset: 0,
      },
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    });

    rerender(<ActivityPage />);
    expect(
      screen.queryByRole("link", { name: "Removed SKU" })
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole("link", { name: "Purged SKU" })
    ).not.toBeInTheDocument();
    expect(screen.getByText("Removed SKU")).toBeInTheDocument();
    expect(screen.getByText("Purged SKU")).toBeInTheDocument();

    const todayHeader = screen
      .getByRole("heading", { level: 2, name: "Today" })
      .closest("header");
    expect(todayHeader?.className).toContain("top-[var(--topbar-height)]");
  });

  it("renders pagination controls and handles error state", () => {
    useActivityMock.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: new Error("Audit backend unavailable"),
      refetch: vi.fn(),
    });

    const { rerender } = render(<ActivityPage />);
    expect(screen.getByText("Could not load activity")).toBeInTheDocument();
    expect(screen.getByText("Audit backend unavailable")).toBeInTheDocument();

    useActivityMock.mockReturnValue({
      data: {
        results: [
          {
            id: 10,
            timestamp: new Date().toISOString(),
            user_name: "Admin",
            model_name: "products",
            object_id: "1",
            object_repr: "Item 1",
            action: "add",
          },
        ],
        count: 75,
        limit: 50,
        offset: 0,
      },
      isLoading: false,
      error: null,
      refetch: vi.fn(),
    });

    rerender(<ActivityPage />);
    expect(screen.getByText("Page 1 of 2")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: /Next/i }));
    expect(useNavigateMock).toHaveBeenCalledWith({
      to: "/activity",
      search: { model: undefined, page: 2 },
    });
  });
});
