import { beforeEach, describe, expect, it, vi } from "vitest";
import { act, render, screen } from "@testing-library/react";
import ExtensionPageRoute from "./ExtensionPageRoute";
import { GosazAdmin, clearRegisteredPages } from "../lib/extensions/api";
import { clearExtensionFailures } from "../lib/extensions/loader";

const mockLocation = vi.hoisted(() => ({ pathname: "/ext/analytics/overview" }));
const mockParams = vi.hoisted(() => ({ _splat: "analytics/overview" }));
const useModelsMock = vi.hoisted(() => vi.fn());

vi.mock("@tanstack/react-router", () => ({
  useLocation: () => mockLocation,
  useParams: () => mockParams,
  Link: ({ children, to, ...props }: React.AnchorHTMLAttributes<HTMLAnchorElement> & { to: string }) => (
    <a href={to} {...props}>
      {children}
    </a>
  ),
}));

vi.mock("../components/layout/AdminLayout", () => ({
  default: ({ children }: { children: React.ReactNode }) => (
    <div data-testid="admin-layout">{children}</div>
  ),
}));

vi.mock("../api/hooks/adminHooks", () => ({
  useModels: () => useModelsMock(),
}));

describe("ExtensionPageRoute", () => {
  beforeEach(() => {
    clearRegisteredPages();
    clearExtensionFailures();
    vi.clearAllMocks();
    mockLocation.pathname = "/ext/analytics/overview";
    mockParams._splat = "analytics/overview";
    useModelsMock.mockReturnValue({ data: { models: [] }, isLoading: false });
  });

  it("shows loading state while metadata/extensions are still loading and renders once registered", () => {
    useModelsMock.mockReturnValue({ data: undefined, isLoading: true });

    const { rerender } = render(<ExtensionPageRoute />);

    expect(screen.getByRole("status")).toBeInTheDocument();
    expect(screen.queryByText("Extension Page Not Found")).not.toBeInTheDocument();

    act(() => {
      GosazAdmin.registerPage(
        { path: "overview", title: "Analytics", extension: "analytics" },
        () => <div data-testid="late-ext-page">Loaded Extension Page</div>
      );
    });

    useModelsMock.mockReturnValue({ data: { models: [] }, isLoading: false });
    rerender(<ExtensionPageRoute />);

    expect(screen.getByTestId("late-ext-page")).toBeInTheDocument();
    expect(screen.getByText("Loaded Extension Page")).toBeInTheDocument();
  });

  it("re-renders when an extension registers a page after the first render", () => {
    render(<ExtensionPageRoute />);

    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 1, name: "Extension Page Not Found" })
    ).toBeInTheDocument();

    act(() => {
      GosazAdmin.registerPage(
        { path: "overview", title: "Analytics", extension: "analytics" },
        () => <div data-testid="async-ext-page">Async Extension Content</div>
      );
    });

    expect(screen.getByTestId("async-ext-page")).toBeInTheDocument();
    expect(screen.getByText("Async Extension Content")).toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("renders ErrorState with h1 and Back to dashboard link when not found after loading completes", () => {
    render(<ExtensionPageRoute />);

    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 1, name: "Extension Page Not Found" })
    ).toBeInTheDocument();
    expect(
      screen.getByText("No extension page is registered at /ext/analytics/overview.")
    ).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Back to dashboard" })
    ).toHaveAttribute("href", "/");
  });
});
