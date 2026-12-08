import React from "react";
import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { SDUIRoot, defaultRegistry } from "./DynamicRenderer";

vi.mock("../../api/client", () => ({
  default: {
    executeAction: vi.fn().mockResolvedValue({ message: "Done" }),
  },
}));

describe("DynamicRenderer (SDUI)", () => {
  it("D-01: maps grid columns, col_span, row_span, and gap to static responsive Tailwind classes and ignores arbitrary server class strings", () => {
    const { container } = render(
      <SDUIRoot
        component={{
          type: "grid",
          props: { columns: 12, gap: 4 },
          children: [
            {
              type: "card",
              props: { title: "Welcome" },
              layout: {
                col_span: 12,
                row_span: 2,
                padding: "p-4",
                margin: "evil-arbitrary-[calc(100vw)]",
                class_name: "injected-server-class",
              },
              children: [
                { type: "text", props: { content: "Hello operator" } },
              ],
            },
          ],
        }}
      />
    );

    // SDGrid must NOT set inline gridTemplateColumns and must collapse to 1 col below md
    const gridEl = container.querySelector(".grid") as HTMLElement | null;
    expect(gridEl).toBeInTheDocument();
    expect(gridEl?.style.gridTemplateColumns).toBe("");
    expect(gridEl?.className).toContain("grid-cols-1");
    expect(gridEl?.className).toContain("md:grid-cols-12");
    expect(gridEl?.className).toContain("gap-4");

    // Child wrapper must use responsive static span classes and only mapped layout tokens
    const cardWrapper = screen.getByText("Welcome").closest(".col-span-full");
    expect(cardWrapper).toBeInTheDocument();
    expect(cardWrapper?.className).toContain("md:col-span-12");
    expect(cardWrapper?.className).toContain("md:row-span-2");
    expect(cardWrapper?.className).toContain("p-4");
    expect(cardWrapper?.className).not.toContain("evil-arbitrary");
    expect(cardWrapper?.className).not.toContain("injected-server-class");
  });

  it("D-02: isolates crashing SDUI nodes inside an inline error boundary instead of crashing siblings", () => {
    const consoleErrorSpy = vi
      .spyOn(console, "error")
      .mockImplementation(() => {});

    const ExplodingComponent = () => {
      throw new Error("Malformed payload");
    };

    render(
      <SDUIRoot
        registry={{
          ...defaultRegistry,
          exploding: ExplodingComponent,
        }}
        component={{
          type: "grid",
          props: { columns: 2 },
          children: [
            { type: "exploding", id: "bad-node" },
            { type: "text", id: "good-node", props: { content: "Still alive" } },
          ],
        }}
      />
    );

    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(screen.getByText(/Malformed payload/)).toBeInTheDocument();
    expect(screen.getByText("Still alive")).toBeInTheDocument();

    consoleErrorSpy.mockRestore();
  });

  it("D-16: SDPage renders h2 without page transition animation, SDStats uses tabular mono, and SDButton wires href or disables unconfigured actions", () => {
    const consoleLogSpy = vi.spyOn(console, "log").mockImplementation(() => {});

    const { container } = render(
      <SDUIRoot
        component={{
          type: "page",
          props: { title: "Overview section" },
          children: [
            {
              type: "stats",
              props: { label: "Revenue", value: "$12,400", change: "+14%" },
            },
            {
              type: "button",
              props: { label: "Go to orders", action: "/orders" },
            },
            {
              type: "button",
              props: { label: "Unwired button", action: "unknown_noop" },
            },
          ],
        }}
      />
    );

    // No h1 emitted by SDPage (avoids duplicate h1 inside DashboardPage)
    expect(screen.queryByRole("heading", { level: 1 })).not.toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 2, name: "Overview section" })
    ).toBeInTheDocument();
    // No forbidden page transition animation
    expect(container.innerHTML).not.toContain("animate-in");
    expect(container.innerHTML).not.toContain("duration-500");

    // SDStats numeric value uses mono tabular-nums
    const statValue = screen.getByText("$12,400");
    expect(statValue.className).toContain("font-mono");
    expect(statValue.className).toContain("tabular-nums");

    // SDButton with safe path renders a real link
    const linkBtn = screen.getByRole("link", { name: "Go to orders" });
    expect(linkBtn).toHaveAttribute("href", "/admin/orders");

    // SDButton with unconfigured action is disabled and never logs to console
    const disabledBtn = screen.getByRole("button", { name: "Unwired button" });
    expect(disabledBtn).toBeDisabled();
    fireEvent.click(disabledBtn);
    expect(consoleLogSpy).not.toHaveBeenCalled();

    consoleLogSpy.mockRestore();
  });
});
