export type FieldTypeKind =
  | "integer"
  | "float"
  | "boolean"
  | "date"
  | "datetime"
  | "json"
  | "text"
  | "other";

const INTEGER_TYPES = new Set([
  "integer",
  "int",
  "int8",
  "int16",
  "int32",
  "int64",
  "uint",
  "uint8",
  "uint16",
  "uint32",
  "uint64",
]);

const FLOAT_TYPES = new Set([
  "float",
  "float32",
  "float64",
  "double",
  "decimal",
  "numeric",
  "number",
]);

const BOOLEAN_TYPES = new Set(["bool", "boolean"]);

const DATE_TYPES = new Set(["date"]);

// A schema TimeField ("Time") is a timestamp, like DateTimeField.
const DATETIME_TYPES = new Set([
  "datetime",
  "datetime-local",
  "timestamp",
  "timestamptz",
  "time",
]);

const JSON_TYPES = new Set(["json", "jsonb", "object", "dict", "map"]);

const TEXT_TYPES = new Set([
  "string",
  "text",
  "varchar",
  "char",
  "textarea",
  "rich_text",
  "email",
  "url",
  "tel",
  "phone",
  "password",
  "slug",
  "uuid",
]);

/**
 * Normalizes backend PascalCase field types ("Int64", "Float64", "Bool",
 * "Time", "DateTime", "JSON", ...) and lowercase frontend aliases into a
 * canonical primitive kind.
 */
export function fieldTypeKind(type?: string): FieldTypeKind {
  if (!type) return "other";
  const normalized = type.trim().toLowerCase();
  if (!normalized) return "other";
  if (INTEGER_TYPES.has(normalized)) return "integer";
  if (FLOAT_TYPES.has(normalized)) return "float";
  if (BOOLEAN_TYPES.has(normalized)) return "boolean";
  if (DATE_TYPES.has(normalized)) return "date";
  if (DATETIME_TYPES.has(normalized)) return "datetime";
  if (JSON_TYPES.has(normalized)) return "json";
  if (TEXT_TYPES.has(normalized)) return "text";
  return "other";
}

export function isNumericFieldType(type?: string): boolean {
  const kind = fieldTypeKind(type);
  return kind === "integer" || kind === "float";
}

export function isDateFieldType(type?: string): boolean {
  const kind = fieldTypeKind(type);
  return kind === "date" || kind === "datetime";
}

/**
 * Reports whether a foreign-key value means "no related record". Go models
 * store an unset integer foreign key as 0, so 0 and "0" count as unset.
 */
export function isUnsetForeignKey(val: unknown): boolean {
  return (
    val === null || val === undefined || val === "" || val === 0 || val === "0"
  );
}
