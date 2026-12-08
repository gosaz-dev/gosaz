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

  it("uses the semantic overlay token instead of a raw Tailwind color", () => {
    render(
      <Dialog open>
        <DialogContent data-testid="test-dialog">
          <DialogHeader>
            <DialogTitle>Test Dialog</DialogTitle>
            <DialogDescription>Dialog body</DialogDescription>
          </DialogHeader>
        </DialogContent>
      </Dialog>
    );

    const dialog = screen.getByTestId("test-dialog");
    const overlay = dialog.previousElementSibling as HTMLElement | null;
    expect(overlay).not.toBeNull();
    expect(overlay?.className).toContain("bg-foreground/35");
    expect(overlay?.className).not.toMatch(/bg-black\//);
  });
});
