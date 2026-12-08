import { useEffect, useRef, useState } from "react";
import { cn } from "../../lib/utils";

export const INVALID_JSON_DRAFT = Symbol("invalid-json-draft");

export interface InvalidJsonDraftValue {
  [INVALID_JSON_DRAFT]: true;
  raw: string;
  error: string;
}

export function isInvalidJsonDraft(val: unknown): val is InvalidJsonDraftValue {
  return (
    typeof val === "object" &&
    val !== null &&
    INVALID_JSON_DRAFT in (val as Record<PropertyKey, unknown>)
  );
}

export function formatJsonDraft(value: unknown): string {
  if (isInvalidJsonDraft(value)) return value.raw;
  if (value === null || value === undefined || value === "") return "";
  if (typeof value === "string") {
    // If a stored JSON value is a plain string (e.g. from JSON.parse('"hello"')),
    // serialize it back to a JSON string literal unless it's already raw draft text.
    return JSON.stringify(value);
  }
  try {
    return JSON.stringify(value, null, 2);
  } catch {
    return String(value);
  }
}

interface JsonFieldEditorProps {
  id: string;
  value: unknown;
  onChange: (val: unknown) => void;
  required?: boolean;
  disabled?: boolean;
  className?: string;
  invalid?: boolean;
  describedBy?: string;
}

/**
 * Edits a JSON field as a local text draft, validates with JSON.parse,
 * emits the parsed JSON value (or null when empty & nullable), and displays
 * parse errors inline without submitting raw JSON strings.
 */
export function JsonFieldEditor({
  id,
  value,
  onChange,
  required = false,
  disabled = false,
  className,
  invalid = false,
  describedBy,
}: JsonFieldEditorProps) {
  const [draft, setDraft] = useState<string>(() => formatJsonDraft(value));
  const [parseError, setParseError] = useState<string | null>(() =>
    isInvalidJsonDraft(value) ? value.error : null
  );
  const lastEmittedRef = useRef<unknown>(value);

  useEffect(() => {
    if (Object.is(value, lastEmittedRef.current)) return;
    lastEmittedRef.current = value;
    setDraft(formatJsonDraft(value));
    setParseError(isInvalidJsonDraft(value) ? value.error : null);
  }, [value]);

  const parseErrorId = parseError ? `${id}-json-error` : undefined;
  const mergedDescribedBy =
    [describedBy, parseErrorId].filter(Boolean).join(" ") || undefined;

  return (
    <div className="space-y-1.5">
      <textarea
        id={id}
        value={draft}
        onChange={(e) => {
          const text = e.target.value;
          setDraft(text);

          if (text.trim() === "") {
            setParseError(null);
            const nextVal = required ? "" : null;
            lastEmittedRef.current = nextVal;
            onChange(nextVal);
            return;
          }

          try {
            const parsed = JSON.parse(text);
            setParseError(null);
            lastEmittedRef.current = parsed;
            onChange(parsed);
          } catch (err) {
            const msg =
              err instanceof Error ? err.message : "Must be valid JSON";
            setParseError(msg);
            const sentinel: InvalidJsonDraftValue = {
              [INVALID_JSON_DRAFT]: true,
              raw: text,
              error: msg,
            };
            lastEmittedRef.current = sentinel;
            onChange(sentinel);
          }
        }}
        className={cn(className)}
        placeholder="{}"
        required={required}
        aria-required={required ? true : undefined}
        aria-invalid={invalid || Boolean(parseError) ? true : undefined}
        aria-describedby={mergedDescribedBy}
        disabled={disabled}
      />
      {parseError && !invalid && (
        <p
          role="alert"
          id={parseErrorId}
          className="text-meta font-medium text-danger"
        >
          Invalid JSON: {parseError}
        </p>
      )}
    </div>
  );
}
