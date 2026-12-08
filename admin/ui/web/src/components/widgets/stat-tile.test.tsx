import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { StatTile } from "./stat-tile";

describe("StatTile (D-20)", () => {
  it("announces increase/decrease/no change in sr-only text with signed mono tabular percentage", () => {
    const { rerender } = render(
      <StatTile label="Orders" value="1,240" delta={15} />
    );

    expect(screen.getByText("increase")).toHaveClass("sr-only");
    const posValue = screen.getByText("+15%");
    expect(posValue.className).toContain("font-mono");
    expect(posValue.className).toContain("tabular-nums");

    rerender(<StatTile label="Orders" value="1,240" delta={-8} />);
    expect(screen.getByText("decrease")).toHaveClass("sr-only");
    expect(screen.getByText("-8%")).toBeInTheDocument();

    rerender(<StatTile label="Orders" value="1,240" delta={0} />);
    expect(screen.getByText("no change")).toHaveClass("sr-only");
    expect(screen.getByText("0%")).toBeInTheDocument();
  });
});
