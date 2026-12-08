import { isRetryableError } from "./errors";

export const MAX_QUERY_RETRIES = 1;

export function shouldRetryQuery(
  failureCount: number,
  error: unknown
): boolean {
  if (!isRetryableError(error)) {
    return false;
  }
  return failureCount < MAX_QUERY_RETRIES;
}

export const queryClientDefaultOptions = {
  queries: {
    staleTime: 60 * 1000,
    refetchOnWindowFocus: false,
    retry: shouldRetryQuery,
  },
  mutations: {
    retry: 0,
  },
} as const;
