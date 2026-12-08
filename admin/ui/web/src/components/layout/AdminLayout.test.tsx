import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, cleanup, render, screen, waitFor } from "@testing-library/react";
import AdminLayout, { deriveUserRole, groupAdminModels } from "./AdminLayout";
import { clearRegisteredPages, registerPage } from "../../lib/extensions/api";

const navigateMock = vi.hoisted(() => vi.fn());
const locationMock = vi.hoisted(() =>
  vi.fn(() => ({ pathname: "/", searchStr: "" }))
);
const useConfigMock = vi.hoisted(() => vi.fn(() => ({ data: undefined })));
const useModelsMock = vi.hoisted(() => vi.fn(() => ({ data: { models: [] } })));

vi.mock("@tanstack/react-router", () => ({
  useNavigate: () => navigateMock,
  useLocation: () => locationMock(),
  useParams: () => ({}),
  Link: ({ to, children, ...props }: any) => (
    <a href={typeof to === "string" ? to : "#"} {...props}>
      {children}
    </a>
  ),
}));

vi.mock("../../api/hooks/adminHooks", () => ({
  useModels: () => useModelsMock(),
  useConfig: () => useConfigMock(),
  useLogout: () => ({ mutate: vi.fn(), isPending: false }),
}));

describe("groupAdminModels", () => {
  it("places a model with group 'catalog' under 'Catalog'", () => {
    const result = groupAdminModels([
      {
        name: "categories",
        verbose_name: "Category",
        verbose_name_plural: "Categories",
        group: "catalog",
      },
      {
        name: "products",
        verbose_name: "Product",
        verbose_name_plural: "Products",
        group: "catalog",
      },
    ]);

    expect(result).toHaveLength(1);
    expect(result[0].label).toBe("Catalog");
    expect(result[0].models.map((m) => m.name)).toEqual([
      "categories",
      "products",
    ]);
  });

  it("prioritizes config model_groups over model.group and derived name", () => {
    const result = groupAdminModels(
      [
        {
          name: "catalog.categories",
          verbose_name: "Category",
          verbose_name_plural: "Categories",
          group: "catalog",
        },
        {
          name: "orders.orders",
          verbose_name: "Order",
          verbose_name_plural: "Orders",
        },
      ],
      {
        model_groups: [{ label: "Merchandising", models: ["catalog.categories"] }],
      }
    );

    expect(result.map((g) => g.label)).toEqual(["Merchandising", "Orders"]);
    expect(result[0].models.map((m) => m.name)).toEqual(["catalog.categories"]);
    expect(result[1].models.map((m) => m.name)).toEqual(["orders.orders"]);
  });

  it("puts ungrouped models in 'Other' sorted last when other groups exist", () => {
    const result = groupAdminModels([
      {
        name: "settings",
        verbose_name: "Setting",
        verbose_name_plural: "Settings",
      },
      {
        name: "orders",
        verbose_name: "Order",
        verbose_name_plural: "Orders",
        group: "sales",
      },
      {
        name: "categories",
        verbose_name: "Category",
        verbose_name_plural: "Categories",
        group: "catalog",
      },
    ]);

    expect(result.map((g) => g.label)).toEqual(["Catalog", "Sales", "Other"]);
    expect(result[2].models.map((m) => m.name)).toEqual(["settings"]);
  });

  it("keeps empty label when ungrouped models are the only group", () => {
    const result = groupAdminModels([
      {
        name: "products",
        verbose_name: "Product",
        verbose_name_plural: "Products",
      },
      {
        name: "categories",
        verbose_name: "Category",
        verbose_name_plural: "Categories",
      },
    ]);

    expect(result).toHaveLength(1);
    expect(result[0].label).toBe("");
    expect(result[0].models.map((m) => m.name)).toEqual([
      "categories",
      "products",
    ]);
  });
});

describe("AdminLayout auth guard", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    useConfigMock.mockReturnValue({ data: undefined });
    useModelsMock.mockReturnValue({ data: { models: [] } });
  });

  it("redirects signed-out users to /login with the current admin-relative path and search", async () => {
    locationMock.mockReturnValue({
      pathname: "/currencies",
      searchStr: "?page=1",
    });

    render(
      <AdminLayout>
        <div>Body</div>
      </AdminLayout>
    );

    await waitFor(() => {
      expect(navigateMock).toHaveBeenCalledWith({
        to: "/login",
        search: { redirect: "/currencies?page=1" },
        replace: true,
      });
    });
  });
});

