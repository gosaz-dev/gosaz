import { describe, it, expect } from "vitest";
import {
  parseApiError,
  formatApiError,
  formatApiErrorMessage,
  getApiErrorStatus,
  isRetryableError,
} from "./errors";

describe("parseApiError", () => {
  it("parses nested error shape correctly", () => {
    const error = {
      response: {
        data: {
          error: {
            code: "validation_error",
            message: "validation failed: ...",
            details: {
              email: ["Enter a valid email"],
              non_field_errors: ["..."],
            },
          },
        },
      },
    };

    const info = parseApiError(error, "Default fallback");

    expect(info.fieldErrors.email).toEqual(["Enter a valid email"]);
    expect(info.formErrors).toEqual(["..."]);
    expect(info.message).toBe("validation failed: ...");
    expect(info.code).toBe("validation_error");
  });

  it("parses nested error shape when passed without response wrapper", () => {
    const error = {
      error: {
        code: "validation_error",
        message: "validation failed: ...",
        details: {
          email: ["Enter a valid email"],
          non_field_errors: ["..."],
        },
      },
    };

    const info = parseApiError(error, "Default fallback");

    expect(info.fieldErrors.email).toEqual(["Enter a valid email"]);
    expect(info.formErrors).toEqual(["..."]);
    expect(info.message).toBe("validation failed: ...");
    expect(info.code).toBe("validation_error");
  });

  it("parses legacy top-level {message, details}", () => {
    const error = {
      response: {
        data: {
          code: "legacy_error",
          message: "Legacy error occurred",
          details: {
            username: ["Username is required"],
            non_field_errors: ["Global form issue"],
          },
        },
      },
    };

    const info = parseApiError(error, "Default fallback");

    expect(info.fieldErrors.username).toEqual(["Username is required"]);
    expect(info.formErrors).toEqual(["Global form issue"]);
    expect(info.message).toBe("Legacy error occurred");
    expect(info.code).toBe("legacy_error");
  });

  it("wraps string detail values in an array", () => {
    const error = {
      response: {
        data: {
          error: {
            message: "Invalid input",
            details: {
              email: "Enter a valid email",
              non_field_errors: "Form error message",
            },
          },
        },
      },
    };

    const info = parseApiError(error, "Default fallback");

    expect(info.fieldErrors.email).toEqual(["Enter a valid email"]);
    expect(info.formErrors).toEqual(["Form error message"]);
    expect(info.message).toBe("Invalid input");
  });

  it("skips non-string values and filters non-string elements from detail arrays", () => {
    const error = {
      response: {
        data: {
          error: {
            message: "Invalid input",
            details: {
              email: ["Enter a valid email", 123, null],
              age: 42,
              valid: true,
              extra: { nested: "object" },
              empty: [],
            },
          },
        },
      },
    };

    const info = parseApiError(error, "Default fallback");

    expect(info.fieldErrors.email).toEqual(["Enter a valid email"]);
    expect(info.fieldErrors.age).toBeUndefined();
    expect(info.fieldErrors.valid).toBeUndefined();
    expect(info.fieldErrors.extra).toBeUndefined();
    expect(info.fieldErrors.empty).toBeUndefined();
  });

  it("falls back when axios error has no body and generic status message", () => {
    const error = {
      message: "Request failed with status code 500",
      response: undefined,
    };

    const info = parseApiError(error, "Failed to save changes. Please try again.");

    expect(info.message).toBe("Failed to save changes. Please try again.");
    expect(info.fieldErrors).toEqual({});
    expect(info.formErrors).toEqual([]);
    expect(info.code).toBeUndefined();
  });

  it("falls back when axios error has generic status message and empty response body", () => {
    const error = {
      message: "Request failed with status code 404",
      response: { data: null },
    };

    const info = parseApiError(error, "Custom fallback");

    expect(info.message).toBe("Custom fallback");
    expect(info.fieldErrors).toEqual({});
    expect(info.formErrors).toEqual([]);
  });

  it("returns plain Error message when not an axios generic status code", () => {
    const error = new Error("boom");

    const info = parseApiError(error, "Default fallback");

    expect(info.message).toBe("boom");
    expect(info.fieldErrors).toEqual({});
    expect(info.formErrors).toEqual([]);
    expect(info.code).toBeUndefined();
  });

  it("handles undefined / null / 'x' by returning fallback and empty maps", () => {
    const testCases = [undefined, null, "x", 123, true, () => {}, Symbol("test")];

    for (const input of testCases) {
      const info = parseApiError(input, "Default fallback");

      expect(info.message).toBe("Default fallback");
      expect(info.fieldErrors).toEqual({});
      expect(info.formErrors).toEqual([]);
      expect(info.code).toBeUndefined();
    }
  });

  it("prefers body error message over axios generic message", () => {
    const error = {
      message: "Request failed with status code 400",
      response: {
        data: {
          error: {
            message: "validation failed: password too short",
          },
        },
      },
    };

    const info = parseApiError(error, "Default fallback");

    expect(info.message).toBe("validation failed: password too short");
  });

  it("extracts request_id from body, meta, or X-Request-ID header", () => {
    const fromBody = parseApiError(
      {
        response: {
          data: {
            error: { code: "list_failed", message: "no such table: examples2" },
            request_id: "req-body-123",
          },
        },
      },
      "Fallback"
    );
    expect(fromBody.message).toBe("no such table: examples2");
    expect(fromBody.requestId).toBe("req-body-123");
    expect(formatApiError(fromBody)).toBe(
      "no such table: examples2 (Request ID: req-body-123)"
    );

    const fromRfc7807 = parseApiError(
      {
        response: {
          data: {
            title: "Internal Server Error",
            detail: "Database unavailable",
            meta: { request_id: "req-meta-456" },
          },
        },
      },
      "Fallback"
    );
    expect(fromRfc7807.message).toBe("Database unavailable");
    expect(fromRfc7807.requestId).toBe("req-meta-456");

    const fromHeader = parseApiError(
      {
        response: {
          headers: { "X-Request-ID": "req-hdr-789" },
          data: { error: { message: "Failed to save" } },
        },
      },
      "Fallback"
    );
    expect(fromHeader.requestId).toBe("req-hdr-789");
    expect(
      formatApiErrorMessage(
        {
          response: {
            headers: { "x-request-id": "req-hdr-789" },
            data: { error: { message: "Failed to save" } },
          },
        },
        "Fallback"
      )
    ).toBe("Failed to save (Request ID: req-hdr-789)");
  });

  it("extracts debug stack separately instead of polluting fieldErrors", () => {
    const info = parseApiError(
      {
        response: {
          data: {
            error: {
              code: "list_failed",
              message: "no such table: examples2",
              details: {
                stack: "github.com/gosaz-dev/gosaz/admin/api/rest.handleList\n\tcrud_read_handlers.go:95",
              },
            },
            request_id: "req-dbg-1",
          },
        },
      },
      "Fallback"
    );

    expect(info.fieldErrors).toEqual({});
    expect(info.formErrors).toEqual([]);
    expect(info.stack).toContain("crud_read_handlers.go:95");
    expect(info.requestId).toBe("req-dbg-1");
  });
});

describe("getApiErrorStatus and isRetryableError", () => {
  it("extracts status from axios response or top-level status", () => {
    expect(getApiErrorStatus({ response: { status: 403 } })).toBe(403);
    expect(getApiErrorStatus({ status: 404 })).toBe(404);
    expect(getApiErrorStatus(new Error("boom"))).toBeUndefined();
    expect(getApiErrorStatus(null)).toBeUndefined();
  });

  it("marks 4xx as non-retryable and 5xx/network errors as retryable", () => {
    expect(isRetryableError({ response: { status: 400 } })).toBe(false);
    expect(isRetryableError({ response: { status: 403 } })).toBe(false);
    expect(isRetryableError({ response: { status: 404 } })).toBe(false);
    expect(isRetryableError({ response: { status: 500 } })).toBe(true);
    expect(isRetryableError({ response: { status: 503 } })).toBe(true);
    expect(isRetryableError(new Error("Network Error"))).toBe(true);
  });
});
