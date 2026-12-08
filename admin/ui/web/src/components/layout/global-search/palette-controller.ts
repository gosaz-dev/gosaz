export interface PaletteController {
  isOpen: () => boolean;
  open: () => void;
  close: () => void;
  toggle: () => void;
}

const activeControllers = new Set<PaletteController>();
let keyListenerAttached = false;
let pendingOpen = false;
let lastUnmountedAt = 0;
// Set when an open palette unmounts; only honoured by a palette that mounts
// in the same commit (a remount), then cleared in a microtask.
let carryOpen = false;

export function isMacPlatform(): boolean {
  if (typeof navigator === "undefined") return false;
  const platform =
    (navigator as Navigator & { userAgentData?: { platform?: string } })
      .userAgentData?.platform ||
    navigator.platform ||
    "";
  return (
    /mac|iphone|ipad|ipod/i.test(platform) ||
    /mac os x|macintosh/i.test(navigator.userAgent || "")
  );
}

function isEditableTarget(target: EventTarget | null): boolean {
  return (
    target instanceof HTMLInputElement ||
    target instanceof HTMLTextAreaElement ||
    target instanceof HTMLSelectElement ||
    Boolean((target as HTMLElement | null)?.isContentEditable)
  );
}

function hasListSearchInput(): boolean {
  return (
    typeof document !== "undefined" &&
    Boolean(document.getElementById("list-search"))
  );
}

function hasOpenModalDialog(): boolean {
  return (
    typeof document !== "undefined" &&
    document.querySelector('[role="dialog"], [role="alertdialog"]') !== null
  );
}

function handleDocumentKeyDown(e: KeyboardEvent) {
  const controller = Array.from(activeControllers).pop();
  if (!controller) {
    if (e.key === "Escape") {
      pendingOpen = false;
      return;
    }
    const isToggle = e.key.toLowerCase() === "k" && (e.metaKey || e.ctrlKey);
    const isSlash =
      e.key === "/" &&
      !e.ctrlKey &&
      !e.metaKey &&
      !e.altKey &&
      !isEditableTarget(e.target) &&
      !hasListSearchInput();
    if (
      (isToggle || isSlash) &&
      !hasOpenModalDialog() &&
      typeof window !== "undefined" &&
      !window.location.pathname.endsWith("/login") &&
      lastUnmountedAt > 0 &&
      Date.now() - lastUnmountedAt < 5000
    ) {
      e.preventDefault();
      pendingOpen = true;
    }
    return;
  }

  const isOpen = controller.isOpen();
  if (e.key === "Escape" && isOpen) {
    e.preventDefault();
    controller.close();
    return;
  }
  if (e.key.toLowerCase() === "k" && (e.metaKey || e.ctrlKey)) {
    if (!isOpen && hasOpenModalDialog()) {
      return;
    }
    e.preventDefault();
    controller.toggle();
    return;
  }
  if (
    e.key === "/" &&
    !e.ctrlKey &&
    !e.metaKey &&
    !e.altKey &&
    !isOpen &&
    !isEditableTarget(e.target) &&
    !hasListSearchInput() &&
    !hasOpenModalDialog()
  ) {
    e.preventDefault();
    controller.open();
  }
}

export function consumePendingOpen(): boolean {
  const value = pendingOpen;
  pendingOpen = false;
  return value;
}

export function clearPendingOpen(): void {
  pendingOpen = false;
}

export function registerPaletteController(
  controller: PaletteController
): () => void {
  // Carry over a palette that was open while the layout remounted (e.g. a
  // page swapping its loading shell for the loaded one), and a shortcut
  // pressed after this instance rendered but before it registered (router
  // transitions render first and commit later).
  const carryOver = carryOpen || pendingOpen;
  carryOpen = false;
  pendingOpen = false;
  if (!keyListenerAttached && typeof document !== "undefined") {
    document.addEventListener("keydown", handleDocumentKeyDown);
    keyListenerAttached = true;
  }
  activeControllers.add(controller);
  if (carryOver && !controller.isOpen()) controller.open();

  return () => {
    const wasOpen = controller.isOpen();
    activeControllers.delete(controller);
    if (activeControllers.size === 0) {
      lastUnmountedAt = Date.now();
      if (wasOpen) {
        carryOpen = true;
        queueMicrotask(() => {
          carryOpen = false;
        });
      }
    }
  };
}
