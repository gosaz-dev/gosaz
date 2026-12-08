import { render } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import {
  formatJsonDraft,
  INVALID_JSON_DRAFT,
  JsonFieldEditor,
} from "./JsonFieldEditor";

describe("formatJsonDraft", () => {
  it("formats an empty JSON string as a JSON string literal", () => {
    expect(formatJsonDraft("")).toBe('""');
  });

  it("formats null and undefined as an empty draft", () => {
    expect(formatJsonDraft(null)).toBe("");
    expect(formatJsonDraft(undefined)).toBe("");
  });

  it("formats non-empty strings, objects, and invalid drafts as expected", () => {
    expect(formatJsonDraft("hello")).toBe('"hello"');
    expect(formatJsonDraft({ a: 1 })).toBe('{\n  "a": 1\n}');
    expect(
      formatJsonDraft({
        [INVALID_JSON_DRAFT]: true,
        raw: "{bad",
        error: "Unexpected token",
      })
    ).toBe("{bad");
  });
});

describe("JsonFieldEditor", () => {
  it("renders a stored empty JSON string as '\"\"' in the textarea", () => {
    const { container } = render(
      <JsonFieldEditor id="payload" value="" onChange={vi.fn()} />
    );
    const textarea = container.querySelector("textarea") as HTMLTextAreaElement;
    expect(textarea.value).toBe('""');
  });
});
