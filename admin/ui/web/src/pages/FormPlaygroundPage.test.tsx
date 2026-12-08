import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";

vi.mock("../components/layout/AdminLayout", () => ({
  default: ({ children }: { children: React.ReactNode }) => (
    <div data-testid="layout">{children}</div>
  ),
}));

import FormPlaygroundPage from "./FormPlaygroundPage";

describe("FormPlaygroundPage (R11)", () => {
  it("associates all labels with controls, gives Switch an accessible name, and toggles controlled Checkbox", () => {
    render(<FormPlaygroundPage />);

    expect(screen.getByRole("heading", { level: 1, name: "Form Playground" })).toBeInTheDocument();

    // Associated labels via htmlFor/id
    expect(screen.getByLabelText("Title")).toBeInTheDocument();
    expect(screen.getByLabelText("Email")).toBeInTheDocument();
    expect(screen.getByLabelText("Status")).toBeInTheDocument();
    expect(screen.getByLabelText("Schedule time")).toBeInTheDocument();
    expect(screen.getByLabelText("Date & time")).toBeInTheDocument();
    expect(screen.getByLabelText("Accent color")).toBeInTheDocument();
    expect(screen.getByLabelText("Budget")).toBeInTheDocument();
    expect(screen.getByLabelText("Notes")).toBeInTheDocument();

    // Switch has an accessible name
    const autoPublishSwitch = screen.getByRole("switch", {
      name: /Auto-publish/i,
    });
    expect(autoPublishSwitch).toHaveAttribute("aria-checked", "true");
    fireEvent.click(autoPublishSwitch);
    expect(autoPublishSwitch).toHaveAttribute("aria-checked", "false");

    // Controlled checkbox toggles cleanly via onCheckedChange
    const checkbox = screen.getByRole("checkbox", {
      name: /Enable notifications/i,
    }) as HTMLInputElement;
    expect(checkbox.checked).toBe(true);
    fireEvent.click(checkbox);
    expect(checkbox.checked).toBe(false);
  });
});
