import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import type { Metadata } from "../../api/types";
import { ListHeader } from "./ListHeader";

const META: Metadata = {
  name: "inventory_adjustments",
  verbose_name: "Inventory Adjustment",
  verbose_name_plural: "Inventory Adjustments",
  list_display: ["id"],
  fields: [],
  permissions: { add: true, change: true, delete: true, view: true },
  actions: [],
  filters: [],
  pagination: { page_size: 20, max_page_size: 100 },
};

describe("ListHeader", () => {
  it("wraps title and actions cleanly on narrow mobile viewports without squeezing the title", () => {
    const { container } = render(
      <ListHeader
        metadata={META}
        totalCount={42}
        exporting={false}
        onExport={vi.fn()}
        onCreate={vi.fn()}
        ListTitle="div"
        ActionHeader="div"
      />
    );

    const header = container.querySelector("header")!;
    expect(header.className).toContain("flex-col");
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent(
      "Inventory Adjustments"
    );

    const exportBtn = screen.getByTestId("export-select");
    const createBtn = screen.getByTestId("create-button");
    const actionsWrapper = exportBtn.parentElement!;
    expect(actionsWrapper.className).toContain("flex-wrap");
    expect(actionsWrapper.className).toContain("w-full");
    expect(createBtn).toBeInTheDocument();
  });
});
