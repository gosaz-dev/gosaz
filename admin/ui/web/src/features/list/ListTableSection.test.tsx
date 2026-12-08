import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import type { useNavigate } from "@tanstack/react-router";
import type { Metadata } from "../../api/types";
import { ListTableSection } from "./ListTableSection";
import { useListKeyboard } from "./useListKeyboard";

vi.mock("@tanstack/react-router", () => ({
  Link: ({ children, to, params, onClick, className }: any) => (
    <a
      href={to.replace("$model", params?.model).replace("$id", params?.id)}
      onClick={onClick}
      className={className}
    >
      {children}
    </a>
  ),
}));

const BASE_METADATA: Metadata = {
  name: "products",
  verbose_name: "Product",
  verbose_name_plural: "Products",
  list_display: ["id", "title"],
  fields: [
    { name: "id", label: "ID", type: "Int64", widget: "number", required: true, read_only: true },
    { name: "title", label: "Title", type: "String", widget: "text", required: true, read_only: false },
  ],
  permissions: { add: false, change: false, delete: false, view: true },
  actions: [],
  filters: [],
  pagination: { page_size: 20, max_page_size: 100 },
};

function renderSection(overrides: Partial<React.ComponentProps<typeof ListTableSection>> = {}) {
  const navigate = vi.fn() as unknown as ReturnType<typeof useNavigate>;
  const metadata = overrides.metadata ?? BASE_METADATA;
  const fieldsByName = new Map(metadata.fields.map((f) => [f.name, f]));
  const result = render(
    <ListTableSection
      modelName="products"
      metadata={metadata}
      objects={[
        { id: 1, title: "Laptop" },
        { id: 2, title: "Mouse" },
      ]}
      displayFields={["id", "title"]}
      fieldsByName={fieldsByName}
      relationByField={new Map()}
      selectedIds={[]}
      openId={null}
      focusedIndex={-1}
      sortField={null}
      sortDir={null}
      page={1}
      totalPages={1}
      totalCount={2}
      effectivePageSize={20}
      pageSizeOptions={[10, 20]}
      hasActiveSearchOrFilters={false}
      ListItem="tr"
      navigate={navigate}
      registerRowRef={vi.fn()}
      onSelectAll={vi.fn()}
      onToggleSelect={vi.fn()}
      onToggleSort={vi.fn()}
      onOpenInspector={vi.fn()}
      onDelete={vi.fn()}
      deletePending={false}
      onClearFilters={vi.fn()}
      onCreate={vi.fn()}
      onPageSizeChange={vi.fn()}
      onPrev={vi.fn()}
      onNext={vi.fn()}
      {...overrides}
    />
  );
  return { ...result, navigate };
}

