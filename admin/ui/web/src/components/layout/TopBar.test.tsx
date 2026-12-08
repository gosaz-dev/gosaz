import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { TopBar } from "./TopBar";

vi.mock("@tanstack/react-router", () => ({
  useNavigate: () => vi.fn(),
  useParams: () => ({}),
  useLocation: () => ({ pathname: "/" }),
  Link: ({ to, children, ...props }: any) => (
    <a href={typeof to === "string" ? to : "#"} {...props}>
      {children}
    </a>
  ),
}));

describe("TopBar", () => {
  it("renders the theme customizer trigger alongside ThemeToggle", () => {
    render(
      <TopBar
        models={[]}
        userName="Admin User"
        userRole="Super Admin"
        userInitials="AU"
        onOpenMobileNav={vi.fn()}
        onShowHelp={vi.fn()}
        onLogout={vi.fn()}
        showPluginHeader={false}
      />
    );

    expect(screen.getByTestId("theme-toggle")).toBeInTheDocument();
    const trigger = screen.getByTestId("theme-settings-trigger");
    expect(trigger).toBeInTheDocument();
    expect(trigger).toHaveAttribute("aria-label", "Open theme settings");

    fireEvent.click(trigger);
    expect(screen.getByTestId("theme-settings")).toBeInTheDocument();
  });
});
