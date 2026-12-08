import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import StyleGuidePage from "./StyleGuidePage";

describe("StyleGuidePage (D-26)", () => {
  it("renders exactly one h1, associates the Email label with its input, and follows Instrument tokens", () => {
    const { container } = render(<StyleGuidePage />);

    const h1s = screen.getAllByRole("heading", { level: 1 });
    expect(h1s).toHaveLength(1);
    expect(h1s[0]).toHaveTextContent("Style Guide");

    // Email label is programmatically associated with its input
    const emailInput = screen.getByLabelText("Email");
    expect(emailInput).toHaveAttribute("type", "email");

    // No decorative shadow-sm or arbitrary w-[100px]
    expect(container.innerHTML).not.toContain("shadow-sm");
    expect(container.innerHTML).not.toContain("w-[100px]");

    // Currency amounts use mono tabular-nums
    const amount = screen.getByText("$250.00");
    expect(amount.className).toContain("font-mono");
    expect(amount.className).toContain("tabular-nums");
  });
});
