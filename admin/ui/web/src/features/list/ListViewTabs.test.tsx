import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ListViewTabs } from "./ListViewTabs";

const VIEWS = [
  {
    id: "v1",
    name: "Active products",
    search: "",
    filters: { active: "true" },
    ordering: [],
    display: [],
    created_at: "",
    updated_at: "",
  },
  {
    id: "v2",
    name: "Archived",
    search: "",
    filters: { active: "false" },
    ordering: [],
    display: [],
    created_at: "",
    updated_at: "",
  },
];

describe("ListViewTabs", () => {
  it("requires confirmation before deleting a saved view", async () => {
    const user = userEvent.setup();
    const onDeleteView = vi.fn().mockResolvedValue(undefined);

    render(
      <ListViewTabs
        savedViews={VIEWS}
        selectedSavedView="v1"
        totalCount={10}
        onSelectView={vi.fn()}
        onOpenSaveView={vi.fn()}
        onDeleteView={onDeleteView}
      />
    );

    await user.click(screen.getByTestId("view-tab-menu-v1"));
    await user.click(screen.getByTestId("delete-view-v1"));

    // Must not delete immediately; confirmation dialog must open first
    expect(onDeleteView).not.toHaveBeenCalled();
    const dialog = screen.getByTestId("delete-view-dialog");
    expect(dialog).toBeInTheDocument();
    expect(dialog).toHaveTextContent("Active products");

    fireEvent.click(screen.getByTestId("delete-view-dialog-confirm"));
    await waitFor(() => {
      expect(onDeleteView).toHaveBeenCalledExactlyOnceWith("v1");
    });
  });

  it("owns only role='tab' elements inside role='tablist' and keeps view menu and Save view outside", () => {
    render(
      <ListViewTabs
        savedViews={VIEWS}
        selectedSavedView="v1"
        totalCount={10}
        onSelectView={vi.fn()}
        onOpenSaveView={vi.fn()}
        onDeleteView={vi.fn()}
      />
    );

    const tablist = screen.getByRole("tablist", { name: "Saved views" });
    const tabs = within(tablist).getAllByRole("tab");
    expect(tabs).toHaveLength(3);

    // Every direct child of tablist must be a tab (no unwrapped divs or non-tab buttons)
    for (const child of Array.from(tablist.children)) {
      expect(child).toHaveAttribute("role", "tab");
    }

    // No non-tab interactive controls inside tablist
    const buttonsInTablist = Array.from(tablist.querySelectorAll("button"));
    expect(buttonsInTablist).toHaveLength(3);
    for (const btn of buttonsInTablist) {
      expect(btn).toHaveAttribute("role", "tab");
    }

    const saveViewBtn = screen.getByTestId("save-view-button");
    expect(saveViewBtn).toBeInTheDocument();
    expect(tablist).not.toContainElement(saveViewBtn);

    const viewMenuBtn = screen.getByTestId("view-tab-menu-v1");
    expect(viewMenuBtn).toBeInTheDocument();
    expect(tablist).not.toContainElement(viewMenuBtn);
  });
});
