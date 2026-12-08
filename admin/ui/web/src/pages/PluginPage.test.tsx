import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import PluginPage from "./PluginPage";
import apiClient from "../api/client";

const useParamsMock = vi.hoisted(() => vi.fn());
const sduiRootMock = vi.hoisted(() => vi.fn());

vi.mock("@tanstack/react-router", () => ({
  useParams: () => useParamsMock(),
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

vi.mock("../components/sdui/DynamicRenderer", () => ({
  SDUIRoot: ({ component }: { component: unknown }) => {
    sduiRootMock(component);
    return <div data-testid="sdui-root">{JSON.stringify(component)}</div>;
  },
}));

vi.mock("../api/client", () => ({
  default: {
    get: vi.fn(),
  },
}));

function renderPluginPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <PluginPage />
    </QueryClientProvider>
  );
}

describe("PluginPage", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useParamsMock.mockReturnValue({ pluginId: "reports", pageId: "overview" });
  });

  it("renders the response body directly from apiClient.get and URL-encodes segments", async () => {
    useParamsMock.mockReturnValue({
      pluginId: "sales/reports",
      pageId: "q1 overview",
    });
    const sduiPayload = { type: "card", props: { title: "Sales Overview" } };
    vi.mocked(apiClient.get).mockResolvedValueOnce(sduiPayload);

    renderPluginPage();

    await waitFor(() => {
      expect(screen.getByTestId("sdui-root")).toBeInTheDocument();
    });

    expect(apiClient.get).toHaveBeenCalledWith(
      "/plugins/sales%2Freports/pages/q1%20overview"
    );
    expect(sduiRootMock).toHaveBeenCalledWith(sduiPayload);
  });

  it("renders ErrorState with server message and Retry button on 500 error", async () => {
    vi.mocked(apiClient.get)
      .mockRejectedValueOnce({
        message: "Request failed with status code 500",
        response: {
          status: 500,
          data: { error: { message: "Report engine unavailable" } },
        },
      })
      .mockResolvedValueOnce({ type: "text", props: { content: "Recovered" } });

    renderPluginPage();

    await waitFor(() => {
      expect(screen.getByRole("alert")).toBeInTheDocument();
    });

    expect(
      screen.getByRole("heading", { level: 1, name: "Could not load plugin page" })
    ).toBeInTheDocument();
    expect(screen.getByText("Report engine unavailable")).toBeInTheDocument();
    expect(
      screen.queryByText(/Request failed with status code/)
    ).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Retry" }));

    await waitFor(() => {
      expect(screen.getByTestId("sdui-root")).toBeInTheDocument();
    });
  });

  it("renders 404 ErrorState without Retry button", async () => {
    vi.mocked(apiClient.get).mockRejectedValueOnce({
      message: "Request failed with status code 404",
      response: {
        status: 404,
        data: { message: "Plugin page does not exist" },
      },
    });

    renderPluginPage();

    await waitFor(() => {
      expect(screen.getByRole("alert")).toBeInTheDocument();
    });

    expect(
      screen.getByRole("heading", { level: 1, name: "Plugin page not found" })
    ).toBeInTheDocument();
    expect(screen.getByText("Plugin page does not exist")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Retry" })).not.toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Back to dashboard" })
    ).toHaveAttribute("href", "/");
  });
});
