import { describe, expect, it } from "vitest";
import { fieldTypeKind, isUnsetForeignKey } from "./field-types";

describe("fieldTypeKind", () => {
  it("normalizes PascalCase backend field types", () => {
    expect(fieldTypeKind("Int64")).toBe("integer");
    expect(fieldTypeKind("Int32")).toBe("integer");
    expect(fieldTypeKind("Float64")).toBe("float");
    expect(fieldTypeKind("Decimal")).toBe("float");
    expect(fieldTypeKind("Bool")).toBe("boolean");
    expect(fieldTypeKind("String")).toBe("text");
    expect(fieldTypeKind("Text")).toBe("text");
    expect(fieldTypeKind("Time")).toBe("datetime");
    expect(fieldTypeKind("Date")).toBe("date");
    expect(fieldTypeKind("DateTime")).toBe("datetime");
    expect(fieldTypeKind("JSON")).toBe("json");
  });

  it("normalizes lowercase and mixed-case aliases from resolve-field-kind", () => {
    for (const t of [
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
      "INTEGER",
    ]) {
      expect(fieldTypeKind(t)).toBe("integer");
    }

    for (const t of [
      "float",
      "float32",
      "float64",
      "double",
      "decimal",
      "numeric",
      "number",
      "FLOAT32",
    ]) {
      expect(fieldTypeKind(t)).toBe("float");
    }

    for (const t of ["boolean", "bool", "BOOLEAN"]) {
      expect(fieldTypeKind(t)).toBe("boolean");
    }

    expect(fieldTypeKind("date")).toBe("date");
    expect(fieldTypeKind("DATE")).toBe("date");

    for (const t of ["datetime", "datetime-local", "timestamp", "timestamptz", "time"]) {
      expect(fieldTypeKind(t)).toBe("datetime");
    }

    for (const t of ["json", "jsonb", "object", "dict", "map", "JSONB"]) {
      expect(fieldTypeKind(t)).toBe("json");
    }

    for (const t of ["string", "text", "textarea", "rich_text", "email", "url", "tel", "phone", "password"]) {
      expect(fieldTypeKind(t)).toBe("text");
    }
  });

  it("returns 'other' for missing, empty, or non-primitive types", () => {
    expect(fieldTypeKind(undefined)).toBe("other");
    expect(fieldTypeKind("")).toBe("other");
    expect(fieldTypeKind("   ")).toBe("other");
    expect(fieldTypeKind("choice")).toBe("other");
    expect(fieldTypeKind("relation")).toBe("other");
    expect(fieldTypeKind("date_range")).toBe("other");
    expect(fieldTypeKind("foreign_key")).toBe("other");
    expect(fieldTypeKind("custom_unknown")).toBe("other");
  });
});

describe("isUnsetForeignKey", () => {
  it("treats null, empty and zero ids as unset", () => {
    for (const v of [null, undefined, "", 0, "0"]) {
      expect(isUnsetForeignKey(v)).toBe(true);
    }
  });

  it("keeps real ids", () => {
    for (const v of [1, "7", "abc", -1]) {
      expect(isUnsetForeignKey(v)).toBe(false);
    }
  });
});
