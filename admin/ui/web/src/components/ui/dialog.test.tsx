import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "./dialog";

describe("DialogContent (R11)", () => {
  it("constrains width to fit 375px viewports and enables internal scrolling", () => {
    render(
      <Dialog open>
        <DialogContent data-testid="test-dialog">
          <DialogHeader>
            <DialogTitle>Test Dialog</DialogTitle>
            <DialogDescription>Dialog body</DialogDescription>
          </DialogHeader>
          <p>Content</p>
        </DialogContent>
      </Dialog>
    );

    const dialog = screen.getByTestId("test-dialog");
    expect(dialog.className).toContain("calc(100vw-2rem)");
    expect(dialog.className).toContain("overflow-y-auto");
  });
});
