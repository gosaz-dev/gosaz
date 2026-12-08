import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { SidebarItem } from "./SidebarItem";

vi.mock("@tanstack/react-router", () => ({
  Link: ({ to, children, ...props }: any) => (
    <a href={typeof to === "string" ? to : "#"} {...props}>
      {children}
    </a>
  ),
}));

describe("SidebarItem", () => {
  it("renders leaf navigation items as real links with aria-current when active", () => {
    const onNavigate = vi.fn();
    render(
      <SidebarItem
        item={{ label: "Reports", path: "/admin/plugins/analytics/pages/reports" }}
        pathname="/plugins/analytics/pages/reports"
        onNavigate={onNavigate}
      />
    );

    const link = screen.getByRole("link", { name: "Reports" });
    expect(link).toHaveAttribute("href", "/plugins/analytics/pages/reports");
    expect(link).toHaveAttribute("aria-current", "page");

    fireEvent.click(link);
    expect(onNavigate).toHaveBeenCalledWith("/plugins/analytics/pages/reports");
  });

  it("renders expandable parent items as buttons that toggle children links", () => {
    const onNavigate = vi.fn();
    render(
      <SidebarItem
        item={{
          label: "Analytics",
          children: [
            { label: "Overview", path: "/plugins/analytics/pages/overview" },
          ],
        }}
        pathname="/"
        onNavigate={onNavigate}
      />
    );

    const toggle = screen.getByRole("button", { name: "Analytics" });
    expect(toggle).toHaveAttribute("aria-expanded", "false");
    expect(screen.queryByRole("link", { name: "Overview" })).not.toBeInTheDocument();

    fireEvent.click(toggle);
    expect(toggle).toHaveAttribute("aria-expanded", "true");
    const childLink = screen.getByRole("link", { name: "Overview" });
    expect(childLink).toHaveAttribute("href", "/plugins/analytics/pages/overview");
    expect(childLink).not.toHaveAttribute("aria-current");
  });
});
