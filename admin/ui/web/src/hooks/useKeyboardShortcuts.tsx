import { useEffect, useLayoutEffect, useRef, useState } from "react";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { Keyboard } from "lucide-react";

export interface KeyboardShortcut {
  key: string;
  ctrl?: boolean;
  shift?: boolean;
  alt?: boolean;
  action?: () => void;
  description: string;
  scope?: string;
}

interface UseKeyboardShortcutsOptions {
  enabled?: boolean;
  global?: boolean;
}

export const DEFAULT_ADMIN_SHORTCUTS: KeyboardShortcut[] = [
  {
    key: "k",
    ctrl: true,
    description: "Open command palette",
    scope: "Global",
  },
  {
    key: "/",
    description: "Focus search",
    scope: "Global",
  },
  {
    key: "?",
    description: "Show keyboard shortcuts",
    scope: "Global",
  },
  {
    key: "Escape",
    description: "Close dialog, inspector, or clear selection",
    scope: "Global",
  },
  {
    key: "j",
    description: "Focus next row",
    scope: "List pages",
  },
  {
    key: "k",
    description: "Focus previous row",
    scope: "List pages",
  },
  {
    key: "x",
    description: "Toggle row selection",
    scope: "List pages",
  },
  {
    key: "Enter",
    description: "Open focused record",
    scope: "List pages",
  },
  {
    key: "s",
    ctrl: true,
    description: "Save form",
    scope: "Record forms",
  },
];

function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  const tag = target.tagName;
  return (
    tag === "INPUT" ||
    tag === "TEXTAREA" ||
    tag === "SELECT" ||
    target.isContentEditable
  );
}

export function useKeyboardShortcuts(
  shortcuts: KeyboardShortcut[],
  options: UseKeyboardShortcutsOptions = {}
) {
  const { enabled = true, global = true } = options;
  const shortcutsRef = useRef(shortcuts);

  useEffect(() => {
    shortcutsRef.current = shortcuts;
  }, [shortcuts]);

  useEffect(() => {
    if (!enabled || !global) return;

    const handleKeyDown = (e: KeyboardEvent) => {
      // Plain (non-modifier) shortcuts don't fire while typing; Ctrl/Cmd
      // combos (save, search) still work from inside inputs.
      if (isEditableElement(e.target) && !e.ctrlKey && !e.metaKey) {
        return;
      }

      for (const shortcut of shortcutsRef.current) {
        if (!shortcut.action) continue;
        const ctrlMatch = shortcut.ctrl
          ? e.ctrlKey || e.metaKey
          : !e.ctrlKey && !e.metaKey;
        const shiftMatch = shortcut.shift ? e.shiftKey : !e.shiftKey;
        const altMatch = shortcut.alt ? e.altKey : !e.altKey;

        if (
          e.key.toLowerCase() === shortcut.key.toLowerCase() &&
          ctrlMatch &&
          shiftMatch &&
          altMatch
        ) {
          e.preventDefault();
          shortcut.action();
          return;
        }
      }
    };

    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [enabled, global]);
}

function formatShortcutKey(shortcut: KeyboardShortcut): string {
  const parts: string[] = [];
  if (shortcut.ctrl) parts.push("⌘/Ctrl");
  if (shortcut.alt) parts.push("Alt");
  if (shortcut.shift) parts.push("Shift");

  let displayKey = shortcut.key;
  if (displayKey === "Escape") {
    displayKey = "Esc";
  } else if (shortcut.ctrl || shortcut.alt || shortcut.shift) {
    displayKey = displayKey.toUpperCase();
  }
  parts.push(displayKey);
  return parts.join(" + ");
}

// Keyboard shortcut help dialog
export function ShortcutHelpDialog({
  open,
  onOpenChange,
  shortcuts = DEFAULT_ADMIN_SHORTCUTS,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  shortcuts?: KeyboardShortcut[];
}) {
  const grouped = new Map<string, KeyboardShortcut[]>();
  for (const shortcut of shortcuts) {
    const scope = shortcut.scope || "";
    const existing = grouped.get(scope) || [];
    existing.push(shortcut);
    grouped.set(scope, existing);
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="bg-surface-3 shadow-dialog sm:max-w-md">
        <DialogHeader>
          <div className="flex items-center gap-2">
            <Keyboard className="h-5 w-5 text-primary" aria-hidden />
            <DialogTitle className="text-lead text-foreground">
              Keyboard Shortcuts
            </DialogTitle>
          </div>
          <DialogDescription className="text-meta text-muted-foreground">
            Available keyboard commands across the admin console.
          </DialogDescription>
        </DialogHeader>

        <div className="max-h-[60vh] space-y-4 overflow-y-auto py-1">
          {Array.from(grouped.entries()).map(([scope, items]) => (
            <div key={scope || "default"} className="space-y-1">
              {scope && (
                <p className="text-micro uppercase tracking-[0.08em] text-subtle-foreground">
                  {scope}
                </p>
              )}
              <div className="divide-y divide-border-subtle">
                {items.map((shortcut, index) => (
                  <div
                    key={`${scope}-${shortcut.key}-${index}`}
                    className="flex items-center justify-between gap-4 py-2 text-body"
                  >
                    <span className="text-muted-foreground">
                      {shortcut.description}
                    </span>
                    <kbd className="shrink-0 rounded-sm border border-border bg-surface-sunken px-2 py-0.5 font-mono text-micro text-foreground">
                      {formatShortcutKey(shortcut)}
                    </kbd>
                  </div>
                ))}
              </div>
            </div>
          ))}
        </div>

        <div className="border-t border-border-subtle pt-2.5 text-center text-meta text-subtle-foreground">
          Press{" "}
          <kbd className="rounded-sm border border-border bg-surface-sunken px-1.5 py-0.5 font-mono text-micro text-foreground">
            ?
          </kbd>{" "}
          outside inputs to toggle this dialog
        </div>
      </DialogContent>
    </Dialog>
  );
}

function hasOpenModalDialog(): boolean {
  return (
    typeof document !== "undefined" &&
    document.querySelector('[role="dialog"], [role="alertdialog"]') !== null
  );
}

// Hook for showing keyboard shortcuts dialog
export function useShortcutHelp() {
  const [showHelp, setShowHelp] = useState(false);
  const showHelpRef = useRef(showHelp);

  useLayoutEffect(() => {
    showHelpRef.current = showHelp;
  }, [showHelp]);

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (!isEditableElement(e.target)) {
        const isQuestion =
          e.key === "?" && !e.ctrlKey && !e.metaKey && !e.altKey;
        const isModSlash =
          e.key === "/" && (e.ctrlKey || e.metaKey) && !e.altKey;
        if (isQuestion || isModSlash) {
          if (!showHelpRef.current && hasOpenModalDialog()) {
            return;
          }
          e.preventDefault();
          setShowHelp((prev) => !prev);
        }
      }

      if (e.key === "Escape") {
        setShowHelp(false);
      }
    };

    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, []);

  return { showHelp, setShowHelp };
}
