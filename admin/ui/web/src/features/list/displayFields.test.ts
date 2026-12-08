import { describe, expect, it } from "vitest";
import type { Metadata } from "../../api/types";
import { resolveDisplayFields } from "./displayFields";

function makeMetadata(overrides: Partial<Metadata> = {}): Metadata {
  return {
    name: "items",
    verbose_name: "Item",
    verbose_name_plural: "Items",
    list_display: [],
    fields: [],
    permissions: { add: true, change: true, delete: true, view: true },
    actions: [],
    filters: [],
    pagination: { page_size: 20, max_page_size: 100 },
    ...overrides,
  };
}

describe("resolveDisplayFields", () => {
  it("prefers saved view display when non-empty, then metadata.list_display", () => {
    const meta = makeMetadata({ list_display: ["id", "name"] });
    expect(resolveDisplayFields(meta, ["name"])).toEqual(["name"]);
    expect(resolveDisplayFields(meta, [])).toEqual(["id", "name"]);
    expect(resolveDisplayFields(meta)).toEqual(["id", "name"]);
  });

  it("falls back to id/pk plus the first 4 non-relation, non-JSON fields when list_display is empty", () => {
    const meta = makeMetadata({
      list_display: [],
      relations: [
        { name: "owner", type: "foreign_key", related_model: "users", label: "Owner" },
      ],
      fields: [
        { name: "owner_id", type: "Int64", label: "Owner", required: true, read_only: false, widget: "foreign_key", related_model: "users" },
        { name: "metadata", type: "JSON", label: "Metadata", required: false, read_only: false, widget: "json" },
        { name: "id", type: "Int64", label: "ID", required: true, read_only: true, widget: "number" },
        { name: "title", type: "String", label: "Title", required: true, read_only: false, widget: "text" },
        { name: "sku", type: "String", label: "SKU", required: true, read_only: false, widget: "text" },
        { name: "extra_json", type: "jsonb", label: "Extra", required: false, read_only: false, widget: "text" },
        { name: "price", type: "Decimal", label: "Price", required: true, read_only: false, widget: "number" },
        { name: "active", type: "Bool", label: "Active", required: true, read_only: false, widget: "checkbox" },
        { name: "created_at", type: "Time", label: "Created", required: false, read_only: true, widget: "datetime" },
      ],
    });

    expect(resolveDisplayFields(meta)).toEqual([
      "id",
      "title",
      "sku",
      "price",
      "active",
    ]);
  });

  it("supports pk field name when id is absent", () => {
    const meta = makeMetadata({
      list_display: [],
      fields: [
        { name: "pk", type: "Int64", label: "PK", required: true, read_only: true, widget: "number" },
        { name: "name", type: "String", label: "Name", required: true, read_only: false, widget: "text" },
      ],
    });

    expect(resolveDisplayFields(meta)).toEqual(["pk", "name"]);
  });
});
