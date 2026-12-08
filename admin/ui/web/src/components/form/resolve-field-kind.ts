import type { FieldKind } from "./types";

export type { FieldKind } from "./types";

const INT_TYPES = new Set([
  "integer", "int", "int8", "int16", "int32", "int64",
  "uint", "uint8", "uint16", "uint32", "uint64",
]);
const DECIMAL_TYPES = new Set(["decimal", "numeric"]);
const FLOAT_TYPES = new Set([
  "float", "float32", "float64", "double", "decimal", "numeric", "number",
]);
const FK_TYPES = new Set([
  "foreign_key", "foreignkey", "fk", "one_to_one", "onetoone", "many_to_one",
]);
const M2M_TYPES = new Set(["many_to_many", "manytomany", "m2m"]);

export function resolveFieldKind(field: any, relation?: any): FieldKind {
  const t = String(field?.type ?? "").toLowerCase();
  const w = String(field?.widget ?? "").toLowerCase();
  const relType = String(relation?.type ?? "").toLowerCase();

  const isManyToMany = M2M_TYPES.has(t) || M2M_TYPES.has(relType);
  if (w === "raw_id") return "fk";
  if (w === "autocomplete") return isManyToMany ? "m2m" : "fk";
  if (Array.isArray(field?.choices) && field.choices.length > 0) return "choice";
  if (isManyToMany) return "m2m";
  if (FK_TYPES.has(t) || FK_TYPES.has(relType)) return "fk";
  if (t === "boolean" || t === "bool" || ["checkbox", "switch", "toggle"].includes(w)) {
    return "boolean";
  }
  if (w === "number" || INT_TYPES.has(t) || FLOAT_TYPES.has(t)) return "number";
  if (w === "date" || t === "date") return "date";
  if (w === "time") return "time";
  // A schema TimeField ("Time") is a timestamp, like DateTimeField.
  if (w === "datetime" || w === "datetime-local" || ["datetime", "timestamp", "timestamptz", "time"].includes(t)) {
    return "datetime";
  }
  if (w === "password" || t === "password") return "password";
  if (w === "email" || t === "email") return "email";
  if (w === "url" || t === "url") return "url";
  if (w === "tel" || t === "tel" || t === "phone") return "tel";
  if (w === "color" || t === "color") return "color";
  if (w === "select" || t === "choice" || t === "enum") return "choice";
  if (["json", "jsonb", "object", "dict", "map"].includes(t) || w === "json") return "json";
  if (w === "textarea" || w === "rich_text" || t === "text") return "textarea";
  return "text";
}

export function isDecimalField(field: any): boolean {
  const t = String(field?.type ?? "").toLowerCase();
  return DECIMAL_TYPES.has(t);
}

export function isIntegerField(field: any): boolean {
  const t = String(field?.type ?? "").toLowerCase();
  const w = String(field?.widget ?? "").toLowerCase();
  if (INT_TYPES.has(t)) return true;
  if (FLOAT_TYPES.has(t)) return false;
  if (w === "number") return true;
  return false;
}

const INT_STRING_RE = /^-?\d+$/;
const FLOAT_STRING_RE = /^-?(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?$/;

/**
 * Parses a numeric input change without ever producing NaN, keeping large
 * int64 values (> MAX_SAFE_INTEGER) and decimals as exact strings, and
 * returning null when an optional field is cleared.
 */
export function parseNumberInputValue(
  raw: string,
  field: any
): number | string | null {
  if (raw === "") {
    return field?.required ? "" : null;
  }
  if (isDecimalField(field)) {
    return raw;
  }
  if (isIntegerField(field)) {
    if (INT_STRING_RE.test(raw)) {
      const num = Number(raw);
      try {
        if (Number.isSafeInteger(num) && BigInt(raw) === BigInt(num)) {
          return num;
        }
      } catch {
        return raw;
      }
      return raw;
    }
    return raw;
  }
  if (FLOAT_STRING_RE.test(raw.trim())) {
    const num = Number(raw);
    if (Number.isFinite(num)) {
      return num;
    }
  }
  return raw;
}
