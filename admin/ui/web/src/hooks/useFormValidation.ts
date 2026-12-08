import { useMemo } from "react";
import { z, type ZodType } from "zod";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import type { FieldMetadata } from "../api/types";

export interface UseFormValidationOptions {
  metadata: {
    fields: FieldMetadata[];
  };
  mode?: "onChange" | "onBlur" | "onSubmit" | "onTouched";
}

function buildNumericSchema(field: FieldMetadata, isInt: boolean): ZodType<any> {
  const label = field.label || field.name;
  let base = z.number({
    error: `${label} must be a valid number`,
  });

  if (isInt) {
    base = base.int(`${label} must be an integer`);
  }
  if (field.min_value !== undefined && field.min_value !== null && field.min_value !== "") {
    base = base.min(Number(field.min_value));
  }
  if (field.max_value !== undefined && field.max_value !== null && field.max_value !== "") {
    base = base.max(Number(field.max_value));
  }

  const coerce = (val: unknown) => {
    if (val === "" || val === null || val === undefined) {
      return undefined;
    }
    if (typeof val === "number") {
      return Number.isNaN(val) ? val : val;
    }
    if (typeof val === "string") {
      const trimmed = val.trim();
      if (trimmed === "") return undefined;
      const num = Number(trimmed);
      return Number.isFinite(num) ? num : val;
    }
    return val;
  };

  if (field.required) {
    return z.preprocess(
      coerce,
      z
        .number({
          error: (issue) =>
            issue.input === undefined
              ? `${label} is required`
              : `${label} must be a valid number`,
        })
        .pipe(base)
    );
  }

  return z.preprocess(coerce, base.optional().nullable());
}

export function buildFieldValidator(field: FieldMetadata): ZodType<any> {
  const label = field.label || field.name;
  const fieldType = String(field.type ?? "").toLowerCase();

  switch (fieldType) {
    case "string":
    case "text":
    case "email": {
      let base = z.string();
      if (field.required) {
        base = base.min(1, `${label} is required`);
      }
      if (field.min_length !== undefined) {
        base = base.min(
          field.min_length,
          `Minimum length is ${field.min_length}`
        );
      }
      if (field.max_length !== undefined) {
        base = base.max(
          field.max_length,
          `Maximum length is ${field.max_length}`
        );
      }
      if (fieldType === "email") {
        base = base.email("Invalid email address");
      }
      if (field.required) {
        return base;
      }
      return z.union([z.literal(""), base]).optional().nullable();
    }

    case "integer":
    case "int":
    case "int8":
    case "int16":
    case "int32":
    case "int64":
    case "uint":
    case "uint8":
    case "uint16":
    case "uint32":
    case "uint64":
      return buildNumericSchema(field, true);

    case "float":
    case "float32":
    case "float64":
    case "double":
    case "decimal":
    case "numeric":
    case "number":
      return buildNumericSchema(field, false);

    case "boolean":
    case "bool": {
      const base = z.coerce.boolean();
      return field.required ? base : base.optional().nullable();
    }

    case "date":
    case "datetime":
    case "time":
    case "timestamp":
    case "timestamptz": {
      let base = z.string();
      if (field.required) {
        base = base.min(1, `${label} is required`);
        return base;
      }
      return base.optional().nullable();
    }

    case "foreign_key":
    case "foreignkey":
    case "fk":
    case "one_to_one":
    case "onetoone":
    case "relation": {
      const base = z.union([z.string(), z.number()]);
      if (field.required) {
        return base.refine((val) => val !== "", {
          message: `${label} is required`,
        });
      }
      return base.optional().nullable();
    }

    case "many_to_many":
    case "manytomany":
    case "m2m":
    case "array": {
      const base = z.array(z.any());
      return field.required ? base : base.optional().nullable();
    }

    case "json":
    case "jsonb":
      return z.any();

    default:
      return z.string().optional().nullable();
  }
}

export function useFormValidation(options: UseFormValidationOptions) {
  const { metadata, mode = "onChange" } = options;

  const schema = useMemo(() => {
    const shape: Record<string, ZodType<any>> = {};

    for (const field of metadata.fields) {
      if (field.read_only) continue;
      shape[field.name] = buildFieldValidator(field);
    }

    return z.object(shape);
  }, [metadata.fields]);

  const form = useForm({
    resolver: zodResolver(schema),
    mode,
  });

  return form;
}

export function getFieldError(form: any, fieldName: string): string | undefined {
  const error = form.formState.errors[fieldName];
  if (error) {
    if (typeof error.message === "string") {
      return error.message;
    }
    return `${fieldName} is invalid`;
  }
  return undefined;
}

export function hasFieldError(form: any, fieldName: string): boolean {
  return !!form.formState.errors[fieldName];
}
