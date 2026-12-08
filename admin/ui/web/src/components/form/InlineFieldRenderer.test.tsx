import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { InlineFieldRenderer } from "./InlineFieldRenderer";
import type { FieldMetadata } from "../../api/types";

describe("InlineFieldRenderer", () => {
  it("renders null JSON as empty string instead of 'null' and emits parsed values", () => {
    const onChange = vi.fn();
    const field: FieldMetadata = {
      name: "items-0-meta",
      type: "JSON",
      label: "Meta",
      required: false,
      read_only: false,
      widget: "json",
    };

    render(
      <InlineFieldRenderer field={field} value={null} onChange={onChange} />
    );

    const textarea = document.getElementById("items-0-meta") as HTMLTextAreaElement;
    expect(textarea.value).toBe("");

    fireEvent.change(textarea, { target: { value: '{"k": 1}' } });
    expect(onChange).toHaveBeenLastCalledWith({ k: 1 });
  });

  it("handles zero-time dates, step=1 datetimes, and optional numbers clearing to null", () => {
    const onDateChange = vi.fn();
    render(
      <InlineFieldRenderer
        field={{ name: "r-date", type: "Date", label: "Date", required: false, read_only: false, widget: "date" }}
        value="0001-01-01T00:00:00Z"
        onChange={onDateChange}
      />
    );
    expect((document.getElementById("r-date") as HTMLInputElement).value).toBe("");

    const onDtChange = vi.fn();
    render(
      <InlineFieldRenderer
        field={{ name: "r-dt", type: "DateTime", label: "At", required: false, read_only: false, widget: "datetime" }}
        value="2026-09-19T14:30:05Z"
        onChange={onDtChange}
      />
    );
    expect(document.getElementById("r-dt")).toHaveAttribute("step", "1");

    const onNumChange = vi.fn();
    render(
      <InlineFieldRenderer
        field={{ name: "r-qty", type: "Int64", label: "Qty", required: false, read_only: false, widget: "number" }}
        value={5}
        onChange={onNumChange}
      />
    );
    fireEvent.change(document.getElementById("r-qty")!, { target: { value: "" } });
    expect(onNumChange).toHaveBeenLastCalledWith(null);
  });

  it("tolerates null entries in M2M arrays without throwing", () => {
    const onChange = vi.fn();
    render(
      <InlineFieldRenderer
        field={{ name: "r-tags", type: "many_to_many", label: "Tags", required: false, read_only: false, widget: "autocomplete" }}
        relation={{ type: "many_to_many", related_model: "tags" }}
        value={[null, undefined, { id: 1, name: "Featured" }]}
        onChange={onChange}
      />
    );
    expect(screen.getByText("Featured")).toBeInTheDocument();
  });

  it("forwards aria-invalid, aria-describedby, and aria-required to FK SearchableSelect", () => {
    render(
      <InlineFieldRenderer
        field={{
          name: "items-row-1-product_id",
          type: "foreign_key",
          label: "Product",
          required: true,
          read_only: false,
          widget: "autocomplete",
        }}
        relation={{ type: "foreign_key", related_model: "products" }}
        value={null}
        onChange={vi.fn()}
        invalid={true}
        describedBy="items-row-1-product_id-error"
      />
    );

    const combobox = screen.getByRole("combobox");
    expect(combobox).toHaveAttribute("aria-invalid", "true");
    expect(combobox).toHaveAttribute(
      "aria-describedby",
      "items-row-1-product_id-error"
    );
    expect(combobox).toHaveAttribute("aria-required", "true");
  });
});
