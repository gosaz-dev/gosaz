import { useState } from "react";
import { describe, expect, it } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { DateInput } from "./date-input";

function DateHarness({
  type,
  initialValue = "",
}: {
  type: "date" | "datetime-local";
  initialValue?: string;
}) {
  const [val, setVal] = useState(initialValue);
  return (
    <div>
      <label htmlFor="expires_at">Expires At</label>
      <DateInput id="expires_at" type={type} value={val} onValueChange={setVal} />
      <output data-testid="value">{val}</output>
    </div>
  );
}

describe("DateInput", () => {
  it("opens a custom calendar popover on click and updates the date value", () => {
    render(<DateHarness type="date" initialValue="2026-12-20" />);

    const trigger = screen.getByTestId("expires_at-calendar-trigger");
    fireEvent.click(trigger);

    const dialog = screen.getByRole("dialog", { name: "Choose date" });
    expect(dialog).toBeInTheDocument();
    expect(dialog).toHaveAttribute("data-date-popover", "true");

    fireEvent.click(screen.getByRole("button", { name: "December 25th, 2026" }));
    expect(screen.getByTestId("value")).toHaveTextContent("2026-12-25");
    expect(screen.queryByRole("dialog", { name: "Choose date" })).not.toBeInTheDocument();
  });

  it("supports datetime-local calendar day picking and time controls", () => {
    render(<DateHarness type="datetime-local" initialValue="2026-12-20T11:16:06" />);

    fireEvent.click(screen.getByTestId("expires_at-calendar-trigger"));
    expect(screen.getByRole("dialog", { name: "Choose date" })).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "December 22nd, 2026" }));
    expect(screen.getByTestId("value")).toHaveTextContent("2026-12-22T11:16:06");

    fireEvent.change(screen.getByLabelText("Hours"), { target: { value: "14" } });
    expect(screen.getByTestId("value")).toHaveTextContent("2026-12-22T14:16:06");

    fireEvent.click(screen.getByRole("button", { name: "Done" }));
    expect(screen.queryByRole("dialog", { name: "Choose date" })).not.toBeInTheDocument();
  });
});
