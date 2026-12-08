import { useEffect } from "react";
import { hasOpenModalDialog } from "@/lib/modal";

export interface UseListKeyboardOptions<T extends { id?: string | number }> {
  rows: T[];
  openId: string | null;
  selectedIds: (string | number)[];
  focusedIndex: number;
  setFocusedIndex: (next: number) => void;
  onOpen: (id: string | number, index: number) => void;
  onCloseInspector: () => void;
  onToggleSelect: (id: string | number) => void;
  onClearSelection: () => void;
  onFocusSearch: () => void;
  getRowElement?: (id: string | number) => HTMLElement | null;
  enabled?: boolean;
}

function escapeAttrValue(val: string): string {
  if (typeof CSS !== "undefined" && typeof CSS.escape === "function") {
    return CSS.escape(val);
  }
  return val.replace(/["\\]/g, "\\$&");
}

function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  const tag = target.tagName;
  if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return true;
  if (target.isContentEditable) return true;
  return Boolean(
    target.closest('[role="dialog"], [role="alertdialog"], [role="menu"], [role="listbox"]')
  );
}

function isInteractiveChild(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  if (target.tagName === "TR") return false;
  return Boolean(
    target.closest('button, a, input, select, textarea, [role="button"], [role="checkbox"]')
  );
}

/**
 * Keyboard navigation for the model list table:
 * - j / k move row focus
 * - x toggles selection on the focused row
 * - Enter opens the record inspector for the focused row
 * - Esc closes the inspector or clears selection
 * - / focuses the search input (when not typing in an input)
 */
export function useListKeyboard<T extends { id?: string | number }>({
  rows,
  openId,
  selectedIds,
  focusedIndex,
  setFocusedIndex,
  onOpen,
  onCloseInspector,
  onToggleSelect,
  onClearSelection,
  onFocusSearch,
  getRowElement,
  enabled = true,
}: UseListKeyboardOptions<T>) {
  useEffect(() => {
    if (!enabled) return;

    // Roving focus: j/k move real keyboard focus with the highlight so that a
    // row's own Enter handler and the "x"/Enter shortcuts act on the same row.
    // Focus stays put while it is inside a dialog so focus traps are kept.
    const moveFocusToRow = (index: number) => {
      const row = rows[index];
      if (!row || row.id === undefined) return;
      const el =
        getRowElement?.(row.id) ??
        (typeof document !== "undefined"
          ? document.querySelector<HTMLElement>(
              `tr[data-record-id="${escapeAttrValue(String(row.id))}"]`
            )
          : null);
      if (!el) return;
      const active = typeof document !== "undefined" ? document.activeElement : null;
      const inDialog =
        active instanceof HTMLElement &&
        active.closest('[role="dialog"], [role="alertdialog"]') !== null;
      if (!inDialog) {
        el.focus({ preventScroll: true });
      }
      el.scrollIntoView?.({ block: "nearest" });
    };

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.defaultPrevented || e.metaKey || e.ctrlKey || e.altKey) {
        return;
      }

      // Any open modal (palette, shortcut help, narrow inspector, confirm
      // dialogs) owns the keyboard, even when the event target is outside it.
      if (hasOpenModalDialog()) {
        return;
      }

      if (e.key === "Escape") {
        if (openId !== null) {
          e.preventDefault();
          onCloseInspector();
          return;
        }
        if (selectedIds.length > 0) {
          e.preventDefault();
          onClearSelection();
          return;
        }
        return;
      }

      if (isEditableElement(e.target)) {
        return;
      }

      if (e.key === "/") {
        e.preventDefault();
        onFocusSearch();
        return;
      }

      if (rows.length === 0) return;

      if (e.key === "j") {
        e.preventDefault();
        const next =
          focusedIndex < 0 ? 0 : Math.min(rows.length - 1, focusedIndex + 1);
        setFocusedIndex(next);
        moveFocusToRow(next);
        return;
      }

      if (e.key === "k") {
        e.preventDefault();
        const next = focusedIndex < 0 ? 0 : Math.max(0, focusedIndex - 1);
        setFocusedIndex(next);
        moveFocusToRow(next);
        return;
      }

      if (e.key === "x" && focusedIndex >= 0 && rows[focusedIndex]?.id !== undefined) {
        if (isInteractiveChild(e.target)) return;
        e.preventDefault();
        onToggleSelect(rows[focusedIndex].id);
        return;
      }

      if (e.key === "Enter" && focusedIndex >= 0 && rows[focusedIndex]?.id !== undefined) {
        if (isInteractiveChild(e.target)) return;
        e.preventDefault();
        onOpen(rows[focusedIndex].id, focusedIndex);
      }
    };

    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [
    enabled,
    rows,
    openId,
    selectedIds,
    focusedIndex,
    setFocusedIndex,
    onOpen,
    onCloseInspector,
    onToggleSelect,
    onClearSelection,
    onFocusSearch,
    getRowElement,
  ]);
}
