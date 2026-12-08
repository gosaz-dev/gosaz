import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";

vi.mock("@tanstack/react-router", () => ({
  Link: ({ children, to, params, search }: any) => (
    <a
      href={`${to}?${new URLSearchParams(search ?? {}).toString()}`}
      data-params={JSON.stringify(params)}
    >
      {children}
    </a>
  ),
}));

import { InlineRelations } from "./InlineRelations";
import type { InlineRelationDetail } from "./types";

const itemMeta = {
  name: "order_items",
  fields: [
    { name: "id", label: "ID", type: "Int64", widget: "number", required: true, read_only: true },
    { name: "sku", label: "SKU", type: "String", widget: "text", required: true, read_only: false },
    { name: "meta", label: "Meta", type: "JSON", widget: "json", required: false, read_only: false },
  ],
  relations: [],
};

describe("InlineRelations (R6 & R5c)", () => {
  it("R6(b): renders Add button when inline.type is omitted on OneToMany relation, and renders single-row form for one_to_one", () => {
    const details: InlineRelationDetail[] = [
      {
        relation: { name: "items", label: "Items", type: "OneToMany", related_model: "order_items", related_field: "order_id" },
        inlineConfig: { related_model: "order_items", related_field: "order_id" },
        relatedModel: "order_items",
        relatedField: "order_id",
      },
      {
        relation: { name: "shipping", label: "Shipping", type: "one_to_one", related_model: "shipping_info", related_field: "order_id" },
        inlineConfig: { type: "one_to_one", related_model: "shipping_info", related_field: "order_id" },
        relatedModel: "shipping_info",
        relatedField: "order_id",
      },
    ];

    const onAddRow = vi.fn();
    render(
      <InlineRelations
        details={details}
        metaQueries={[{ data: itemMeta }, { data: itemMeta }]}
        inlineData={{ items: [], shipping: [] }}
        inlineRowKeys={{ items: [], shipping: [] }}
        mode="edit"
        onUpdateRow={vi.fn()}
        onAddRow={onAddRow}
        onRemoveRow={vi.fn()}
      />
    );

    // OneToMany without inline.type gets Add button
    const addBtn = screen.getByRole("button", { name: /Add Items/i });
    expect(addBtn).toBeInTheDocument();
    fireEvent.click(addBtn);
    expect(onAddRow).toHaveBeenCalledWith("items");

    // one_to_one renders single-row form even when inlineData.shipping is empty, with no Add button
    expect(screen.queryByRole("button", { name: /Add Shipping/i })).not.toBeInTheDocument();
    expect(screen.getByLabelText(/SKU/i)).toBeInTheDocument();
  });

  it("R6(a): shows truncation banner with link to full list when totalCount exceeds loaded rows", () => {
    const details: InlineRelationDetail[] = [
      {
        relation: { name: "items", label: "Items", type: "OneToMany", related_model: "order_items", related_field: "order_id" },
        inlineConfig: { type: "one_to_many" },
        relatedModel: "order_items",
        relatedField: "order_id",
      },
    ];

    render(
      <InlineRelations
        details={details}
        metaQueries={[{ data: itemMeta }]}
        inlineData={{ items: [{ id: 1, sku: "A" }] }}
        inlineRowKeys={{ items: ["id-1"] }}
        inlineTotalCounts={{ items: 150 }}
        objectId="42"
        mode="edit"
        onUpdateRow={vi.fn()}
        onAddRow={vi.fn()}
        onRemoveRow={vi.fn()}
      />
    );

    expect(screen.getByText(/Showing 1 of 150/i)).toBeInTheDocument();
    expect(screen.getByRole("link", { name: /open full list/i })).toBeInTheDocument();
  });

  it("R6(c): preserves sibling component state when removing an earlier unsaved row using stable row keys", () => {
    const details: InlineRelationDetail[] = [
      {
        relation: { name: "items", label: "Items", type: "OneToMany", related_model: "order_items", related_field: "order_id" },
        inlineConfig: { type: "one_to_many" },
        relatedModel: "order_items",
        relatedField: "order_id",
      },
    ];

    const { rerender } = render(
      <InlineRelations
        details={details}
        metaQueries={[{ data: itemMeta }]}
        inlineData={{ items: [{ sku: "A", meta: null }, { sku: "B", meta: null }] }}
        inlineRowKeys={{ items: ["row-1", "row-2"] }}
        mode="edit"
        onUpdateRow={vi.fn()}
        onAddRow={vi.fn()}
        onRemoveRow={vi.fn()}
      />
    );

    // Type invalid JSON draft into row 2's JSON textarea
    const row2Meta = document.getElementById("items-row-2-meta") as HTMLTextAreaElement;
    expect(row2Meta).not.toBeNull();
    fireEvent.change(row2Meta, { target: { value: "{draft-b" } });
    expect(row2Meta.value).toBe("{draft-b");

    // Remove row 1 -> row 2 shifts to index 0 but keeps key "row-2" and its draft
    rerender(
      <InlineRelations
        details={details}
        metaQueries={[{ data: itemMeta }]}
        inlineData={{ items: [{ sku: "B", meta: null }] }}
        inlineRowKeys={{ items: ["row-2"] }}
        mode="edit"
        onUpdateRow={vi.fn()}
        onAddRow={vi.fn()}
        onRemoveRow={vi.fn()}
      />
    );

    const remainingMeta = document.getElementById("items-row-2-meta") as HTMLTextAreaElement;
    expect(remainingMeta).not.toBeNull();
    expect(remainingMeta.value).toBe("{draft-b");
  });

  it("shows a loading status instead of 'no editable fields' while inline metadata is loading", () => {
    const details: InlineRelationDetail[] = [
      {
        relation: { name: "items", label: "Items", type: "OneToMany", related_model: "order_items", related_field: "order_id" },
        inlineConfig: { type: "one_to_many" },
        relatedModel: "order_items",
        relatedField: "order_id",
      },
    ];

    render(
      <InlineRelations
        details={details}
        metaQueries={[{ data: undefined, isLoading: true, error: null }]}
        inlineData={{ items: [] }}
        inlineRowKeys={{ items: [] }}
        mode="edit"
        onUpdateRow={vi.fn()}
        onAddRow={vi.fn()}
        onRemoveRow={vi.fn()}
      />
    );

    expect(screen.getByRole("status")).toBeInTheDocument();
    expect(
      screen.queryByText(/No editable fields configured/i)
    ).not.toBeInTheDocument();
  });

  it("shows an error alert with Retry instead of 'no editable fields' when inline metadata fails", () => {
    const refetch = vi.fn();
    const details: InlineRelationDetail[] = [
      {
        relation: { name: "items", label: "Items", type: "OneToMany", related_model: "order_items", related_field: "order_id" },
        inlineConfig: { type: "one_to_many" },
        relatedModel: "order_items",
        relatedField: "order_id",
      },
    ];

    render(
      <InlineRelations
        details={details}
        metaQueries={[
          {
            data: undefined,
            isLoading: false,
            error: {
              message: "Request failed with status code 500",
              response: { status: 500, data: { error: { message: "Metadata unavailable" } } },
            },
            refetch,
          },
        ]}
        inlineData={{ items: [] }}
        inlineRowKeys={{ items: [] }}
        mode="edit"
        onUpdateRow={vi.fn()}
        onAddRow={vi.fn()}
        onRemoveRow={vi.fn()}
      />
    );

    expect(screen.getByRole("alert")).toHaveTextContent("Metadata unavailable");
    expect(
      screen.queryByText(/No editable fields configured/i)
    ).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(refetch).toHaveBeenCalledTimes(1);
  });

  it("does not render duplicate <label htmlFor> elements for inline boolean fields", () => {
    const boolMeta = {
      name: "order_items",
      fields: [
        { name: "id", label: "ID", type: "Int64", widget: "number", required: true, read_only: true },
        { name: "is_gift", label: "Gift Wrap", type: "Boolean", widget: "checkbox", required: false, read_only: false },
        { name: "rush", label: "Rush Shipping", type: "Boolean", widget: "switch", required: false, read_only: false },
      ],
      relations: [],
    };
    const details: InlineRelationDetail[] = [
      {
        relation: { name: "items", label: "Items", type: "OneToMany", related_model: "order_items", related_field: "order_id" },
        inlineConfig: { type: "one_to_many" },
        relatedModel: "order_items",
        relatedField: "order_id",
      },
    ];

    const { container } = render(
      <InlineRelations
        details={details}
        metaQueries={[{ data: boolMeta }]}
        inlineData={{ items: [{ is_gift: false, rush: true }] }}
        inlineRowKeys={{ items: ["row-1"] }}
        mode="edit"
        onUpdateRow={vi.fn()}
        onAddRow={vi.fn()}
        onRemoveRow={vi.fn()}
      />
    );

    expect(container.querySelectorAll('label[for="items-row-1-is_gift"]')).toHaveLength(1);
    expect(container.querySelectorAll('label[for="items-row-1-rush"]')).toHaveLength(1);
  });
});
