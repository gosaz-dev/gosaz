import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { ConfirmationDialog } from "./confirmation-dialog";

function DialogHarness({
  onConfirm,
}: {
  onConfirm: () => void | Promise<unknown>;
}) {
  const [open, setOpen] = useState(true);
  return (
    <ConfirmationDialog
      open={open}
      onOpenChange={setOpen}
      testId="confirm-dialog"
      title="Delete record"
      description="This action cannot be undone."
      confirmLabel="Delete"
      variant="destructive"
      onConfirm={onConfirm}
    />
  );
}

describe("ConfirmationDialog", () => {
  it("stays open with disabled confirm button and 'Working…' while async onConfirm is pending, then closes on success", async () => {
    let resolveConfirm!: () => void;
    const onConfirm = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          resolveConfirm = resolve;
        })
    );

    render(<DialogHarness onConfirm={onConfirm} />);

    const confirmBtn = screen.getByTestId("confirm-dialog-confirm");
    fireEvent.click(confirmBtn);

    expect(onConfirm).toHaveBeenCalledTimes(1);
    expect(screen.getByTestId("confirm-dialog")).toBeInTheDocument();
    expect(confirmBtn).toBeDisabled();
    expect(confirmBtn).toHaveTextContent("Working…");
    expect(screen.getByTestId("confirm-dialog-cancel")).toBeDisabled();

    // Clicking again while pending does not re-trigger
    fireEvent.click(confirmBtn);
    expect(onConfirm).toHaveBeenCalledTimes(1);

    resolveConfirm();
    await waitFor(() => {
      expect(screen.queryByTestId("confirm-dialog")).not.toBeInTheDocument();
    });
  });

  it("stays open and displays a role='alert' error message when async onConfirm rejects", async () => {
    const onConfirm = vi.fn(() =>
      Promise.reject(new Error("Cannot delete referenced record"))
    );

    render(<DialogHarness onConfirm={onConfirm} />);

    fireEvent.click(screen.getByTestId("confirm-dialog-confirm"));

    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("Cannot delete referenced record");
    expect(screen.getByTestId("confirm-dialog")).toBeInTheDocument();
    expect(screen.getByTestId("confirm-dialog-confirm")).not.toBeDisabled();
    expect(screen.getByTestId("confirm-dialog-confirm")).toHaveTextContent("Delete");
  });
});
