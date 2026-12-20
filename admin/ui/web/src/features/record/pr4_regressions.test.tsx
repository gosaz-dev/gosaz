import { describe, it, expect, vi, afterEach } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";
import { ListToolbarBar } from "../list/ListToolbarBar";
import { ListCell } from "../../components/list/ListCell";
import {
  clearRegisteredFieldEditors,
  registerFieldEditor,
} from "../../lib/extensions/api";
import { FieldRenderer } from "../../components/form/FieldRenderer";
import type { FieldMetadata, Metadata } from "../../api/types";

describe("Admin UI regression coverage (#708, #710, #711, #712, #715)", () => {
  afterEach(() => {
    clearRegisteredFieldEditors();
  });

  it("closes the filter popover when Escape is pressed (#710)", () => {
    const setIsFilterOpen = vi.fn();
    render(
      <ListToolbarBar
        searchLabel="Orders"
        searchInput=""
        onSearchChange={vi.fn()}
        searchInputRef={{ current: null }}
        filters={[{ name: "status", label: "Status", type: "choice" }]}
        activeFilters={{}}
        setActiveFilters={vi.fn()}
        onRemoveFilter={vi.fn()}
        onClearAll={vi.fn()}
        resetPage={vi.fn()}
        isFilterOpen={true}
        setIsFilterOpen={setIsFilterOpen}
        density="comfortable"
        setDensity={vi.fn()}
      />
    );

    fireEvent.keyDown(document, { key: "Escape" });
    expect(setIsFilterOpen).toHaveBeenCalledWith(false);
  });

  it("renders false booleans with neutral badge and status columns as pills (#712)", () => {
    const { container } = render(
      <table>
        <tbody>
          <tr>
            <ListCell
              obj={{ id: 1, is_staff: false, status: "pending_payment" }}
              fieldName="is_staff"
              field={{ name: "is_staff", label: "Is Staff", type: "bool" } as FieldMetadata}
              colIdx={1}
              isLink={false}
              metadata={{ name: "users", fields: [] } as unknown as Metadata}
              modelName="users"
              onEdit={vi.fn()}
            />
            <ListCell
              obj={{ id: 1, is_staff: false, status: "pending_payment" }}
              fieldName="status"
              field={{ name: "status", label: "Status", type: "string" } as FieldMetadata}
              colIdx={2}
              isLink={false}
              metadata={{ name: "orders", fields: [] } as unknown as Metadata}
              modelName="orders"
              onEdit={vi.fn()}
            />
          </tr>
        </tbody>
      </table>
    );

    expect(screen.getByText("No")).toBeInTheDocument();
    expect(container.innerHTML).not.toContain("bg-danger-surface");
    expect(screen.getByText("Pending Payment")).toBeInTheDocument();
  });

  it("propagates custom registerFieldEditor onChange values cleanly (#715)", () => {
    registerFieldEditor(
      { model: "product_variants", field: "price_cents" },
      ({ value, onChange }: any) => (
        <button type="button" onClick={() => onChange(Number(value) + 100)}>
          bump-{value}
        </button>
      )
    );

    const onChange = vi.fn();
    render(
      <FieldRenderer
        field={{ name: "price_cents", label: "Price", type: "int64" } as FieldMetadata}
        value={1900}
        onChange={onChange}
        mode="edit"
        metadata={{ name: "product_variants", fields: [] } as unknown as Metadata}
      />
    );

    fireEvent.click(screen.getByRole("button", { name: "bump-1900" }));
    expect(onChange).toHaveBeenCalledWith(2000);
  });
});
