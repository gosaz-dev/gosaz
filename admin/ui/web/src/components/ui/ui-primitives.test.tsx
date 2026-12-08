import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen } from "@testing-library/react";
import { Skeleton, SkeletonCard } from "./skeleton";
import { Toaster } from "./toaster";
import { EmptyValue } from "./empty-state";
import { PageHeader } from "./page-header";
import { Tabs, TabsList, TabsTrigger, TabsContent } from "./tabs";
import { Badge } from "./badge";
import { Tooltip, TooltipProvider, TooltipTrigger, TooltipContent } from "./tooltip";
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubTrigger,
  DropdownMenuSubContent,
} from "./dropdown-menu";
import { useThemeStore } from "@/store/themeStore";

const sonnerPropsSpy = vi.hoisted(() => vi.fn());

vi.mock("sonner", () => ({
  Toaster: (props: any) => {
    sonnerPropsSpy(props);
    return <div data-testid="mock-sonner" data-theme={props.theme} />;
  },
}));

describe("UI Primitives (D-04, D-05, D-06, D-12, D-21, D-22, D-25)", () => {
  beforeEach(() => {
    sonnerPropsSpy.mockClear();
  });

  it("D-05: Skeleton does not force inline height when h-* className is passed, and defaults via h-4 class", () => {
    const { container, rerender } = render(
      <Skeleton className="h-[280px] w-full" />
    );
    const el = container.firstElementChild as HTMLElement;
    expect(el.style.height).toBe("");
    expect(el.className).toContain("h-[280px]");
    expect(el.className).not.toMatch(/\bh-4\b/);

    rerender(<Skeleton />);
    const defaultEl = container.firstElementChild as HTMLElement;
    expect(defaultEl.style.height).toBe("");
    expect(defaultEl.className).toMatch(/\bh-4\b/);

    rerender(<Skeleton height={48} style={{ opacity: 0.5 }} />);
    const explicitEl = container.firstElementChild as HTMLElement;
    expect(explicitEl.style.height).toBe("48px");
    expect(explicitEl.style.opacity).toBe("0.5");

    const { container: cardContainer } = render(<SkeletonCard />);
    expect(cardContainer.innerHTML).not.toContain("shadow-sm");
    expect(cardContainer.innerHTML).not.toContain("rounded-xl");
  });

  it("D-06: Toaster forwards resolvedTheme from useThemeStore, uses unstyled tokens, and provides icons", () => {
    useThemeStore.setState({ theme: "dark", resolvedTheme: "dark" });
    render(<Toaster />);
    expect(screen.getByTestId("mock-sonner")).toHaveAttribute(
      "data-theme",
      "dark"
    );
    const props = sonnerPropsSpy.mock.calls[0]?.[0];
    expect(props.toastOptions?.unstyled).toBe(true);
    expect(props.icons?.error).toBeDefined();
    expect(props.icons?.success).toBeDefined();
  });

  it("D-12: TooltipContent renders inside a portal outside overflow-hidden containers", () => {
    const { container } = render(
      <div className="overflow-hidden" data-testid="clipped-parent">
        <TooltipProvider>
          <Tooltip open>
            <TooltipTrigger asChild>
              <button type="button">Trigger</button>
            </TooltipTrigger>
            <TooltipContent>Portaled tip</TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>
    );

    const parent = container.querySelector('[data-testid="clipped-parent"]')!;
    const tips = screen.getAllByText("Portaled tip");
    expect(tips.length).toBeGreaterThan(0);
    // The visible tooltip content element should be portaled to document.body, outside clipped-parent
    expect(parent.contains(tips[0])).toBe(false);
  });

  it("D-04 & D-12 & D-25: DropdownMenu uses border separator, shadow-overlay, and portals SubContent", () => {
    const { container } = render(
      <div className="overflow-hidden" data-testid="menu-host">
        <DropdownMenu open>
          <DropdownMenuTrigger asChild>
            <button type="button">Menu</button>
          </DropdownMenuTrigger>
          <DropdownMenuContent>
            <DropdownMenuItem>First</DropdownMenuItem>
            <DropdownMenuSeparator data-testid="menu-sep" />
            <DropdownMenuSub open>
              <DropdownMenuSubTrigger>More</DropdownMenuSubTrigger>
              <DropdownMenuSubContent>
                <DropdownMenuItem>Nested item</DropdownMenuItem>
              </DropdownMenuSubContent>
            </DropdownMenuSub>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    );

    const sep = screen.getByTestId("menu-sep");
    expect(sep.className).toContain("bg-border");
    expect(sep.className).not.toContain("bg-muted");

    const host = container.querySelector('[data-testid="menu-host"]')!;
    const nested = screen.getByText("Nested item");
    expect(host.contains(nested)).toBe(false);

    const content = screen.getByText("First").closest("[role='menu']")!;
    expect(content.className).toContain("shadow-overlay");
    expect(content.className).not.toContain("shadow-md");
  });

  it("D-21: EmptyValue uses role=img with accessible label", () => {
    render(<EmptyValue />);
    const el = screen.getByRole("img", { name: "No value" });
    expect(el).toHaveTextContent("—");
  });

  it("D-22: PageHeader wraps on narrow screens, uppercases eyebrow, and exposes full title", () => {
    render(
      <PageHeader
        eyebrow="Catalog"
        title="Very Long Model Name For Mobile Viewport"
        actions={<button type="button">Create</button>}
      />
    );
    const eyebrow = screen.getByText("Catalog");
    expect(eyebrow.className).toContain("uppercase");

    const heading = screen.getByRole("heading", { level: 1 });
    expect(heading.className).not.toContain("truncate");
    expect(heading.className).toContain("break-words");
    expect(heading).toHaveAttribute(
      "title",
      "Very Long Model Name For Mobile Viewport"
    );

    const row = heading.parentElement?.parentElement;
    expect(row?.className).toContain("flex-wrap");
  });

  it("D-25: TabsList scrolls horizontally without active shadow and Badge defaults to neutral without shadow", () => {
    render(
      <div>
        <Tabs defaultValue="a">
          <TabsList data-testid="tabs-list">
            <TabsTrigger value="a">Tab A</TabsTrigger>
            <TabsTrigger value="b">Tab B</TabsTrigger>
          </TabsList>
          <TabsContent value="a">Content A</TabsContent>
        </Tabs>
        <Badge data-testid="default-badge">Neutral</Badge>
      </div>
    );

    const list = screen.getByTestId("tabs-list");
    expect(list.className).toContain("max-w-full");
    expect(list.className).toContain("overflow-x-auto");

    const trigger = screen.getByRole("tab", { name: "Tab A" });
    expect(trigger.className).not.toContain("shadow-sm");

    const badge = screen.getByTestId("default-badge");
    expect(badge.className).not.toContain("bg-primary");
    expect(badge.className).not.toContain("shadow");
  });
});
