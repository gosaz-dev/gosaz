import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import LoginPage from "./LoginPage";

const loginMock = vi.hoisted(() => vi.fn());
const navigateMock = vi.hoisted(() => vi.fn());
const useSearchMock = vi.hoisted(() => vi.fn());

vi.mock("@tanstack/react-router", () => ({
  useNavigate: () => navigateMock,
  useSearch: () => useSearchMock(),
}));

vi.mock("../api/client", () => ({
  adminAPI: {
    login: (...args: any[]) => loginMock(...args),
  },
}));

describe("LoginPage", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    useSearchMock.mockReturnValue({});
    window.history.replaceState({}, "", "/admin/login");
  });

  it("renders accessible form without forgot password link and calls login API on submit", async () => {
    loginMock.mockResolvedValueOnce({ token: "tok-123" });

    render(<LoginPage />);

    expect(screen.getByText("Gosaz Admin")).toBeInTheDocument();
    expect(
      screen.queryByText(/forgot password/i)
    ).not.toBeInTheDocument();

    const usernameInput = screen.getByLabelText("Username");
    const passwordInput = screen.getByLabelText("Password");

    fireEvent.change(usernameInput, { target: { value: "staff_user" } });
    fireEvent.change(passwordInput, { target: { value: "s3cret" } });
    fireEvent.click(screen.getByRole("button", { name: "Sign in" }));

    await waitFor(() => {
      expect(loginMock).toHaveBeenCalledWith({
        username: "staff_user",
        password: "s3cret",
      });
    });

    await waitFor(() => {
      expect(localStorage.getItem("admin_token")).toBe("tok-123");
      expect(navigateMock).toHaveBeenCalledWith({ to: "/" });
    });
  });

  it("shows API error in role=alert when login fails and supports password visibility toggle", async () => {
    loginMock.mockRejectedValueOnce({
      response: {
        status: 401,
        data: { error: { message: "Invalid credentials" } },
      },
    });

    render(<LoginPage />);

    const passwordInput = screen.getByLabelText("Password") as HTMLInputElement;
    expect(passwordInput.type).toBe("password");
    fireEvent.click(screen.getByRole("button", { name: "Show password" }));
    expect(passwordInput.type).toBe("text");

    fireEvent.change(screen.getByLabelText("Username"), {
      target: { value: "admin" },
    });
    fireEvent.change(passwordInput, { target: { value: "wrong" } });
    fireEvent.click(screen.getByRole("button", { name: "Sign in" }));

    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("Invalid credentials");
  });

  it("navigates to a safe redirect path with query string after sign-in", async () => {
    const meta = document.createElement("meta");
    meta.name = "gosaz-admin-prefix";
    meta.content = "/ops/admin";
    document.head.appendChild(meta);

    try {
      useSearchMock.mockReturnValue({ redirect: "/currencies?page=1" });
      loginMock.mockResolvedValueOnce({ token: "tok-456" });

      render(<LoginPage />);

      fireEvent.change(screen.getByLabelText("Username"), {
        target: { value: "admin" },
      });
      fireEvent.change(screen.getByLabelText("Password"), {
        target: { value: "secret" },
      });
      fireEvent.click(screen.getByRole("button", { name: "Sign in" }));

      await waitFor(() => {
        expect(navigateMock).toHaveBeenCalledWith({
          href: "/ops/admin/currencies?page=1",
        });
      });
    } finally {
      meta.remove();
    }
  });

  it("navigates to a safe path without query string via to option", async () => {
    useSearchMock.mockReturnValue({ redirect: "/categories" });
    loginMock.mockResolvedValueOnce({ token: "tok-789" });

    render(<LoginPage />);

    fireEvent.change(screen.getByLabelText("Username"), {
      target: { value: "admin" },
    });
    fireEvent.change(screen.getByLabelText("Password"), {
      target: { value: "secret" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Sign in" }));

    await waitFor(() => {
      expect(navigateMock).toHaveBeenCalledWith({ to: "/categories" });
    });
  });

  it.each([
    "//evil.com",
    "/\\evil.com",
    "https://evil.com/phish",
    "javascript:alert(1)",
    "/login",
    "/login?redirect=/currencies",
  ])("rejects unsafe redirect %s and falls back to /", async (unsafeRedirect) => {
    useSearchMock.mockReturnValue({ redirect: unsafeRedirect });
    loginMock.mockResolvedValueOnce({ token: "tok-safe" });

    render(<LoginPage />);

    fireEvent.change(screen.getByLabelText("Username"), {
      target: { value: "admin" },
    });
    fireEvent.change(screen.getByLabelText("Password"), {
      target: { value: "secret" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Sign in" }));

    await waitFor(() => {
      expect(navigateMock).toHaveBeenCalledWith({ to: "/" });
    });
  });

  it.each([
    {
      label: "400 without server message",
      error: { response: { status: 400, data: {} } },
      expected: "Invalid username or password",
    },
    {
      label: "401 without server message",
      error: { response: { status: 401, data: {} } },
      expected: "Invalid username or password",
    },
    {
      label: "429 rate limited",
      error: { response: { status: 429, data: {} } },
      expected: "Too many attempts. Try again in a moment.",
    },
    {
      label: "503 login not configured",
      error: { response: { status: 503, data: {} } },
      expected: "Admin login is not configured on the server.",
    },
    {
      label: "500 server error",
      error: { response: { status: 500, data: {} } },
      expected: "The server could not sign you in. Try again.",
    },
    {
      label: "502 bad gateway",
      error: { response: { status: 502, data: {} } },
      expected: "The server could not sign you in. Try again.",
    },
    {
      label: "network failure with no response",
      error: new Error("Network Error"),
      expected: "Can't reach the server. Check your connection.",
    },
    {
      label: "server message overrides status fallback",
      error: {
        response: {
          status: 500,
          data: { error: { message: "Identity backend unavailable" } },
        },
      },
      expected: "Identity backend unavailable",
    },
  ])("shows specific error copy for $label and links alert via aria-describedby", async ({ error, expected }) => {
    loginMock.mockRejectedValueOnce(error);

    render(<LoginPage />);

    const usernameInput = screen.getByLabelText("Username");
    const passwordInput = screen.getByLabelText("Password");
    expect(usernameInput).not.toHaveAttribute("aria-describedby");
    expect(passwordInput).not.toHaveAttribute("aria-describedby");

    fireEvent.change(usernameInput, { target: { value: "admin" } });
    fireEvent.change(passwordInput, { target: { value: "wrong" } });
    fireEvent.click(screen.getByRole("button", { name: "Sign in" }));

    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent(expected);
    expect(alert.id).toBeTruthy();
    expect(usernameInput).toHaveAttribute("aria-describedby", alert.id);
    expect(passwordInput).toHaveAttribute("aria-describedby", alert.id);
  });
});