describe("ListTableSection", () => {
  it("routes record links and Ctrl/Cmd-click to /$model/$id/view for read-only users", () => {
    const { navigate } = renderSection();

    const link = screen.getByRole("link", { name: "1" });
    expect(link).toHaveAttribute("href", "/products/1/view");

    const row = screen.getByText("Laptop").closest("tr")!;
    fireEvent.click(row, { ctrlKey: true });
    expect(navigate).toHaveBeenCalledWith({
      to: "/$model/$id/view",
      params: { model: "products", id: "1" },
    });
  });

  it("matches selectedIds across string and number types", () => {
    renderSection({ selectedIds: ["1"] });
    expect(screen.getByTestId("select-1")).toBeChecked();
    expect(screen.getByTestId("select-2")).not.toBeChecked();
  });

  it("does not put aria-selected on tr in a non-grid table and provides roving tabIndex", () => {
    renderSection({ focusedIndex: -1 });
    const rows = screen.getAllByRole("row").slice(1);
    expect(rows[0]).not.toHaveAttribute("aria-selected");
    expect(rows[0]).toHaveAttribute("tabindex", "0");
    expect(rows[1]).toHaveAttribute("tabindex", "-1");
  });

  it("uses a single outer scroll container without nested overflow-auto and opaque sticky cell backgrounds", () => {
    const { container } = renderSection({ selectedIds: [1] });
    const table = container.querySelector("table")!;
    const scrollParent = table.parentElement!;
    expect(scrollParent.className).toContain("overflow-");
    // No nested wrapper inside the outer scroll container
    expect(scrollParent.parentElement?.className).not.toContain("overflow-auto");
    expect(scrollParent.parentElement?.className).not.toContain("overflow-x-auto");

    // Sticky checkbox and primary cells must not use translucent bg-inherit
    const firstRowCells = container.querySelectorAll("tbody tr:first-child td");
    expect(firstRowCells[0].className).not.toContain("bg-inherit");
    expect(firstRowCells[0].className).toMatch(/bg-primary-soft|bg-surface-/);
    expect(firstRowCells[1].className).not.toContain("bg-inherit");
    expect(firstRowCells[1].className).toMatch(/bg-primary-soft|bg-surface-/);
  });

  it("re-opens the inspector on Enter from a focused row after closing with Escape (when focusedIndex >= 0)", () => {
    const onOpenSpy = vi.fn();
    const navigate = vi.fn() as unknown as ReturnType<typeof useNavigate>;
    const objects = [
      { id: 1, title: "Laptop" },
      { id: 2, title: "Mouse" },
    ];
    const fieldsByName = new Map(BASE_METADATA.fields.map((f) => [f.name, f]));

    function Harness() {
      const [openId, setOpenId] = useState<string | null>(null);
      const [focusedIndex, setFocusedIndex] = useState(-1);
      const rowMap = new Map<string, HTMLTableRowElement>();

      const handleOpen = (id: string | number, idx: number) => {
        onOpenSpy(id, idx);
        setOpenId(String(id));
        setFocusedIndex(idx);
      };

      const handleClose = () => {
        const closingId = openId;
        setOpenId(null);
        if (closingId) rowMap.get(closingId)?.focus();
      };

      useListKeyboard({
        rows: objects,
        openId,
        selectedIds: [],
        focusedIndex,
        setFocusedIndex,
        onOpen: handleOpen,
        onCloseInspector: handleClose,
        onToggleSelect: vi.fn(),
        onClearSelection: vi.fn(),
        onFocusSearch: vi.fn(),
      });

      return (
        <>
          <output data-testid="open-id">{openId ?? "none"}</output>
          <ListTableSection
            modelName="products"
            metadata={BASE_METADATA}
            objects={objects}
            displayFields={["id", "title"]}
            fieldsByName={fieldsByName}
            relationByField={new Map()}
            selectedIds={[]}
            openId={openId}
            focusedIndex={focusedIndex}
            sortField={null}
            sortDir={null}
            page={1}
            totalPages={1}
            totalCount={2}
            effectivePageSize={20}
            pageSizeOptions={[10, 20]}
            hasActiveSearchOrFilters={false}
            ListItem="tr"
            navigate={navigate}
            registerRowRef={(id, el) => {
              if (el) rowMap.set(String(id), el);
              else rowMap.delete(String(id));
            }}
            onSelectAll={vi.fn()}
            onToggleSelect={vi.fn()}
            onToggleSort={vi.fn()}
            onOpenInspector={handleOpen}
            onDelete={vi.fn()}
            deletePending={false}
            onClearFilters={vi.fn()}
            onCreate={vi.fn()}
            onPageSizeChange={vi.fn()}
            onPrev={vi.fn()}
            onNext={vi.fn()}
          />
        </>
      );
    }

    render(<Harness />);
    const row = screen.getByText("Laptop").closest("tr")!;

    // 1. Click row -> opens inspector and sets focusedIndex = 0
    fireEvent.click(row);
    expect(screen.getByTestId("open-id")).toHaveTextContent("1");
    expect(onOpenSpy).toHaveBeenCalledTimes(1);

    // 2. Press Escape -> closes inspector and returns DOM focus to <tr> while focusedIndex remains 0
    fireEvent.keyDown(document.body, { key: "Escape" });
    expect(screen.getByTestId("open-id")).toHaveTextContent("none");
    expect(row).toHaveFocus();

    // 3. Press Enter on focused <tr> -> must re-open inspector exactly once
    fireEvent.keyDown(row, { key: "Enter" });
    expect(screen.getByTestId("open-id")).toHaveTextContent("1");
    expect(onOpenSpy).toHaveBeenCalledTimes(2);
    expect(onOpenSpy).toHaveBeenLastCalledWith(1, 0);

    // 4. Ctrl+Enter on <tr> navigates without re-opening inspector
    fireEvent.keyDown(row, { key: "Enter", ctrlKey: true });
    expect(navigate).toHaveBeenCalledWith({
      to: "/$model/$id/view",
      params: { model: "products", id: "1" },
    });
    expect(onOpenSpy).toHaveBeenCalledTimes(2);
  });
});
