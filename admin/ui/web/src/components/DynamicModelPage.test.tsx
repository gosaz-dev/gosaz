import { beforeEach, describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import * as React from "react";
import DynamicModelPage from "./DynamicModelPage";

const useModelMetadataMock = vi.hoisted(() => vi.fn());
const useParamsMock = vi.hoisted(() => vi.fn());
const listMountSpy = vi.hoisted(() => vi.fn());
const upsertMountSpy = vi.hoisted(() => vi.fn());
const viewMountSpy = vi.hoisted(() => vi.fn());

vi.mock("../api/hooks/adminHooks", () => ({
  useModelMetadata: useModelMetadataMock,
}));

vi.mock("@tanstack/react-router", () => ({
  useParams: useParamsMock,
  Link: ({ children, to, ...props }: React.AnchorHTMLAttributes<HTMLAnchorElement> & { to: string }) => (
    <a href={to} {...props}>
      {children}
    </a>
  ),
}));

vi.mock("./layout/AdminLayout", () => ({
  default: ({ children }: { children: React.ReactNode }) => (
    <div data-testid="admin-layout">{children}</div>
  ),
}));

vi.mock("../pages/ModelListPage", () => ({
  default: () => {
    React.useEffect(() => {
      listMountSpy();
    }, []);
    return <div>LIST_PAGE</div>;
  },
}));

vi.mock("../pages/ModelUpsertPage", () => ({
  default: ({ mode }: { mode: string }) => {
    React.useEffect(() => {
      upsertMountSpy(mode);
    }, [mode]);
    return <div>UPSERT_{mode}</div>;
  },
}));

vi.mock("../pages/ModelViewPage", () => ({
  default: () => {
    React.useEffect(() => {
      viewMountSpy();
    }, []);
    return <div>VIEW_PAGE</div>;
  },
}));

describe("DynamicModelPage", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useParamsMock.mockReturnValue({ model: "products" });
    useModelMetadataMock.mockReturnValue({
      data: { name: "products" },
      isLoading: false,
      error: null,
    });
  });

  it("renders loading state while metadata is loading", () => {
    useModelMetadataMock.mockReturnValue({
      data: null,
      isLoading: true,
      error: null,
    });

    const { container } = render(<DynamicModelPage mode="list" />);

    expect(screen.getByTestId("admin-layout")).toBeInTheDocument();
    expect(screen.getByRole("status")).toBeInTheDocument();
    expect(container.querySelector(".animate-spin")).toBeInTheDocument();
  });

  it("renders AdminLayout and Model not found ErrorState when model is unknown (404)", () => {
    useModelMetadataMock.mockReturnValue({
      data: null,
      isLoading: false,
      error: {
        message: "Request failed with status code 404",
        response: { status: 404, data: { message: "model not found" } },
      },
      refetch: vi.fn(),
    });

    render(<DynamicModelPage mode="list" />);

    expect(screen.getByTestId("admin-layout")).toBeInTheDocument();
    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 1, name: "Model not found" })
    ).toBeInTheDocument();
    expect(
      screen.getByText('No model named "products" is registered.')
    ).toBeInTheDocument();
    const backLink = screen.getByRole("link", { name: "Back to dashboard" });
    expect(backLink).toHaveAttribute("href", "/");
    expect(screen.queryByRole("button", { name: "Retry" })).not.toBeInTheDocument();
  });

  it("renders AdminLayout and server error with Retry when metadata fails with 500", () => {
    const refetch = vi.fn();
    useModelMetadataMock.mockReturnValue({
      data: null,
      isLoading: false,
      error: {
        message: "Request failed with status code 500",
        response: { status: 500, data: { error: { message: "Metadata store offline" } } },
      },
      refetch,
    });

    render(<DynamicModelPage mode="list" />);

    expect(screen.getByTestId("admin-layout")).toBeInTheDocument();
    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 1, name: "Could not load model" })
    ).toBeInTheDocument();
    expect(screen.getByText("Metadata store offline")).toBeInTheDocument();
    expect(screen.queryByText(/Request failed with status code/)).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Retry" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Back to dashboard" })).toHaveAttribute("href", "/");
  });

  it("renders AdminLayout and permission error without Retry when metadata fails with 403", () => {
    useModelMetadataMock.mockReturnValue({
      data: null,
      isLoading: false,
      error: {
        message: "Request failed with status code 403",
        response: { status: 403, data: { message: "Forbidden" } },
      },
      refetch: vi.fn(),
    });

    render(<DynamicModelPage mode="list" />);

    expect(screen.getByTestId("admin-layout")).toBeInTheDocument();
    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 1, name: "Permission denied" })
    ).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Retry" })).not.toBeInTheDocument();
  });

  it("renders list mode", () => {
    render(<DynamicModelPage mode="list" />);
    expect(screen.getByText("LIST_PAGE")).toBeInTheDocument();
  });

  it("renders create mode", () => {
    render(<DynamicModelPage mode="create" />);
    expect(screen.getByText("UPSERT_create")).toBeInTheDocument();
  });

  it("renders edit mode", () => {
    render(<DynamicModelPage mode="edit" />);
    expect(screen.getByText("UPSERT_edit")).toBeInTheDocument();
  });

  it("renders detail mode with model view page", () => {
    render(<DynamicModelPage mode="detail" />);
    expect(screen.getByText("VIEW_PAGE")).toBeInTheDocument();
  });

  it("remounts list, edit, and view pages when model or id params change", () => {
    useParamsMock.mockReturnValue({ model: "products" });
    const { rerender } = render(<DynamicModelPage mode="list" />);
    expect(listMountSpy).toHaveBeenCalledTimes(1);

    useParamsMock.mockReturnValue({ model: "orders" });
    rerender(<DynamicModelPage mode="list" />);
    expect(listMountSpy).toHaveBeenCalledTimes(2);

    useParamsMock.mockReturnValue({ model: "orders", id: "1" });
    rerender(<DynamicModelPage mode="edit" />);
    expect(upsertMountSpy).toHaveBeenCalledTimes(1);

    useParamsMock.mockReturnValue({ model: "orders", id: "2" });
    rerender(<DynamicModelPage mode="edit" />);
    expect(upsertMountSpy).toHaveBeenCalledTimes(2);

    useParamsMock.mockReturnValue({ model: "orders", id: "1" });
    rerender(<DynamicModelPage mode="detail" />);
    expect(viewMountSpy).toHaveBeenCalledTimes(1);

    useParamsMock.mockReturnValue({ model: "orders", id: "2" });
    rerender(<DynamicModelPage mode="detail" />);
    expect(viewMountSpy).toHaveBeenCalledTimes(2);
  });
});
