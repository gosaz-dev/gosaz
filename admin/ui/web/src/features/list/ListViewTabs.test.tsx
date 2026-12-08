import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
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
});
