import { describe, expect, it, vi } from "vitest";
import { registerPaletteController, type PaletteController } from "./palette-controller";

function makeController(initiallyOpen = false) {
  let open = initiallyOpen;
  const controller: PaletteController = {
    isOpen: () => open,
    open: vi.fn(() => {
      open = true;
    }),
    close: vi.fn(() => {
      open = false;
    }),
    toggle: vi.fn(() => {
      open = !open;
    }),
  };
  return controller;
}

describe("palette controller remounts", () => {
  it("carries an open palette over to the instance that replaces it", () => {
    const first = makeController(true);
    const unregister = registerPaletteController(first);
    unregister();

    const second = makeController();
    const unregisterSecond = registerPaletteController(second);
    expect(second.open).toHaveBeenCalledTimes(1);
    unregisterSecond();
  });

  it("does not reopen a palette that was closed before unmount", async () => {
    await Promise.resolve();
    const first = makeController(false);
    registerPaletteController(first)();

    const second = makeController();
    const unregister = registerPaletteController(second);
    expect(second.open).not.toHaveBeenCalled();
    unregister();
  });

  it("opens a palette whose shortcut arrived before it registered", async () => {
    registerPaletteController(makeController(false))();
    await Promise.resolve();
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "k", ctrlKey: true }));
    const next = makeController();
    const unregister = registerPaletteController(next);
    expect(next.open).toHaveBeenCalledTimes(1);
    unregister();
  });

  it("does not reopen after a later, unrelated mount", async () => {
    registerPaletteController(makeController(true))();
    await Promise.resolve();
    const later = makeController();
    const unregister = registerPaletteController(later);
    expect(later.open).not.toHaveBeenCalled();
    unregister();
  });
});
