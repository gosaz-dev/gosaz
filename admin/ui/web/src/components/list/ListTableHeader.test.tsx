import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import type { FieldMetadata } from "../../api/types";
import { ListTableHeader } from "./ListTableHeader";

describe("ListTableHeader", () => {
  it("right-aligns PascalCase numeric columns (except col 0) and gives all sticky header cells opaque surface backgrounds", () => {
    const fields: FieldMetadata[] = [
      { name: "id", label: "ID", type: "Int64", widget: "number", required: true, read_only: true },
      { name: "title", label: "Title", type: "String", widget: "text", required: true, read_only: false },
      { name: "price", label: "Price", type: "Decimal", widget: "number", required: true, read_only: false },
      { name: "qty", label: "Qty", type: "Int32", widget: "number", required: true, read_only: false },
    ];
    const fieldsByName = new Map(fields.map((f) => [f.name, f]));

    const { container } = render(
      <table>
        <ListTableHeader
          allSelected={false}
          someSelected={false}
          onSelectAll={vi.fn()}
          displayFields={["id", "title", "price", "qty"]}
          fieldsByName={fieldsByName}
          sortField={null}
          sortDir={null}
          onToggleSort={vi.fn()}
        />
      </table>
    );

    const headers = container.querySelectorAll("thead th");
    expect(headers).toHaveLength(6);
    for (const th of headers) {
      expect(th.className).toContain("bg-surface-sunken");
    }

    expect(screen.getByTestId("sort-id").closest("th")).not.toHaveClass("text-right");
    expect(screen.getByTestId("sort-title").closest("th")).not.toHaveClass("text-right");
    expect(screen.getByTestId("sort-price").closest("th")).toHaveClass("text-right");
    expect(screen.getByTestId("sort-qty").closest("th")).toHaveClass("text-right");
  });
});