describe("deriveUserRole and AdminLayout role label", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.setItem("admin_token", "tok");
    locationMock.mockReturnValue({ pathname: "/", searchStr: "" });
    useModelsMock.mockReturnValue({ data: { models: [] } });
  });

  it("derives Superuser, Staff, or undefined from user booleans", () => {
    expect(deriveUserRole({ is_superuser: true, is_staff: true })).toBe(
      "Superuser"
    );
    expect(deriveUserRole({ is_superuser: true, is_staff: false })).toBe(
      "Superuser"
    );
    expect(deriveUserRole({ is_superuser: false, is_staff: true })).toBe(
      "Staff"
    );
    expect(deriveUserRole({ is_superuser: false, is_staff: false })).toBeUndefined();
    expect(deriveUserRole(undefined)).toBeUndefined();
  });

  it("renders Superuser when config user has is_superuser", () => {
    useConfigMock.mockReturnValue({
      data: { user: { username: "alice", is_superuser: true, is_staff: true } },
    } as any);

    render(
      <AdminLayout>
        <div>Body</div>
      </AdminLayout>
    );

    expect(screen.getByText("Superuser")).toBeInTheDocument();
    expect(screen.queryByText("Super Admin")).not.toBeInTheDocument();
  });

  it("renders Staff when config user has only is_staff", () => {
    useConfigMock.mockReturnValue({
      data: { user: { username: "bob", is_superuser: false, is_staff: true } },
    } as any);

    render(
      <AdminLayout>
        <div>Body</div>
      </AdminLayout>
    );

    expect(screen.getByText("Staff")).toBeInTheDocument();
    expect(screen.queryByText("Super Admin")).not.toBeInTheDocument();
    expect(screen.queryByText("Superuser")).not.toBeInTheDocument();
  });

  it("hides the role line when neither is_superuser nor is_staff is true", () => {
    useConfigMock.mockReturnValue({
      data: { user: { username: "carol", is_superuser: false, is_staff: false } },
    } as any);

    render(
      <AdminLayout>
        <div>Body</div>
      </AdminLayout>
    );

    expect(screen.queryByText("Super Admin")).not.toBeInTheDocument();
    expect(screen.queryByText("Superuser")).not.toBeInTheDocument();
    expect(screen.queryByText("Staff")).not.toBeInTheDocument();
    expect(screen.queryByTestId("sidebar-user-role")).not.toBeInTheDocument();
  });

  it("opens mobile drawer from Open navigation button and returns focus to it on Escape", async () => {
    const { fireEvent } = await import("@testing-library/react");
    useConfigMock.mockReturnValue({
      data: { user: { username: "alice", is_superuser: true } },
    } as any);

    render(
      <AdminLayout>
        <div>Body</div>
      </AdminLayout>
    );

    const menuButton = screen.getByRole("button", { name: "Open navigation" });
    menuButton.focus();
    fireEvent.click(menuButton);

    const dialog = screen.getByRole("dialog", { name: "Admin navigation" });
    expect(dialog).toBeInTheDocument();
    expect(dialog.contains(document.activeElement)).toBe(true);

    fireEvent.keyDown(dialog, { key: "Escape" });

    await waitFor(() => {
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
      expect(document.activeElement).toBe(menuButton);
    });
  });
});

describe("AdminLayout mobile drawer on resize", () => {
  const originalMatchMedia = window.matchMedia;

  afterEach(() => {
    Object.defineProperty(window, "matchMedia", {
      configurable: true,
      writable: true,
      value: originalMatchMedia,
    });
    cleanup();
  });

  it("closes the mobile drawer when the viewport widens to the desktop sidebar", async () => {
    const { fireEvent, act } = await import("@testing-library/react");
    const listeners = new Set<(e: { matches: boolean }) => void>();
    Object.defineProperty(window, "matchMedia", {
      configurable: true,
      writable: true,
      value: (query: string) => ({
        matches: false,
        media: query,
        addEventListener: (_: string, cb: (e: { matches: boolean }) => void) => listeners.add(cb),
        removeEventListener: (_: string, cb: (e: { matches: boolean }) => void) => listeners.delete(cb),
        addListener: (cb: (e: { matches: boolean }) => void) => listeners.add(cb),
        removeListener: (cb: (e: { matches: boolean }) => void) => listeners.delete(cb),
      }),
    });
    localStorage.setItem("admin_token", "tok");
    locationMock.mockReturnValue({ pathname: "/", searchStr: "" });
    useConfigMock.mockReturnValue({
      data: { user: { username: "alice", is_superuser: true } },
    } as any);
    useModelsMock.mockReturnValue({ data: { models: [] } });

    render(
      <AdminLayout>
        <div>Body</div>
      </AdminLayout>
    );
    fireEvent.click(screen.getByRole("button", { name: "Open navigation" }));
    expect(screen.getByRole("dialog", { name: "Admin navigation" })).toBeInTheDocument();

    act(() => {
      listeners.forEach((cb) => cb({ matches: true }));
    });

    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "Admin navigation" })).not.toBeInTheDocument();
    });
  });
});

describe("AdminLayout extension page subscription", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    clearRegisteredPages();
    localStorage.setItem("admin_token", "tok");
    locationMock.mockReturnValue({ pathname: "/", searchStr: "" });
    useConfigMock.mockReturnValue({
      data: { user: { username: "alice", is_superuser: true } },
    } as any);
    useModelsMock.mockReturnValue({ data: { models: [] } });
  });

  afterEach(() => {
    cleanup();
    clearRegisteredPages();
  });

  it("renders extension navigation links as soon as pages register asynchronously without route navigation", () => {
    render(
      <AdminLayout>
        <div>Body</div>
      </AdminLayout>
    );

    expect(screen.queryByText("Extensions")).not.toBeInTheDocument();
    expect(screen.queryByText("Sales Reports")).not.toBeInTheDocument();

    act(() => {
      registerPage(
        {
          path: "/reports",
          title: "Reports",
          nav: { label: "Sales Reports", group: "Analytics" },
        },
        () => <div>Reports page</div>
      );
    });

    expect(screen.getByText("Extensions")).toBeInTheDocument();
    expect(screen.getByText("Sales Reports")).toBeInTheDocument();
  });
});
