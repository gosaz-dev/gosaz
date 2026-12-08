import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { Sidebar } from "./Sidebar";

vi.mock("@tanstack/react-router", () => ({
  Link: ({ to, params, children, ...props }: any) => {
    let href = typeof to === "string" ? to : "#";
    if (params && typeof to === "string") {
      href = to.replace(/\$([a-zA-Z0-9_]+)/g, (_, key) =>
        params[key] !== undefined ? String(params[key]) : `$${key}`
      );
    }
    return (
      <a href={href} {...props}>
        {children}
      </a>
    );
  },
}));

const models = [
  {
    name: "orders",
    verbose_name: "Order",
    verbose_name_plural: "Orders",
    icon: "shopping-cart",
    count: 1284,
  },
  {
    name: "products",
    verbose_name: "Product",
    verbose_name_plural: "Products",
    icon: "package",
    count: 318,
  },
];

describe("Sidebar", () => {
  it("renders site title, core links, model counts, and toggles pins", () => {
    const go = vi.fn();
    const togglePinnedModel = vi.fn();
    const setExpandedSections = vi.fn();
    const setSidebarOpen = vi.fn();
    const onLogout = vi.fn();

    render(
      <Sidebar
        siteTitle="Northwind Goods"
        models={models}
        groupByModel={[{ label: "Sales", models }]}
        pluginSections={[]}
        pinnedModels={["orders"]}
        togglePinnedModel={togglePinnedModel}
        expandedSections={{}}
        setExpandedSections={setExpandedSections}
        sidebarOpen={false}
        setSidebarOpen={setSidebarOpen}
        pathname="/orders"
        go={go}
        onLogout={onLogout}
        logoutPending={false}
        prefersReducedMotion={true}
      />
    );

    expect(screen.getByTestId("sidebar-brand-title")).toHaveTextContent(
      "Northwind Goods"
    );
    expect(screen.getByTestId("nav-dashboard")).toHaveAttribute("href", "/");
    expect(screen.getByTestId("nav-schema")).toHaveAttribute("href", "/registry");

    const activityLink = screen.getByTestId("nav-activity");
    expect(activityLink.tagName).toBe("A");
    expect(activityLink).toHaveAttribute("href", "/activity");
    fireEvent.click(activityLink);
    expect(setSidebarOpen).toHaveBeenCalledWith(false);

    expect(screen.getByTestId("sidebar-pinned-group")).toBeInTheDocument();
    const pinnedOrders = screen.getByTestId("nav-pinned-orders");
    expect(pinnedOrders.tagName).toBe("A");
    expect(pinnedOrders).toHaveAttribute("href", "/orders");
    expect(pinnedOrders).toHaveAttribute("aria-current", "page");

    const ordersLink = screen.getByTestId("nav-orders");
    expect(ordersLink.tagName).toBe("A");
    expect(ordersLink).toHaveAttribute("href", "/orders");
    expect(ordersLink).toHaveAttribute("aria-current", "page");

    const productsLink = screen.getByTestId("nav-products");
    expect(productsLink.tagName).toBe("A");
    expect(productsLink).toHaveAttribute("href", "/products");
    expect(productsLink).not.toHaveAttribute("aria-current");

    expect(screen.getAllByText("1,284").length).toBeGreaterThanOrEqual(1);
    expect(screen.getByText("318")).toBeInTheDocument();

    fireEvent.click(screen.getByLabelText("Pin Products"));
    expect(togglePinnedModel).toHaveBeenCalledWith("products");
  });

  it("filters models case-insensitively across groups and pinned models, and resets on clear", () => {
    render(
      <Sidebar
        siteTitle="Northwind Goods"
        models={models}
        groupByModel={[
          { label: "Sales", models: [models[0]] },
          { label: "Catalog", models: [models[1]] },
        ]}
        pluginSections={[]}
        pinnedModels={["orders"]}
        togglePinnedModel={vi.fn()}
        expandedSections={{}}
        setExpandedSections={vi.fn()}
        sidebarOpen={false}
        setSidebarOpen={vi.fn()}
        pathname="/"
        go={vi.fn()}
        onLogout={vi.fn()}
        logoutPending={false}
        prefersReducedMotion={true}
      />
    );

    const filterInput = screen.getByLabelText("Filter models");
    expect(filterInput).toHaveAttribute("placeholder", "Filter models…");
    expect(screen.queryByLabelText("Clear model filter")).not.toBeInTheDocument();

    // Narrow to "product" — hides Sales group and pinned Orders
    fireEvent.change(filterInput, { target: { value: "PROD" } });
    expect(screen.getByTestId("nav-products")).toBeInTheDocument();
    expect(screen.queryByTestId("nav-orders")).not.toBeInTheDocument();
    expect(screen.queryByTestId("sidebar-pinned-group")).not.toBeInTheDocument();
    expect(screen.queryByText("Sales")).not.toBeInTheDocument();
    expect(screen.getByText("Catalog")).toBeInTheDocument();

    // Non-matching query shows empty message
    fireEvent.change(filterInput, { target: { value: "zzzzzz" } });
    expect(screen.getByText("No models match")).toBeInTheDocument();
    expect(screen.queryByTestId("nav-products")).not.toBeInTheDocument();

    // Clear button resets filter
    const clearButton = screen.getByLabelText("Clear model filter");
    fireEvent.click(clearButton);
    expect(filterInput).toHaveValue("");
    expect(screen.queryByLabelText("Clear model filter")).not.toBeInTheDocument();
    expect(screen.getByTestId("nav-orders")).toBeInTheDocument();
    expect(screen.getByTestId("nav-products")).toBeInTheDocument();
    expect(screen.getByTestId("sidebar-pinned-group")).toBeInTheDocument();
  });

  it("renders a collapsible header per group with model count and toggles models on click", () => {
    function ControlledSidebar() {
      const [expandedSections, setExpandedSections] = useState<
        Record<string, boolean>
      >({});
      return (
        <Sidebar
          siteTitle="Northwind Goods"
          models={models}
          groupByModel={[
            { label: "Sales", models: [models[0]] },
            { label: "Catalog", models: [models[1]] },
          ]}
          pluginSections={[]}
          pinnedModels={[]}
          togglePinnedModel={vi.fn()}
          expandedSections={expandedSections}
          setExpandedSections={setExpandedSections}
          sidebarOpen={false}
          setSidebarOpen={vi.fn()}
          pathname="/"
          go={vi.fn()}
          onLogout={vi.fn()}
          logoutPending={false}
          prefersReducedMotion={true}
        />
      );
    }

    render(<ControlledSidebar />);

    const salesHeader = screen.getByTestId("sidebar-group-sales");
    const catalogHeader = screen.getByTestId("sidebar-group-catalog");
    expect(salesHeader).toHaveAttribute("aria-expanded", "true");
    expect(salesHeader).toHaveTextContent("Sales");
    expect(salesHeader).toHaveTextContent("1");
    expect(catalogHeader).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByTestId("nav-orders")).toBeInTheDocument();
    expect(screen.getByTestId("nav-products")).toBeInTheDocument();

    fireEvent.click(salesHeader);
    expect(salesHeader).toHaveAttribute("aria-expanded", "false");
    expect(screen.queryByTestId("nav-orders")).not.toBeInTheDocument();
    expect(screen.getByTestId("nav-products")).toBeInTheDocument();

    fireEvent.click(salesHeader);
    expect(salesHeader).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByTestId("nav-orders")).toBeInTheDocument();
  });

  it("forces collapsed groups expanded while model filter is non-empty", () => {
    render(
      <Sidebar
        siteTitle="Northwind Goods"
        models={models}
        groupByModel={[
          { label: "Sales", models: [models[0]] },
          { label: "Catalog", models: [models[1]] },
        ]}
        pluginSections={[]}
        pinnedModels={[]}
        togglePinnedModel={vi.fn()}
        expandedSections={{ "group:Sales": false, "group:Catalog": false }}
        setExpandedSections={vi.fn()}
        sidebarOpen={false}
        setSidebarOpen={vi.fn()}
        pathname="/"
        go={vi.fn()}
        onLogout={vi.fn()}
        logoutPending={false}
        prefersReducedMotion={true}
      />
    );

    expect(screen.getByTestId("sidebar-group-sales")).toHaveAttribute(
      "aria-expanded",
      "false"
    );
    expect(screen.getByTestId("sidebar-group-catalog")).toHaveAttribute(
      "aria-expanded",
      "false"
    );
    expect(screen.queryByTestId("nav-orders")).not.toBeInTheDocument();
    expect(screen.queryByTestId("nav-products")).not.toBeInTheDocument();

    const filterInput = screen.getByLabelText("Filter models");
    fireEvent.change(filterInput, { target: { value: "prod" } });

    expect(screen.getByTestId("sidebar-group-catalog")).toHaveAttribute(
      "aria-expanded",
      "true"
    );
    expect(screen.getByTestId("nav-products")).toBeInTheDocument();

    fireEvent.change(filterInput, { target: { value: "" } });
    expect(screen.queryByTestId("nav-products")).not.toBeInTheDocument();
  });

  it("hides desktop sidebar below lg and renders mobile drawer as a modal dialog when open", () => {
    function DrawerHarness() {
      const [open, setOpen] = useState(false);
      return (
        <div>
          <button
            type="button"
            aria-label="Open navigation"
            onClick={() => setOpen(true)}
          >
            Menu
          </button>
          <Sidebar
            siteTitle="Northwind Goods"
            models={models}
            groupByModel={[{ label: "Sales", models }]}
            pluginSections={[]}
            pinnedModels={[]}
            togglePinnedModel={vi.fn()}
            expandedSections={{}}
            setExpandedSections={vi.fn()}
            sidebarOpen={open}
            setSidebarOpen={setOpen}
            pathname="/"
            onLogout={vi.fn()}
            logoutPending={false}
            prefersReducedMotion={true}
          />
        </div>
      );
    }

    render(<DrawerHarness />);

    // When closed, desktop aside has display:none below lg (hidden lg:flex) and no modal dialog exists
    const desktopAside = screen.getByRole("complementary", {
      name: "Admin navigation",
    });
    expect(desktopAside.className).toContain("hidden");
    expect(desktopAside.className).toContain("lg:flex");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    // Open mobile drawer
    const openBtn = screen.getByRole("button", { name: "Open navigation" });
    openBtn.focus();
    fireEvent.click(openBtn);

    const dialog = screen.getByRole("dialog", { name: "Admin navigation" });
    expect(dialog).toBeInTheDocument();
    expect(dialog).toContainElement(
      screen.getByRole("complementary", { name: "Admin navigation" })
    );
    // Focus moves inside the drawer and body scroll is locked
    expect(dialog.contains(document.activeElement)).toBe(true);
    expect(
      document.body.hasAttribute("data-scroll-locked") ||
        document.body.style.overflow === "hidden"
    ).toBe(true);

    // Escape closes the drawer and unlocks body scroll
    fireEvent.keyDown(dialog, { key: "Escape" });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(document.body.hasAttribute("data-scroll-locked")).toBe(false);
  });
});
