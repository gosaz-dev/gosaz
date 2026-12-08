import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { adminAPI } from "../../api/client";
import { FieldRenderer } from "./FieldRenderer";
import type { FieldMetadata } from "../../api/types";
import { GosazAdmin, clearRegisteredFieldEditors } from "../../lib/extensions/api";

describe("FieldRenderer", () => {
  const uploadUnsupportedField: FieldMetadata = {
    name: "avatar",
    type: "file",
    label: "Avatar",
    required: false,
    read_only: false,
    widget: "file",
    upload_supported: false,
  };

  const charField: FieldMetadata = {
    name: "title",
    type: "string",
    label: "Title",
    required: false,
    read_only: false,
    widget: "text",
  };

  it("renders the note and no input/textbox when upload_supported is false", () => {
    const onChange = vi.fn();
    const { container } = render(
      <FieldRenderer
        field={uploadUnsupportedField}
        value=""
        onChange={onChange}
        mode="edit"
      />
    );

    expect(
      screen.getByText(
        "File uploads are not supported by the admin. Set this value in code or through your own upload endpoint."
      )
    ).toBeInTheDocument();
    expect(screen.getByText("—")).toBeInTheDocument();
    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
    expect(container.querySelector("input")).toBeNull();
    expect(onChange).not.toHaveBeenCalled();
  });

  it("renders existing value as plain read-only text when upload_supported is false", () => {
    const onChange = vi.fn();
    const { container } = render(
      <FieldRenderer
        field={uploadUnsupportedField}
        value="documents/spec.pdf"
        onChange={onChange}
        mode="edit"
      />
    );

    expect(screen.getByText("documents/spec.pdf")).toBeInTheDocument();
    expect(
      screen.getByText(
        "File uploads are not supported by the admin. Set this value in code or through your own upload endpoint."
      )
    ).toBeInTheDocument();
    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
    expect(container.querySelector("input")).toBeNull();
    expect(onChange).not.toHaveBeenCalled();
  });

  it("renders an input for a char field without upload_supported flag", () => {
    const onChange = vi.fn();
    const { container } = render(
      <FieldRenderer
        field={charField}
        value="Initial Title"
        onChange={onChange}
        mode="edit"
      />
    );

    const input = screen.getByRole("textbox");
    expect(input).toBeInTheDocument();
    expect(container.querySelector("input")).toBeInTheDocument();
    expect(
      screen.queryByText(
        "File uploads are not supported by the admin. Set this value in code or through your own upload endpoint."
      )
    ).not.toBeInTheDocument();
  });

  it("emits an integer related ID and clears an optional relation", () => {
    const onChange = vi.fn();
    render(
      <FieldRenderer
        field={{ ...charField, name: "owner_id", label: "Owner", type: "int64", widget: "raw_id" }}
        value="9007199254740993"
        onChange={onChange}
        mode="edit"
      />
    );

    const input = screen.getByDisplayValue("9007199254740993");
    fireEvent.change(input, { target: { value: "42" } });
    expect(onChange).toHaveBeenLastCalledWith(42);
    fireEvent.change(input, { target: { value: "" } });
    expect(onChange).toHaveBeenLastCalledWith(null);
  });

  it("waits for a search term before requesting autocomplete suggestions", async () => {
    const autocomplete = vi.spyOn(adminAPI, "autocomplete").mockResolvedValue({
      results: [{ value: 42, label: "Ada Lovelace" }],
    });
    try {
      const onChange = vi.fn();
      render(
        <FieldRenderer
          field={{ ...charField, name: "owner_id", label: "Owner", type: "foreign_key", widget: "autocomplete" }}
          relation={{ related_model: "users" }}
          value={null}
          onChange={onChange}
          mode="create"
        />
      );
      fireEvent.click(screen.getByRole("combobox"));
      expect(screen.getByText("Type to search.")).toBeInTheDocument();
      expect(autocomplete).not.toHaveBeenCalled();
      fireEvent.change(screen.getByPlaceholderText("Search..."), { target: { value: "Ada" } });
      fireEvent.click(await screen.findByRole("option", { name: "Ada Lovelace" }));
      expect(autocomplete).toHaveBeenCalledExactlyOnceWith("users", "", "Ada", 10);
      expect(onChange).toHaveBeenCalledWith(42);
    } finally {
      autocomplete.mockRestore();
    }
  });

  it("renders a registered custom extension field editor when available", () => {
    GosazAdmin.registerFieldEditor(
      { model: "products", field: "tags" },
      ({ value }) => <div data-testid="custom-tags-editor">Tags: {String(value)}</div>
    );

    const tagField: FieldMetadata = {
      name: "tags",
      type: "string",
      label: "Tags",
      required: false,
      read_only: false,
    };

    render(
      <FieldRenderer
        field={tagField}
        value="electronics, computers"
        onChange={vi.fn()}
        mode="edit"
        metadata={{ name: "products" } as any}
      />
    );

    expect(screen.getByTestId("custom-tags-editor")).toBeInTheDocument();
    expect(screen.getByText("Tags: electronics, computers")).toBeInTheDocument();
    clearRegisteredFieldEditors();
  });

  it("renders zero times as empty, formats date inputs as YYYY-MM-DD, sets step=1 on datetime-local, and emits null on clear for nullable dates", () => {
    const onDateChange = vi.fn();
    const { rerender } = render(
      <FieldRenderer
        field={{ ...charField, name: "dob", label: "DOB", type: "Date", widget: "date", required: false }}
        value="0001-01-01T00:00:00Z"
        onChange={onDateChange}
        mode="edit"
      />
    );
    const dateInput = document.getElementById("dob") as HTMLInputElement;
    expect(dateInput.value).toBe("");

    rerender(
      <FieldRenderer
        field={{ ...charField, name: "dob", label: "DOB", type: "Date", widget: "date", required: false }}
        value="1990-05-14T00:00:00Z"
        onChange={onDateChange}
        mode="edit"
      />
    );
    expect(dateInput.value).toBe("1990-05-14");
    fireEvent.change(dateInput, { target: { value: "" } });
    expect(onDateChange).toHaveBeenLastCalledWith(null);

    const onDateTimeChange = vi.fn();
    render(
      <FieldRenderer
        field={{ ...charField, name: "last_login_at", label: "Last Login", type: "DateTime", widget: "datetime", required: false }}
        value="2026-09-19T14:30:05Z"
        onChange={onDateTimeChange}
        mode="edit"
      />
    );
    const dtInput = document.getElementById("last_login_at") as HTMLInputElement;
    expect(dtInput).toHaveAttribute("step", "1");
    expect(dtInput.value).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}$/);
    fireEvent.change(dtInput, { target: { value: "" } });
    expect(onDateTimeChange).toHaveBeenLastCalledWith(null);
  });

  it("edits JSON as text draft, emits parsed JSON value or null when empty, and shows parse errors", () => {
    const onChange = vi.fn();
    const jsonField: FieldMetadata = {
      name: "payload",
      type: "JSON",
      label: "Payload",
      required: false,
      read_only: false,
      widget: "json",
    };

    render(
      <FieldRenderer
        field={jsonField}
        value={{ a: 1 }}
        onChange={onChange}
        mode="edit"
      />
    );

    const textarea = document.getElementById("payload") as HTMLTextAreaElement;
    expect(JSON.parse(textarea.value)).toEqual({ a: 1 });

    // Valid array emits parsed array, not a raw string
    fireEvent.change(textarea, { target: { value: '["x", 2]' } });
    expect(onChange).toHaveBeenLastCalledWith(["x", 2]);
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();

    // Invalid JSON displays parse error under the field and sets aria-invalid
    fireEvent.change(textarea, { target: { value: "{invalid" } });
    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(textarea).toHaveAttribute("aria-invalid", "true");

    // Clearing nullable JSON emits null
    fireEvent.change(textarea, { target: { value: "" } });
    expect(onChange).toHaveBeenLastCalledWith(null);
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("handles optional number clearing to null, never emits NaN, keeps large int64 and decimal as strings", () => {
    const onIntChange = vi.fn();
    render(
      <FieldRenderer
        field={{ ...charField, name: "big_id", label: "Big ID", type: "Int64", widget: "number", required: false }}
        value={42}
        onChange={onIntChange}
        mode="edit"
      />
    );
    const intInput = document.getElementById("big_id") as HTMLInputElement;
    fireEvent.change(intInput, { target: { value: "" } });
    expect(onIntChange).toHaveBeenLastCalledWith(null);

    fireEvent.change(intInput, { target: { value: "9007199254740993" } });
    expect(onIntChange).toHaveBeenLastCalledWith("9007199254740993");

    fireEvent.change(intInput, { target: { value: "abc" } });
    expect(Number.isNaN(onIntChange.mock.calls.at(-1)?.[0])).toBe(false);

    const onDecChange = vi.fn();
    render(
      <FieldRenderer
        field={{ ...charField, name: "price", label: "Price", type: "Decimal", widget: "number", required: false }}
        value="19.90"
        onChange={onDecChange}
        mode="edit"
      />
    );
    const decInput = document.getElementById("price") as HTMLInputElement;
    fireEvent.change(decInput, { target: { value: "12345678901234567890.50" } });
    expect(onDecChange).toHaveBeenLastCalledWith("12345678901234567890.50");
    fireEvent.change(decInput, { target: { value: "" } });
    expect(onDecChange).toHaveBeenLastCalledWith(null);
  });

  it("tolerates null M2M items and resolves labels for selected primitive IDs", async () => {
    const getObjectSpy = vi
      .spyOn(adminAPI, "getObject")
      .mockResolvedValue({ id: 7, name: "Featured Tag" });
    try {
      const onChange = vi.fn();
      render(
        <FieldRenderer
          field={{
            ...charField,
            name: "tags",
            label: "Tags",
            type: "many_to_many",
            widget: "autocomplete",
          }}
          relation={{ type: "many_to_many", related_model: "tags" }}
          value={[null, 7]}
          onChange={onChange}
          mode="edit"
        />
      );

      expect(await screen.findByText("Featured Tag")).toBeInTheDocument();
      expect(getObjectSpy).toHaveBeenCalledWith("tags", 7);
    } finally {
      getObjectSpy.mockRestore();
    }
  });

  it("R11: passes aria-invalid, aria-describedby, aria-required to controls and forwards readOnly to custom editors", () => {
    const customSpy = vi.fn(({ readOnly }: any) => (
      <div data-testid="custom-ro">{String(readOnly)}</div>
    ));
    GosazAdmin.registerFieldEditor({ model: "products", field: "custom_code" }, customSpy);

    try {
      render(
        <div>
          <FieldRenderer
            field={{ ...charField, name: "title", required: true }}
            value=""
            onChange={vi.fn()}
            mode="edit"
            invalid={true}
            describedBy="title-error title-help"
          />
          <FieldRenderer
            field={{ ...charField, name: "custom_code", label: "Custom" }}
            value="ABC"
            onChange={vi.fn()}
            mode="edit"
            metadata={{ name: "products" } as any}
            readOnly={true}
          />
        </div>
      );

      const input = document.getElementById("title") as HTMLInputElement;
      expect(input).toHaveAttribute("aria-invalid", "true");
      expect(input).toHaveAttribute("aria-describedby", "title-error title-help");
      expect(input).toHaveAttribute("aria-required", "true");

      expect(screen.getByTestId("custom-ro")).toHaveTextContent("true");
    } finally {
      clearRegisteredFieldEditors();
    }
  });
});
