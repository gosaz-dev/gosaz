import { describe, expect, it, vi } from "vitest";
import { QueryClient } from "@tanstack/react-query";
import { shouldRetryQuery, queryClientDefaultOptions } from "./queryPolicy";

describe("shouldRetryQuery", () => {
  it("never retries 4xx client errors", () => {
    for (const status of [400, 401, 403, 404, 422, 499]) {
      const axiosError = {
        isAxiosError: true,
        response: { status, data: { message: "client error" } },
      };
      expect(shouldRetryQuery(0, axiosError)).toBe(false);
      expect(shouldRetryQuery(1, axiosError)).toBe(false);
    }
  });

  it("retries 5xx errors at most once", () => {
    for (const status of [500, 502, 503, 504]) {
      const axiosError = {
        isAxiosError: true,
        response: { status, data: { message: "server error" } },
      };
      expect(shouldRetryQuery(0, axiosError)).toBe(true);
      expect(shouldRetryQuery(1, axiosError)).toBe(false);
      expect(shouldRetryQuery(2, axiosError)).toBe(false);
    }
  });

  it("retries network errors without response status at most once", () => {
    const networkError = new Error("Network Error");
    expect(shouldRetryQuery(0, networkError)).toBe(true);
    expect(shouldRetryQuery(1, networkError)).toBe(false);
  });

  it("preserves staleTime, refetchOnWindowFocus, and disables mutation retries", () => {
    expect(queryClientDefaultOptions.queries.staleTime).toBe(60 * 1000);
    expect(queryClientDefaultOptions.queries.refetchOnWindowFocus).toBe(false);
    expect(queryClientDefaultOptions.queries.retry).toBe(shouldRetryQuery);
    expect(queryClientDefaultOptions.mutations.retry).toBe(0);
  });

  it("applies policy in a QueryClient: 0 retries for 404 and 1 retry for 500", async () => {
    const client = new QueryClient({
      defaultOptions: {
        ...queryClientDefaultOptions,
        queries: {
          ...queryClientDefaultOptions.queries,
          retryDelay: 0,
        },
      },
    });

    const fn404 = vi.fn().mockRejectedValue({
      response: { status: 404, data: { message: "Not found" } },
    });
    await expect(
      client.fetchQuery({ queryKey: ["test-404"], queryFn: fn404 })
    ).rejects.toBeDefined();
    expect(fn404).toHaveBeenCalledTimes(1);

    const fn500 = vi.fn().mockRejectedValue({
      response: { status: 500, data: { message: "Server exploded" } },
    });
    await expect(
      client.fetchQuery({ queryKey: ["test-500"], queryFn: fn500 })
    ).rejects.toBeDefined();
    expect(fn500).toHaveBeenCalledTimes(2);
  });
});
