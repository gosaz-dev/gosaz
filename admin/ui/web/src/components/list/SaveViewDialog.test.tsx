import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { SaveViewDialog } from "./SaveViewDialog";

describe("SaveViewDialog", () => {
  it("does not submit on Enter when pending or when name is blank", () => {
    const onConfirm = vi.fn();
    const { rerender } = render(
      <SaveViewDialog
        open
        onOpenChange={vi.fn()}
        name="Active"
        onNameChange={vi.fn()}
        onConfirm={onConfirm}
        pending={true}
      />
    );

    fireEvent.keyDown(screen.getByTestId("save-view-name"), { key: "Enter" });
    expect(onConfirm).not.toHaveBeenCalled();

    rerender(
      <SaveViewDialog
        open
        onOpenChange={vi.fn()}
        name="   "
        onNameChange={vi.fn()}
        onConfirm={onConfirm}
        pending={false}
      />
    );

    fireEvent.keyDown(screen.getByTestId("save-view-name"), { key: "Enter" });
    expect(onConfirm).not.toHaveBeenCalled();

    rerender(
      <SaveViewDialog
        open
        onOpenChange={vi.fn()}
        name="Active"
        onNameChange={vi.fn()}
        onConfirm={onConfirm}
        pending={false}
      />
    );

    fireEvent.keyDown(screen.getByTestId("save-view-name"), { key: "Enter" });
    expect(onConfirm).toHaveBeenCalledTimes(1);
  });
});
