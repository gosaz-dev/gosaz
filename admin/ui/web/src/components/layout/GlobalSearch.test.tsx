import { describe, expect, it, vi, beforeEach, afterEach } from "vitest";
import { render, screen, fireEvent, act } from "@testing-library/react";
import * as React from "react";
import { GlobalSearch } from "./GlobalSearch";
import { useListKeyboard } from "../../features/list/useListKeyboard";
import { useRecentsStore } from "../../store/recents";
import { useThemeStore } from "../../store/themeStore";
import { DENSITY_STORAGE_KEY } from "./DensityToggle";
import {
  ShortcutHelpDialog,
  useShortcutHelp,
} from "../../hooks/useKeyboardShortcuts";

const navigateMock = vi.hoisted(() => vi.fn());
const globalSearchMock = vi.hoisted(() => vi.fn());

vi.mock("@tanstack/react-router", () => ({
  useNavigate: () => navigateMock,
}));

vi.mock("../../api/client", () => ({
  adminAPI: {
    globalSearch: (...args: any[]) => globalSearchMock(...args),
  },
}));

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
    permissions: { view: true, add: false, change: true, delete: true },
  },
];

describe("GlobalSearch", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.useFakeTimers();
    localStorage.clear();
    document.documentElement.removeAttribute("data-density");
    useRecentsStore.setState({ recents: [] });
    useThemeStore.setState({ theme: "light", resolvedTheme: "light" });
    globalSearchMock.mockResolvedValue({ results: [] });
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("opens the palette and lists models, pages, and permission-aware actions", () => {
    render(<GlobalSearch models={models as any} />);
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    fireEvent.click(screen.getByTestId("global-search-trigger"));
    expect(
      screen.getByRole("dialog", { name: "Global search" })
    ).toBeInTheDocument();
    expect(screen.getByTestId("global-search-input")).toBeInTheDocument();
    expect(screen.getByText("Products")).toBeInTheDocument();
    expect(screen.getByText("Orders")).toBeInTheDocument();
    expect(screen.getByText("Dashboard")).toBeInTheDocument();
    expect(screen.getByText("Activity")).toBeInTheDocument();
    expect(screen.getByText("Schema")).toBeInTheDocument();
    // Only Product has add permission
    expect(screen.getByText("New Product")).toBeInTheDocument();
    expect(screen.queryByText("New Order")).not.toBeInTheDocument();
  });

  it("opens the command palette with Ctrl+K and closes it with Escape", () => {
    render(<GlobalSearch models={models as any} />);

    fireEvent.keyDown(document, { key: "k", ctrlKey: true });
    expect(screen.getByRole("dialog", { name: "Global search" })).toBeInTheDocument();
    expect(screen.getByTestId("global-search-input")).toBeInTheDocument();

    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.queryByRole("dialog", { name: "Global search" })).not.toBeInTheDocument();
  });

  it("opens with '/' when focus is not in an input", () => {
    render(
      <div>
        <input data-testid="other-input" />
        <GlobalSearch models={models as any} />
      </div>
    );

    const otherInput = screen.getByTestId("other-input");
    fireEvent.keyDown(otherInput, { key: "/" });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    fireEvent.keyDown(document.body, { key: "/" });
    expect(screen.getByRole("dialog", { name: "Global search" })).toBeInTheDocument();
  });

  it("yields '/' to #list-search on list pages while keeping Ctrl+K working", () => {
    function ListHarness() {
      const searchRef = React.useRef<HTMLInputElement>(null);
      useListKeyboard({
        rows: [],
        openId: null,
        selectedIds: [],
        focusedIndex: -1,
        setFocusedIndex: vi.fn(),
        onOpen: vi.fn(),
        onCloseInspector: vi.fn(),
        onToggleSelect: vi.fn(),
        onClearSelection: vi.fn(),
        onFocusSearch: () => searchRef.current?.focus(),
      });
      return (
        <div>
          <GlobalSearch models={models as any} />
          <input ref={searchRef} id="list-search" data-testid="list-search" />
        </div>
      );
    }

    render(<ListHarness />);

    const listSearch = screen.getByTestId("list-search");
    expect(document.activeElement).not.toBe(listSearch);

    fireEvent.keyDown(document.body, { key: "/" });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(document.activeElement).toBe(listSearch);

    fireEvent.keyDown(document, { key: "k", ctrlKey: true });
    expect(
      screen.getByRole("dialog", { name: "Global search" })
    ).toBeInTheDocument();
  });

  it("filters the model list as the user types and navigates on Enter", () => {
    render(<GlobalSearch models={models as any} />);
    fireEvent.keyDown(document, { key: "k", ctrlKey: true });

    fireEvent.change(screen.getByTestId("global-search-input"), {
      target: { value: "ord" },
    });
    expect(screen.queryByText("Products")).not.toBeInTheDocument();
    expect(screen.getByText("Orders")).toBeInTheDocument();

    fireEvent.keyDown(screen.getByTestId("global-search-input"), {
      key: "Enter",
    });
    expect(navigateMock).toHaveBeenCalledWith({
      to: "/$model",
      params: { model: "orders" },
    });
    expect(useRecentsStore.getState().recents[0]?.path).toBe("/orders");
  });

  it("shows recent items when query is empty and hides them while filtering", () => {
    useRecentsStore.getState().addRecent({
      path: "/products/42/view",
      label: "Field jacket",
      subtitle: "Products",
    });

    render(<GlobalSearch models={models as any} />);
    fireEvent.click(screen.getByTestId("global-search-trigger"));
    expect(screen.getByText("Recent")).toBeInTheDocument();
    expect(screen.getByText("Field jacket")).toBeInTheDocument();

    fireEvent.change(screen.getByTestId("global-search-input"), {
      target: { value: "ord" },
    });
    expect(screen.queryByText("Field jacket")).not.toBeInTheDocument();
  });

  it("shows record results from the API and navigates with Enter", async () => {
    globalSearchMock.mockResolvedValue({
      results: [
        {
          model: "products",
          count: 1,
          items: [{ id: 7, title: "Laptop Pro", url: "/admin/products/7/view" }],
        },
      ],
    });

    render(<GlobalSearch models={models as any} />);
    fireEvent.click(screen.getByTestId("global-search-trigger"));
    fireEvent.change(screen.getByTestId("global-search-input"), {
      target: { value: "laptop" },
    });

    await act(async () => {
      vi.advanceTimersByTime(300);
    });

    expect(globalSearchMock).toHaveBeenCalledWith({ query: "laptop" });
    expect(screen.getByText("Laptop Pro")).toBeInTheDocument();

    fireEvent.keyDown(screen.getByTestId("global-search-input"), {
      key: "Enter",
    });
    expect(navigateMock).toHaveBeenCalledWith({ to: "/products/7/view" });
  });

  it("executes density, theme, and logout actions from the palette", () => {
    const onLogout = vi.fn();
    render(<GlobalSearch models={models as any} onLogout={onLogout} />);

    fireEvent.click(screen.getByTestId("global-search-trigger"));
    fireEvent.click(screen.getByText("Switch to compact density"));
    expect(document.documentElement.getAttribute("data-density")).toBe("compact");
    expect(localStorage.getItem(DENSITY_STORAGE_KEY)).toBe("compact");

    fireEvent.click(screen.getByTestId("global-search-trigger"));
    fireEvent.click(screen.getByText("Switch to dark theme"));
    expect(useThemeStore.getState().theme).toBe("dark");

    fireEvent.click(screen.getByTestId("global-search-trigger"));
    fireEvent.click(screen.getByText("Log out"));
    expect(onLogout).toHaveBeenCalledTimes(1);
  });

  it("closes on Escape", () => {
    render(<GlobalSearch models={models as any} />);
    fireEvent.click(screen.getByTestId("global-search-trigger"));
    expect(screen.getByRole("dialog")).toBeInTheDocument();

    fireEvent.keyDown(screen.getByTestId("global-search-input"), {
      key: "Escape",
    });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("reopens with Ctrl+K after selecting a model with Enter", () => {
    render(<GlobalSearch models={models as any} />);

    fireEvent.keyDown(document, { key: "k", ctrlKey: true });
    expect(screen.getByRole("dialog", { name: "Global search" })).toBeInTheDocument();

    fireEvent.change(screen.getByTestId("global-search-input"), {
      target: { value: "ord" },
    });
    fireEvent.keyDown(screen.getByTestId("global-search-input"), {
      key: "Enter",
    });
    expect(navigateMock).toHaveBeenCalledWith({
      to: "/$model",
      params: { model: "orders" },
    });
    expect(screen.queryByRole("dialog", { name: "Global search" })).not.toBeInTheDocument();

    fireEvent.keyDown(document, { key: "k", ctrlKey: true });
    expect(screen.getByRole("dialog", { name: "Global search" })).toBeInTheDocument();
  });

  it("queues Ctrl+K during layout unmount/remount navigation and opens when remounted", () => {
    const { unmount } = render(<GlobalSearch models={models as any} />);

    fireEvent.keyDown(document, { key: "k", ctrlKey: true });
    fireEvent.change(screen.getByTestId("global-search-input"), {
      target: { value: "ord" },
    });
    fireEvent.keyDown(screen.getByTestId("global-search-input"), {
      key: "Enter",
    });
    unmount();

    fireEvent.keyDown(document, { key: "k", ctrlKey: true });

    render(<GlobalSearch models={models as any} />);
    expect(screen.getByRole("dialog", { name: "Global search" })).toBeInTheDocument();
  });

  it("shows Ctrl K on non-Mac platforms and ⌘K on Mac", () => {
    const platformSpy = vi.spyOn(navigator, "platform", "get");
    const uaSpy = vi.spyOn(navigator, "userAgent", "get");

    platformSpy.mockReturnValue("Linux x86_64");
    uaSpy.mockReturnValue("Mozilla/5.0 (X11; Linux x86_64)");
    const { unmount } = render(<GlobalSearch models={models as any} />);
    expect(screen.getByTestId("global-search-trigger")).toHaveTextContent("Ctrl K");
    unmount();

    platformSpy.mockReturnValue("MacIntel");
    uaSpy.mockReturnValue("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)");
    render(<GlobalSearch models={models as any} />);
    expect(screen.getByTestId("global-search-trigger")).toHaveTextContent("⌘K");

    platformSpy.mockRestore();
    uaSpy.mockRestore();
  });

  it("portals the command palette dialog outside a sticky header container", () => {
    render(
      <header data-testid="sticky-header" className="sticky z-20">
        <GlobalSearch models={models as any} />
      </header>
    );

    const header = screen.getByTestId("sticky-header");
    fireEvent.click(screen.getByTestId("global-search-trigger"));

    const dialog = screen.getByRole("dialog", { name: "Global search" });
    expect(dialog).toBeInTheDocument();
    expect(header.contains(dialog)).toBe(false);
    expect(document.body.contains(dialog)).toBe(true);
  });

  it("shows an inline error row instead of stale results or false 'Nothing matches' when search fails", async () => {
    globalSearchMock.mockResolvedValueOnce({
      results: [
        {
          model: "products",
          count: 1,
          items: [{ id: 7, title: "Laptop Pro", url: "/admin/products/7/view" }],
        },
      ],
    });

    render(<GlobalSearch models={models as any} />);
    fireEvent.click(screen.getByTestId("global-search-trigger"));

    const input = screen.getByTestId("global-search-input");
    fireEvent.change(input, { target: { value: "laptop" } });
    await act(async () => {
      vi.advanceTimersByTime(300);
    });
    expect(screen.getByText("Laptop Pro")).toBeInTheDocument();

    // Next search rejects — must not keep stale "Laptop Pro" or show "Nothing matches"
    globalSearchMock.mockRejectedValueOnce(new Error("500 Internal Server Error"));
    fireEvent.change(input, { target: { value: "zzzz-missing" } });
    await act(async () => {
      vi.advanceTimersByTime(300);
    });

    expect(screen.queryByText("Laptop Pro")).not.toBeInTheDocument();
    expect(screen.queryByText(/Nothing matches/i)).not.toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent(/could not search/i);
  });

  it("closes when clicking the backdrop anywhere outside the dialog", () => {
    render(<GlobalSearch models={models as any} />);
    fireEvent.click(screen.getByTestId("global-search-trigger"));
    expect(screen.getByRole("dialog", { name: "Global search" })).toBeInTheDocument();

    const backdrop = screen.getByTestId("global-search-backdrop");
    fireEvent.click(backdrop);
    expect(
      screen.queryByRole("dialog", { name: "Global search" })
    ).not.toBeInTheDocument();
  });

  it("cancels pending debounced search on close and does not refire stale query on immediate reopen", async () => {
    render(<GlobalSearch models={models as any} />);

    // Case 1: type, close BEFORE debounce fires, reopen immediately
    fireEvent.click(screen.getByTestId("global-search-trigger"));
    fireEvent.change(screen.getByTestId("global-search-input"), {
      target: { value: "laptop" },
    });
    fireEvent.keyDown(screen.getByTestId("global-search-input"), { key: "Escape" });

    fireEvent.click(screen.getByTestId("global-search-trigger"));
    await act(async () => {
      vi.advanceTimersByTime(400);
    });
    expect(globalSearchMock).not.toHaveBeenCalled();

    // Case 2: type, let debounce fire, close, reopen immediately before 250ms
    fireEvent.change(screen.getByTestId("global-search-input"), {
      target: { value: "laptop" },
    });
    await act(async () => {
      vi.advanceTimersByTime(300);
    });
    expect(globalSearchMock).toHaveBeenCalledTimes(1);

    fireEvent.keyDown(screen.getByTestId("global-search-input"), { key: "Escape" });
    fireEvent.click(screen.getByTestId("global-search-trigger"));
    await act(async () => {
      vi.advanceTimersByTime(300);
    });
    // Must not re-issue the previous "laptop" search on reopen
    expect(globalSearchMock).toHaveBeenCalledTimes(1);
  });

  it("does not open on Ctrl+/ or Cmd+/ and does not stack over an alertdialog", () => {
    render(<GlobalSearch models={models as any} />);

    fireEvent.keyDown(document.body, { key: "/", ctrlKey: true });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    fireEvent.keyDown(document.body, { key: "/", metaKey: true });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    const alertDialog = document.createElement("div");
    alertDialog.setAttribute("role", "alertdialog");
    document.body.appendChild(alertDialog);
    try {
      fireEvent.keyDown(document.body, { key: "k", ctrlKey: true });
      fireEvent.keyDown(document.body, { key: "/" });
      expect(
        screen.queryByRole("dialog", { name: "Global search" })
      ).not.toBeInTheDocument();
    } finally {
      alertDialog.remove();
    }
  });

  it("opens only ShortcutHelpDialog (not GlobalSearch) on Ctrl+/ when both are mounted", () => {
    function ShellHarness() {
      const { showHelp, setShowHelp } = useShortcutHelp();
      return (
        <>
          <GlobalSearch models={models as any} />
          <ShortcutHelpDialog open={showHelp} onOpenChange={setShowHelp} />
        </>
      );
    }

    render(<ShellHarness />);

    fireEvent.keyDown(document.body, { key: "/", ctrlKey: true });
    expect(screen.getAllByRole("dialog")).toHaveLength(1);
    expect(
      screen.getByRole("dialog", { name: /Keyboard Shortcuts/i })
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("dialog", { name: "Global search" })
    ).not.toBeInTheDocument();
  });
});
