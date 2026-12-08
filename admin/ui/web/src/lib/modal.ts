const MODAL_SELECTOR = '[role="dialog"], [role="alertdialog"]';

/**
 * Reports whether any modal dialog (Radix Dialog, AlertDialog, the command
 * palette) is open. Page-level keyboard shortcuts stay inactive while one is.
 */
export function hasOpenModalDialog(): boolean {
  return (
    typeof document !== "undefined" &&
    document.querySelector(MODAL_SELECTOR) !== null
  );
}
