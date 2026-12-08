import { describe, expect, it, vi } from "vitest";
import { render, screen, renderHook, act } from "@testing-library/react";
import {
  ShortcutHelpDialog,
  useShortcutHelp,
  DEFAULT_ADMIN_SHORTCUTS,
} from "./useKeyboardShortcuts";

describe("useShortcutHelp", () => {
  it("opens help dialog when ? is pressed outside input and closes on Escape", () => {
    const { result } = renderHook(() => useShortcutHelp());

    expect(result.current.showHelp).toBe(false);

    act(() => {
      window.dispatchEvent(new KeyboardEvent("keydown", { key: "?" }));
    });

    expect(result.current.showHelp).toBe(true);

    act(() => {
      window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
    });

    expect(result.current.showHelp).toBe(false);
  });

  it("does not open help dialog when typing ? inside an input, textarea, or select", () => {
    const { result } = renderHook(() => useShortcutHelp());

    for (const tag of ["input", "textarea", "select"] as const) {
      const el = document.createElement(tag);
      document.body.appendChild(el);
      try {
        act(() => {
          el.dispatchEvent(
            new KeyboardEvent("keydown", { key: "?", bubbles: true })
          );
        });
        expect(result.current.showHelp).toBe(false);
      } finally {
        el.remove();
      }
    }
  });

  it("does not open help dialog on ? or Ctrl+/ when another dialog or alertdialog is open", () => {
    const { result } = renderHook(() => useShortcutHelp());

    for (const role of ["dialog", "alertdialog"] as const) {
      const modal = document.createElement("div");
      modal.setAttribute("role", role);
      document.body.appendChild(modal);
      try {
        act(() => {
          window.dispatchEvent(new KeyboardEvent("keydown", { key: "?" }));
        });
        expect(result.current.showHelp).toBe(false);

        act(() => {
          window.dispatchEvent(
            new KeyboardEvent("keydown", { key: "/", ctrlKey: true })
          );
        });
        expect(result.current.showHelp).toBe(false);
      } finally {
        modal.remove();
      }
    }
  });

  it("still toggles closed with ? when the help dialog itself is open", () => {
    function Harness() {
      const { showHelp, setShowHelp } = useShortcutHelp();
      return <ShortcutHelpDialog open={showHelp} onOpenChange={setShowHelp} />;
    }

    render(<Harness />);
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    act(() => {
      window.dispatchEvent(new KeyboardEvent("keydown", { key: "?" }));
    });
    expect(screen.getByRole("dialog", { name: /Keyboard Shortcuts/i })).toBeInTheDocument();

    act(() => {
      window.dispatchEvent(new KeyboardEvent("keydown", { key: "?" }));
    });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });
});

describe("ShortcutHelpDialog", () => {
  it("lists only verified working shortcuts and omits dead global shortcuts", () => {
    const onOpenChange = vi.fn();
    render(
      <ShortcutHelpDialog
        open={true}
        onOpenChange={onOpenChange}
        shortcuts={DEFAULT_ADMIN_SHORTCUTS}
      />
    );

    expect(screen.getByText("Keyboard Shortcuts")).toBeInTheDocument();

    // Dead shortcuts that had no active handler must not be advertised.
    expect(screen.queryByText(/Go to Dashboard/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/Create New Record/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/⌘\/Ctrl \+ H/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/Shift \+ N/i)).not.toBeInTheDocument();

    // Real working shortcuts across global, list, and record pages.
    expect(screen.getByText("Open command palette")).toBeInTheDocument();
    expect(screen.getByText("⌘/Ctrl + K")).toBeInTheDocument();
    expect(screen.getByText("Show keyboard shortcuts")).toBeInTheDocument();
    expect(screen.getByText("Focus next row")).toBeInTheDocument();
    expect(screen.getByText("Focus previous row")).toBeInTheDocument();
    expect(screen.getByText("Toggle row selection")).toBeInTheDocument();
    expect(screen.getByText("Open focused record")).toBeInTheDocument();
    expect(screen.getByText("Save form")).toBeInTheDocument();
    expect(screen.getByText("⌘/Ctrl + S")).toBeInTheDocument();
  });
});
