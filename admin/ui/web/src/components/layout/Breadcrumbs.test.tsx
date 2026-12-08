import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen } from "@testing-library/react";
import { Breadcrumbs } from "./Breadcrumbs";

const useNavigateMock = vi.hoisted(() => vi.fn());
const useParamsMock = vi.hoisted(() => vi.fn());
const useLocationMock = vi.hoisted(() => vi.fn());

vi.mock("@tanstack/react-router", () => ({
  useNavigate: () => useNavigateMock,
  useParams: () => useParamsMock(),
  useLocation: () => useLocationMock(),
  Link: ({ to, children, ...props }: any) => (
    <a href={typeof to === "string" ? to : "#"} {...props}>
      {children}
    </a>
  ),
}));

describe("Breadcrumbs", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useParamsMock.mockReturnValue({});
    useLocationMock.mockReturnValue({ pathname: "/" });
  });

  it("renders home breadcrumb at root path", () => {
    render(<Breadcrumbs />);
    expect(screen.getByText("Home")).toBeInTheDocument();
  });

  it("renders model list breadcrumbs automatically from route params", () => {
    useParamsMock.mockReturnValue({ model: "products" });
    useLocationMock.mockReturnValue({ pathname: "/products" });

    render(<Breadcrumbs />);
    expect(screen.getByText("Home")).toBeInTheDocument();
    expect(screen.getByText("Products")).toBeInTheDocument();
  });

  it("renders create mode breadcrumb when in create route", () => {
    useParamsMock.mockReturnValue({ model: "products" });
    useLocationMock.mockReturnValue({ pathname: "/products/create" });

    render(<Breadcrumbs />);
    expect(screen.getByText("Products")).toBeInTheDocument();
    expect(screen.getByText("Create")).toBeInTheDocument();
  });

  it("renders detail mode breadcrumb when in view route", () => {
    useParamsMock.mockReturnValue({ model: "products", id: "42" });
    useLocationMock.mockReturnValue({ pathname: "/products/42/view" });

    render(<Breadcrumbs />);
    expect(screen.getByText("Products")).toBeInTheDocument();
    expect(screen.getByText("View")).toBeInTheDocument();
  });

  it("renders custom breadcrumb items when provided", () => {
    render(
      <Breadcrumbs
        customItems={[
          { label: "Dashboard", path: "/" },
          { label: "Settings" },
        ]}
      />
    );
    expect(screen.getByText("Dashboard")).toBeInTheDocument();
    expect(screen.getByText("Settings")).toBeInTheDocument();
  });

  it("renders non-final path crumbs as real links with truncation classes and marks final crumb aria-current=page", () => {
    useParamsMock.mockReturnValue({ model: "inventory_adjustments" });
    useLocationMock.mockReturnValue({
      pathname: "/inventory_adjustments/create",
    });

    render(
      <Breadcrumbs
        models={[
          {
            name: "inventory_adjustments",
            verbose_name: "Inventory Adjustment",
            verbose_name_plural: "Inventory Adjustment Line Items",
            count: 5,
            permissions: { view: true, add: true, change: true, delete: true },
          },
        ]}
      />
    );

    const homeLink = screen.getByRole("link", { name: "Home" });
    expect(homeLink).toHaveAttribute("href", "/");
    expect(homeLink.className).toContain("min-w-0");
    expect(homeLink.className).toMatch(/max-w-/);

    const modelLink = screen.getByRole("link", {
      name: "Inventory Adjustment Line Items",
    });
    expect(modelLink).toHaveAttribute("href", "/inventory_adjustments");
    expect(modelLink.className).toContain("min-w-0");
    expect(modelLink.className).toMatch(/max-w-/);
    expect(modelLink.querySelector("span")?.className).toContain("truncate");

    const currentCrumb = screen.getByText("Create").closest("[aria-current]");
    expect(currentCrumb).toHaveAttribute("aria-current", "page");
    expect(currentCrumb?.parentElement?.className).toContain("shrink-0");
  });
});
