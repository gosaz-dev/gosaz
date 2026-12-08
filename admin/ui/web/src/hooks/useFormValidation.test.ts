import { describe, expect, it } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { useFormValidation } from "./useFormValidation";
import type { FieldMetadata } from "../api/types";

describe("useFormValidation", () => {
  it("does not crash for optional fields with max_length, min_length, email, min_value, or max_value", async () => {
    const fields: FieldMetadata[] = [
      {
        name: "nickname",
        label: "Nickname",
        type: "String",
        widget: "text",
        required: false,
        read_only: false,
        min_length: 2,
        max_length: 10,
      },
      {
        name: "backup_email",
        label: "Backup Email",
        type: "email",
        widget: "email",
        required: false,
        read_only: false,
        max_length: 50,
      },
      {
        name: "discount",
        label: "Discount",
        type: "Int64",
        widget: "number",
        required: false,
        read_only: false,
        min_value: -10,
        max_value: 100,
      },
      {
        name: "ratio",
        label: "Ratio",
        type: "Float64",
        widget: "number",
        required: false,
        read_only: false,
        min_value: -1,
        max_value: 1,
      },
    ];

    const { result } = renderHook(() => {
      const form = useFormValidation({ metadata: { fields } });
      // Subscribe to formState.errors proxy (required by react-hook-form).
      void form.formState.errors;
      return form;
    });

    // Empty optional constrained fields pass
    let valid = false;
    await act(async () => {
      result.current.reset({
        nickname: "",
        backup_email: "",
        discount: null,
        ratio: undefined,
      });
      valid = await result.current.trigger();
    });
    expect(valid).toBe(true);

    // Violating constraints on provided optional values fails
    await act(async () => {
      result.current.setValue("nickname", "way-too-long-nickname");
      result.current.setValue("backup_email", "not-an-email");
      result.current.setValue("discount", 150);
      valid = await result.current.trigger();
    });
    expect(valid).toBe(false);
    expect(result.current.formState.errors.nickname).toBeDefined();
    expect(result.current.formState.errors.backup_email).toBeDefined();
    expect(result.current.formState.errors.discount).toBeDefined();
  });

  it("allows negative numbers on required integer and float fields while rejecting empty values", async () => {
    const fields: FieldMetadata[] = [
      {
        name: "delta",
        label: "Delta",
        type: "Int64",
        widget: "number",
        required: true,
        read_only: false,
      },
      {
        name: "offset",
        label: "Offset",
        type: "Float64",
        widget: "number",
        required: true,
        read_only: false,
      },
    ];

    const { result } = renderHook(() => {
      const form = useFormValidation({ metadata: { fields } });
      // Subscribe to formState.errors proxy (required by react-hook-form).
      void form.formState.errors;
      return form;
    });

    let valid = false;
    await act(async () => {
      result.current.reset({ delta: -42, offset: -3.14 });
      valid = await result.current.trigger();
    });
    expect(valid).toBe(true);

    await act(async () => {
      result.current.reset({ delta: "", offset: null });
      valid = await result.current.trigger();
    });
    expect(valid).toBe(false);
    expect(result.current.formState.errors.delta).toBeDefined();
    expect(result.current.formState.errors.offset).toBeDefined();
  });
});
