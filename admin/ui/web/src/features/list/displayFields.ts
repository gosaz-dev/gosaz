import type { FieldMetadata, Metadata } from "../../api/types";
import { fieldTypeKind } from "../../lib/field-types";

const RELATION_FIELD_TYPES = new Set([
  "foreign_key",
  "foreignkey",
  "fk",
  "one_to_one",
  "onetoone",
  "many_to_one",
  "many_to_many",
  "manytomany",
  "m2m",
]);

const RELATION_WIDGETS = new Set(["foreign_key", "raw_id", "autocomplete"]);

function isRelationField(field: FieldMetadata, relationNames: Set<string>): boolean {
  if (relationNames.has(field.name)) return true;
  if (field.related_model) return true;
  const t = String(field.type ?? "").trim().toLowerCase();
  const w = String(field.widget ?? "").trim().toLowerCase();
  return RELATION_FIELD_TYPES.has(t) || RELATION_WIDGETS.has(w);
}

function isJsonField(field: FieldMetadata): boolean {
  if (fieldTypeKind(field.type) === "json") return true;
  return String(field.widget ?? "").trim().toLowerCase() === "json";
}

/**
 * Resolves the columns to display on the model list table.
 * Priority: saved view display -> metadata.list_display -> fallback
 * (id/pk field followed by the first 4 non-relation, non-JSON fields).
 */
export function resolveDisplayFields(
  metadata?: Metadata,
  savedViewDisplay?: string[]
): string[] {
  if (savedViewDisplay && savedViewDisplay.length > 0) {
    return savedViewDisplay;
  }
  if (metadata?.list_display && metadata.list_display.length > 0) {
    return metadata.list_display;
  }
  if (!metadata?.fields || metadata.fields.length === 0) {
    return [];
  }

  const relationNames = new Set<string>();
  for (const rel of metadata.relations ?? []) {
    if (!rel?.name) continue;
    relationNames.add(rel.name);
    relationNames.add(`${rel.name}_id`);
  }

  const idField =
    metadata.fields.find((f) => f.name === "id") ??
    metadata.fields.find((f) => f.name === "pk");

  const fallback: string[] = [];
  if (idField) {
    fallback.push(idField.name);
  }

  for (const field of metadata.fields) {
    if (fallback.length >= (idField ? 5 : 4)) break;
    if (idField && field.name === idField.name) continue;
    if (isRelationField(field, relationNames)) continue;
    if (isJsonField(field)) continue;
    fallback.push(field.name);
  }

  return fallback;
}
