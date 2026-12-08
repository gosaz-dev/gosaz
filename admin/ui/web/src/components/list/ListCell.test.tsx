import { describe, expect, it, vi } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";
import type { useNavigate } from "@tanstack/react-router";
import { ListCell } from "./ListCell";
import type { RelationMetadata, FieldMetadata } from "../../api/types";

describe("ListCell", () => {
  const mockNavigate = vi.fn() as unknown as ReturnType<typeof useNavigate>;

  const customerRelation: RelationMetadata = {
    name: "customer",
    type: "foreign_key",
    related_model: "customers",
    label: "Customer",
  };

  const customerField: FieldMetadata = {
    name: "customer_id",
    type: "integer",
    label: "Customer",
    required: false,
    read_only: false,
    widget: "foreign_key",
  };

  it.each([0, "0"])("renders an unset foreign key stored as %j as empty, not a #0 link", (raw) => {
    const obj = { id: 7, customer_id: raw };
    render(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="customer_id"
              colIdx={1}
              obj={obj}
              field={customerField}
              relation={customerRelation}
              navigate={mockNavigate}
            />
          </tr>
        </tbody>
      </table>
    );
    expect(screen.queryByText("#0")).toBeNull();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("renders related-object label and muted #id when display mapping is present", () => {
    const navigate = vi.fn() as unknown as ReturnType<typeof useNavigate>;
    const obj = { id: 7, customer_id: 91 };
    const display = { customer: { "91": "Acme GmbH" } };

    render(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="customer_id"
              colIdx={1}
              obj={obj}
              field={customerField}
              relation={customerRelation}
              navigate={navigate}
              display={display}
            />
          </tr>
        </tbody>
      </table>
    );

    const button = screen.getByTestId("fk-customer_id-7");
    expect(button).toBeInTheDocument();
    expect(button).toHaveTextContent("Acme GmbH");
    expect(button).toHaveTextContent("#91");
    expect(button).toHaveAttribute("title", "Acme GmbH");

    fireEvent.click(button);
    expect(navigate).toHaveBeenCalledWith({
      to: "/$model/$id/view",
      params: {
        model: "customers",
        id: "91",
      },
    });
  });

  it("renders fallback #id button when no display prop is provided", () => {
    const navigate = vi.fn() as unknown as ReturnType<typeof useNavigate>;
    const obj = { id: 7, customer_id: 91 };

    render(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="customer_id"
              colIdx={1}
              obj={obj}
              field={customerField}
              relation={customerRelation}
              navigate={navigate}
            />
          </tr>
        </tbody>
      </table>
    );

    const button = screen.getByTestId("fk-customer_id-7");
    expect(button).toBeInTheDocument();
    expect(button.textContent).toBe("#91");
    expect(button).toHaveAttribute("title", "View related Customer");

    fireEvent.click(button);
    expect(navigate).toHaveBeenCalledWith({
      to: "/$model/$id/view",
      params: {
        model: "customers",
        id: "91",
      },
    });
  });

  it("renders EmptyValue em dash and no button when FK value is null", () => {
    const obj = { id: 7, customer_id: null };
    const display = { customer: { "91": "Acme GmbH" } };

    render(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="customer_id"
              colIdx={1}
              obj={obj}
              field={customerField}
              relation={customerRelation}
              navigate={mockNavigate}
              display={display}
            />
          </tr>
        </tbody>
      </table>
    );

    expect(screen.queryByRole("button")).not.toBeInTheDocument();
    expect(screen.getByText("—")).toBeInTheDocument();
    expect(screen.getByLabelText("No value")).toBeInTheDocument();
  });

  it("resolves label using fieldName when relation.name is not in display", () => {
    const obj = { id: 7, customer_id: 91 };
    const display = { customer_id: { "91": "Acme GmbH" } };

    render(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="customer_id"
              colIdx={1}
              obj={obj}
              field={customerField}
              relation={customerRelation}
              navigate={mockNavigate}
              display={display}
            />
          </tr>
        </tbody>
      </table>
    );

    const button = screen.getByTestId("fk-customer_id-7");
    expect(button).toHaveTextContent("Acme GmbH");
    expect(button).toHaveTextContent("#91");
  });

  it("falls back to #id button when display entry is an empty string", () => {
    const obj = { id: 7, customer_id: 91 };
    const display = { customer: { "91": "" } };

    render(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="customer_id"
              colIdx={1}
              obj={obj}
              field={customerField}
              relation={customerRelation}
              navigate={mockNavigate}
              display={display}
            />
          </tr>
        </tbody>
      </table>
    );

    const button = screen.getByTestId("fk-customer_id-7");
    expect(button.textContent).toBe("#91");
  });

  it("falls back to #id button when id is not found in display", () => {
    const obj = { id: 7, customer_id: 91 };
    const display = { customer: { "92": "Other GmbH" } };

    render(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="customer_id"
              colIdx={1}
              obj={obj}
              field={customerField}
              relation={customerRelation}
              navigate={mockNavigate}
              display={display}
            />
          </tr>
        </tbody>
      </table>
    );

    const button = screen.getByTestId("fk-customer_id-7");
    expect(button.textContent).toBe("#91");
  });

  it("renders objects and arrays as compact JSON with full value in title, never [object Object]", () => {
    const metaField: FieldMetadata = {
      name: "meta",
      type: "JSON",
      label: "Meta",
      required: false,
      read_only: false,
      widget: "json",
    };
    const objVal = { tier: "gold", flags: [1, 2, 3] };
    const longObj = { description: "x".repeat(120) };

    const { rerender } = render(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="meta"
              colIdx={1}
              obj={{ id: 1, meta: objVal }}
              field={metaField}
              relation={undefined}
              navigate={mockNavigate}
            />
          </tr>
        </tbody>
      </table>
    );

    const compact = JSON.stringify(objVal);
    expect(screen.queryByText(/\[object Object\]/)).not.toBeInTheDocument();
    const span = screen.getByTitle(compact);
    expect(span).toHaveTextContent(compact);

    rerender(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="meta"
              colIdx={1}
              obj={{ id: 1, meta: longObj }}
              field={metaField}
              relation={undefined}
              navigate={mockNavigate}
            />
          </tr>
        </tbody>
      </table>
    );

    const longCompact = JSON.stringify(longObj);
    const truncated = screen.getByTitle(longCompact);
    expect(truncated.textContent!.length).toBeLessThan(longCompact.length);
    expect(truncated.textContent).toContain("…");
  });

  it("only renders Yes/No badges for boolean values or Bool-typed fields, not arbitrary 'active' fields", () => {
    const stringActiveField: FieldMetadata = {
      name: "active",
      type: "String",
      label: "Active",
      required: false,
      read_only: false,
      widget: "text",
    };
    const boolField: FieldMetadata = {
      name: "is_enabled",
      type: "Bool",
      label: "Enabled",
      required: false,
      read_only: false,
      widget: "checkbox",
    };

    const { rerender } = render(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="active"
              colIdx={1}
              obj={{ id: 1, active: "scheduled" }}
              field={stringActiveField}
              relation={undefined}
              navigate={mockNavigate}
            />
          </tr>
        </tbody>
      </table>
    );

    expect(screen.getByText("scheduled")).toBeInTheDocument();
    expect(screen.queryByText("Yes")).not.toBeInTheDocument();
    expect(screen.queryByText("No")).not.toBeInTheDocument();

    rerender(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="is_enabled"
              colIdx={1}
              obj={{ id: 1, is_enabled: false }}
              field={boolField}
              relation={undefined}
              navigate={mockNavigate}
            />
          </tr>
        </tbody>
      </table>
    );

    expect(screen.getByText("No")).toBeInTheDocument();
  });

  it("parses YYYY-MM-DD date-only strings as calendar dates without timezone shift", () => {
    const dateField: FieldMetadata = {
      name: "release_date",
      type: "Date",
      label: "Release date",
      required: false,
      read_only: false,
      widget: "date",
    };

    const origToLocale = Date.prototype.toLocaleDateString;
    const spy = vi.spyOn(Date.prototype, "toLocaleDateString").mockImplementation(function (this: Date) {
      return `${this.getFullYear()}-${String(this.getMonth() + 1).padStart(2, "0")}-${String(this.getDate()).padStart(2, "0")}`;
    });

    try {
      render(
        <table>
          <tbody>
            <tr>
              <ListCell
                fieldName="release_date"
                colIdx={1}
                obj={{ id: 1, release_date: "2026-03-15" }}
                field={dateField}
                relation={undefined}
                navigate={mockNavigate}
              />
            </tr>
          </tbody>
        </table>
      );

      expect(screen.getByText("2026-03-15")).toBeInTheDocument();
    } finally {
      spy.mockRestore();
      Date.prototype.toLocaleDateString = origToLocale;
    }
  });

  it("renders Go zero times (year 0001) as EmptyValue", () => {
    const timeField: FieldMetadata = {
      name: "shipped_at",
      type: "Time",
      label: "Shipped at",
      required: false,
      read_only: false,
      widget: "datetime",
    };

    render(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="shipped_at"
              colIdx={1}
              obj={{ id: 1, shipped_at: "0001-01-01T00:00:00Z" }}
              field={timeField}
              relation={undefined}
              navigate={mockNavigate}
            />
          </tr>
        </tbody>
      </table>
    );

    expect(screen.getByText("—")).toBeInTheDocument();
    expect(screen.getByLabelText("No value")).toBeInTheDocument();
  });

  it("truncates long text with full value in title and constrains cell width", () => {
    const notesField: FieldMetadata = {
      name: "notes",
      type: "Text",
      label: "Notes",
      required: false,
      read_only: false,
      widget: "textarea",
    };
    const longText = "A very long description that should truncate cleanly instead of widening the table column beyond max width.";

    const { container } = render(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="notes"
              colIdx={1}
              obj={{ id: 1, notes: longText }}
              field={notesField}
              relation={undefined}
              navigate={mockNavigate}
            />
          </tr>
        </tbody>
      </table>
    );

    const textEl = screen.getByTitle(longText);
    expect(textEl).toHaveClass("truncate");
    const td = container.querySelector("td");
    expect(td?.className).toMatch(/max-w-/);
  });

  it("right-aligns PascalCase numeric field types (Int64, Decimal, Float64)", () => {
    const priceField: FieldMetadata = {
      name: "amount",
      type: "Decimal",
      label: "Amount",
      required: false,
      read_only: false,
      widget: "number",
    };

    const { container } = render(
      <table>
        <tbody>
          <tr>
            <ListCell
              fieldName="amount"
              colIdx={1}
              obj={{ id: 1, amount: "12.50" }}
              field={priceField}
              relation={undefined}
              navigate={mockNavigate}
            />
          </tr>
        </tbody>
      </table>
    );

    expect(container.querySelector("td")).toHaveClass("text-right");
  });
});
