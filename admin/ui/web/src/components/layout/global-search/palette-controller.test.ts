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

  it("ignores modified '/' (Ctrl+/, Cmd+/, Alt+/) when active or queueing", async () => {
    const controller = makeController(false);
    const unregister = registerPaletteController(controller);

    document.dispatchEvent(new KeyboardEvent("keydown", { key: "/", ctrlKey: true }));
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "/", metaKey: true }));
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "/", altKey: true }));
    expect(controller.open).not.toHaveBeenCalled();

    unregister();
    await Promise.resolve();

    document.dispatchEvent(new KeyboardEvent("keydown", { key: "/", ctrlKey: true }));
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "/", metaKey: true }));
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "/", altKey: true }));
    const next = makeController(false);
    const unregisterNext = registerPaletteController(next);
    expect(next.open).not.toHaveBeenCalled();
    unregisterNext();
  });

  it("does not open on Ctrl+K or '/' when another modal dialog or alertdialog is open, but still toggles closed when already open", () => {
    const controller = makeController(false);
    const unregister = registerPaletteController(controller);

    for (const role of ["dialog", "alertdialog"] as const) {
      const modal = document.createElement("div");
      modal.setAttribute("role", role);
      document.body.appendChild(modal);
      try {
        document.dispatchEvent(new KeyboardEvent("keydown", { key: "k", ctrlKey: true }));
        document.dispatchEvent(new KeyboardEvent("keydown", { key: "k", metaKey: true }));
        document.dispatchEvent(new KeyboardEvent("keydown", { key: "/" }));
        expect(controller.toggle).not.toHaveBeenCalled();
        expect(controller.open).not.toHaveBeenCalled();
      } finally {
        modal.remove();
      }
    }

    // When the palette itself is open (its own dialog is in the DOM), Ctrl+K still closes it.
    controller.open();
    const paletteDialog = document.createElement("div");
    paletteDialog.setAttribute("role", "dialog");
    document.body.appendChild(paletteDialog);
    try {
      document.dispatchEvent(new KeyboardEvent("keydown", { key: "k", ctrlKey: true }));
      expect(controller.toggle).toHaveBeenCalledTimes(1);
      expect(controller.isOpen()).toBe(false);
    } finally {
      paletteDialog.remove();
      unregister();
    }
  });
});
