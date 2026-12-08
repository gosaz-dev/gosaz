import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { BulkBar } from "./BulkBar";

describe("BulkBar", () => {
  it("does not render when nothing is selected", () => {
    const { container } = render(
      <BulkBar
        selectedIds={[]}
        onClear={vi.fn()}
        actions={[{ name: "publish", label: "Publish" }]}
        permissions={{ add: true, change: true, delete: true, view: true }}
        onActionClick={vi.fn()}
        actionLoading={false}
        onBulkDelete={vi.fn()}
        bulkDeletePending={false}
      />
    );
    expect(container).toBeEmptyDOMElement();
  });

  it("shows selected count, clear, actions, and delete trigger", () => {
    const onClear = vi.fn();
    const onActionClick = vi.fn();
    const onBulkDelete = vi.fn();
    const action = { name: "publish", label: "Publish", dangerous: true };

    render(
      <BulkBar
        selectedIds={[1, 2, 3]}
        onClear={onClear}
        actions={[action]}
        permissions={{ add: true, change: true, delete: true, view: true }}
        onActionClick={onActionClick}
        actionLoading={false}
        onBulkDelete={onBulkDelete}
        bulkDeletePending={false}
      />
    );

    expect(screen.getByRole("toolbar", { name: "Bulk actions" })).toBeInTheDocument();
    expect(screen.getByText("3 selected")).toBeInTheDocument();

    fireEvent.click(screen.getByTestId("bulk-action-publish"));
    expect(onActionClick).toHaveBeenCalledWith(action);

    fireEvent.click(screen.getByTestId("bulk-delete-button"));
    expect(onBulkDelete).toHaveBeenCalledOnce();

    fireEvent.click(screen.getByTestId("bulk-cancel"));
    expect(onClear).toHaveBeenCalledOnce();
  });

  it("hides bulk delete and bulk actions when the user lacks required permissions", () => {
    render(
      <BulkBar
        selectedIds={[1, 2]}
        onClear={vi.fn()}
        actions={[
          { name: "publish", label: "Publish" },
          { name: "purge", label: "Purge", permissions: ["delete"] },
          { name: "duplicate", label: "Duplicate", permissions: ["add"] },
        ]}
        permissions={{ add: false, change: false, delete: false, view: true }}
        onActionClick={vi.fn()}
        actionLoading={false}
        onBulkDelete={vi.fn()}
        bulkDeletePending={false}
      />
    );

    expect(screen.queryByTestId("bulk-delete-button")).not.toBeInTheDocument();
    expect(screen.queryByTestId("bulk-action-publish")).not.toBeInTheDocument();
    expect(screen.queryByTestId("bulk-action-purge")).not.toBeInTheDocument();
    expect(screen.queryByTestId("bulk-action-duplicate")).not.toBeInTheDocument();
  });

  it("shows only actions whose required permissions are granted", () => {
    render(
      <BulkBar
        selectedIds={[1]}
        onClear={vi.fn()}
        actions={[
          { name: "publish", label: "Publish" },
          { name: "purge", label: "Purge", permissions: ["delete"] },
          { name: "clone", label: "Clone", permissions: ["products.add"] },
        ]}
        permissions={{ add: true, change: true, delete: false, view: true }}
        onActionClick={vi.fn()}
        actionLoading={false}
        onBulkDelete={vi.fn()}
        bulkDeletePending={false}
      />
    );

    expect(screen.getByTestId("bulk-action-publish")).toBeInTheDocument();
    expect(screen.getByTestId("bulk-action-clone")).toBeInTheDocument();
    expect(screen.queryByTestId("bulk-action-purge")).not.toBeInTheDocument();
    expect(screen.queryByTestId("bulk-delete-button")).not.toBeInTheDocument();
  });
});
