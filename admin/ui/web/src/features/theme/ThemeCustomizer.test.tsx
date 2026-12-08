import { afterEach, describe, expect, it } from "vitest";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { ThemeCustomizer } from "./ThemeCustomizer";
import { useThemeStore } from "@/store/themeStore";

describe("ThemeCustomizer", () => {
  afterEach(() => {
    act(() => useThemeStore.getState().resetTheme());
  });

  it("portals the dialog to document.body outside a sticky header stacking context", () => {
    render(
      <header data-testid="sticky-header" className="sticky z-20">
        <ThemeCustomizer />
      </header>
    );

    const header = screen.getByTestId("sticky-header");
    const trigger = screen.getByTestId("theme-settings-trigger");
    fireEvent.click(trigger);

    const dialog = screen.getByRole("dialog", { name: /theme settings/i });
    expect(dialog).toBeInTheDocument();
    // Must escape the header stacking context via a portal
    expect(header.contains(dialog)).toBe(false);
    expect(document.body.contains(dialog)).toBe(true);
  });

  it("closes on Escape and does not rely on clickable div backdrops", () => {
    render(<ThemeCustomizer />);

    const trigger = screen.getByTestId("theme-settings-trigger");
    fireEvent.click(trigger);

    const dialog = screen.getByTestId("theme-settings");
    expect(dialog).toBeInTheDocument();

    // No clickable divs inside the dialog
    const clickableDivs = dialog.querySelectorAll("div[onclick], div[role='button']");
    expect(clickableDivs).toHaveLength(0);

    fireEvent.keyDown(dialog, { key: "Escape" });
    expect(screen.queryByTestId("theme-settings")).not.toBeInTheDocument();
  });
});
