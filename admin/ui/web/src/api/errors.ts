export interface ApiErrorInfo {
  code?: string;
  message: string;
  requestId?: string;
  stack?: string;
  fieldErrors: Record<string, string[]>;
  formErrors: string[];
}

function isObject(val: unknown): val is Record<string, unknown> {
  return typeof val === "object" && val !== null;
}

function nonEmptyString(val: unknown): string | undefined {
  if (typeof val === "string") {
    const trimmed = val.trim();
    if (trimmed !== "") {
      return trimmed;
    }
  }
  return undefined;
}

function extractHeaderRequestId(error: Record<string, unknown>): string | undefined {
  if (!("response" in error) || !isObject(error.response)) {
    return undefined;
  }
  const headers = error.response.headers;
  if (!headers) {
    return undefined;
  }
  if (typeof (headers as { get?: unknown }).get === "function") {
    const val = (headers as { get: (name: string) => unknown }).get("x-request-id");
    const found = nonEmptyString(val);
    if (found) return found;
  }
  if (isObject(headers)) {
    for (const [k, v] of Object.entries(headers)) {
      if (k.toLowerCase() === "x-request-id") {
        const found = nonEmptyString(v);
        if (found) return found;
      }
    }
  }
  return undefined;
}

export function getApiErrorStatus(error: unknown): number | undefined {
  if (!isObject(error)) return undefined;
  if (
    "response" in error &&
    isObject(error.response) &&
    typeof error.response.status === "number"
  ) {
    return error.response.status;
  }
  if ("status" in error && typeof error.status === "number") {
    return error.status;
  }
  return undefined;
}

export function isClientErrorStatus(status: number | undefined): boolean {
  return status !== undefined && status >= 400 && status < 500;
}

export function isRetryableError(error: unknown): boolean {
  return !isClientErrorStatus(getApiErrorStatus(error));
}

export function formatApiError(info: Pick<ApiErrorInfo, "message" | "requestId">): string {
  if (info.requestId) {
    return `${info.message} (Request ID: ${info.requestId})`;
  }
  return info.message;
}

export function formatApiErrorMessage(error: unknown, fallback: string): string {
  return formatApiError(parseApiError(error, fallback));
}

export function parseApiError(error: unknown, fallback: string): ApiErrorInfo {
  try {
    if (!isObject(error)) {
      return {
        message: fallback,
        fieldErrors: {},
        formErrors: [],
      };
    }

    const responseData =
      "response" in error && isObject(error.response) && "data" in error.response
        ? error.response.data
        : undefined;

    const body =
      responseData !== undefined
        ? responseData
        : "error" in error || "details" in error || "detail" in error || "request_id" in error
          ? error
          : undefined;

    let code: string | undefined;
    if (isObject(body)) {
      if (isObject(body.error) && typeof body.error.code === "string") {
        code = body.error.code;
      } else if (typeof body.code === "string") {
        code = body.code;
      }
    }

    let requestId: string | undefined;
    if (isObject(body)) {
      requestId =
        nonEmptyString(body.request_id) ??
        (isObject(body.meta) ? nonEmptyString(body.meta.request_id) : undefined) ??
        (isObject(body.error) ? nonEmptyString(body.error.request_id) : undefined);
    }
    if (!requestId) {
      requestId =
        nonEmptyString(error.requestId) ??
        nonEmptyString(error.request_id) ??
        extractHeaderRequestId(error);
    }

    let message: string | undefined;
    if (isObject(body)) {
      if (
        isObject(body.error) &&
        typeof body.error.message === "string" &&
        body.error.message.trim() !== ""
      ) {
        message = body.error.message;
      } else if (
        typeof body.detail === "string" &&
        body.detail.trim() !== ""
      ) {
        message = body.detail;
      } else if (
        typeof body.message === "string" &&
        body.message.trim() !== ""
      ) {
        message = body.message;
      } else if (
        typeof body.title === "string" &&
        body.title.trim() !== ""
      ) {
        message = body.title;
      }
    }

    if (!message) {
      if (
        "message" in error &&
        typeof error.message === "string" &&
        error.message.trim() !== ""
      ) {
        const isAxiosGeneric = /^Request failed with status code \d+$/i.test(
          error.message.trim()
        );
        if (!isAxiosGeneric) {
          message = error.message;
        }
      }
    }

    if (!message) {
      message = fallback;
    }

    let details: unknown;
    if (isObject(body)) {
      if (isObject(body.error) && "details" in body.error) {
        details = body.error.details;
      } else if ("details" in body) {
        details = body.details;
      }
    }

    const fieldErrors: Record<string, string[]> = {};
    const formErrors: string[] = [];
    let stack: string | undefined;

    if (isObject(details) && !Array.isArray(details)) {
      for (const [key, val] of Object.entries(details)) {
        if (key === "stack" && typeof val === "string") {
          stack = val;
          continue;
        }
        let strings: string[] = [];
        if (Array.isArray(val)) {
          strings = val.filter(
            (item): item is string => typeof item === "string"
          );
        } else if (typeof val === "string") {
          strings = [val];
        } else {
          continue;
        }

        if (strings.length === 0) {
          continue;
        }

        if (key === "non_field_errors") {
          formErrors.push(...strings);
        } else {
          fieldErrors[key] = strings;
        }
      }
    }

    const result: ApiErrorInfo = {
      message,
      fieldErrors,
      formErrors,
    };

    if (code !== undefined) {
      result.code = code;
    }
    if (requestId !== undefined) {
      result.requestId = requestId;
    }
    if (stack !== undefined) {
      result.stack = stack;
    }

    return result;
  } catch {
    return {
      message: fallback,
      fieldErrors: {},
      formErrors: [],
    };
  }
}
