import {
  useQuery,
  useMutation,
  useQueryClient,
  keepPreviousData,
} from "@tanstack/react-query";
import type {
  QueryClient,
  UseQueryOptions,
  UseMutationOptions,
} from "@tanstack/react-query";
import { adminAPI } from "../client";
import type {
  Metadata,
  PaginatedResponse,
  ListParams,
  ModelFormData,
  BulkActionRequest,
  BulkActionResponse,
  BulkDeleteResponse,
  SearchRequest,
  SearchResponse,
  AutocompleteResponse,
  MetadataResponse,
  HistoryResponse,
  ActivityParams,
  ActivityResponse,
  SavedView,
  SavedViewRequest,
} from "../types";

// Query keys factory
export const adminKeys = {
  all: ["admin"] as const,
  config: () => [...adminKeys.all, "config"] as const,
  models: () => [...adminKeys.all, "models"] as const,
  model: (model: string) => [...adminKeys.all, "model", model] as const,
  modelMeta: (model: string) => [...adminKeys.model(model), "meta"] as const,
  modelLists: (model: string) => [...adminKeys.model(model), "list"] as const,
  modelList: (model: string, params?: ListParams) =>
    [...adminKeys.modelLists(model), params] as const,
  modelDetail: (model: string, id: string | number) =>
    [...adminKeys.model(model), "detail", id] as const,
  modelHistory: (model: string, id: string | number) =>
    [...adminKeys.model(model), "history", id] as const,
  savedViews: (model: string) =>
    [...adminKeys.model(model), "saved-views"] as const,
  activities: () => [...adminKeys.all, "activity"] as const,
  activity: (params?: ActivityParams) =>
    [...adminKeys.all, "activity", params] as const,
};

// Config hook
export function useConfig(
  options?: Omit<UseQueryOptions<any>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: adminKeys.config(),
    queryFn: () => adminAPI.getConfig(),
    staleTime: Infinity, // Config rarely changes
    ...options,
  });
}

// Models and Plugins metadata hook
export function useMetadata(
  options?: Omit<UseQueryOptions<MetadataResponse>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: adminKeys.models(),
    queryFn: () => adminAPI.getMetadata(),
    ...options,
  });
}

// Models list hook (backward compatibility)
export function useModels(
  options?: Omit<UseQueryOptions<MetadataResponse>, "queryKey" | "queryFn">
) {
  return useMetadata(options);
}

// Model metadata hook
export function useModelMetadata(
  model: string,
  options?: Omit<UseQueryOptions<Metadata>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: adminKeys.modelMeta(model),
    queryFn: () => adminAPI.getModelMetadata(model),
    enabled: !!model,
    staleTime: 5 * 60 * 1000, // 5 minutes
    ...options,
  });
}

// Model list hook
export function useModelList<T = any>(
  model: string,
  params?: ListParams,
  options?: Omit<UseQueryOptions<PaginatedResponse<T>>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: adminKeys.modelList(model, params),
    queryFn: () => adminAPI.listObjects<T>(model, params),
    enabled: !!model,
    placeholderData: keepPreviousData,
    ...options,
  });
}

export function useSavedViews(
  model: string,
  options?: Omit<
    UseQueryOptions<{ views: SavedView[] }>,
    "queryKey" | "queryFn"
  >
) {
  return useQuery({
    queryKey: adminKeys.savedViews(model),
    queryFn: () => adminAPI.listSavedViews(model),
    enabled: !!model,
    ...options,
  });
}

// Merges our cache invalidation with a caller-provided onSuccess.
// (Spreading caller options last would silently drop invalidation.)
function withInvalidation<TData, TError, TVariables>(
  invalidate: () => void,
  options?: UseMutationOptions<TData, TError, TVariables>
): UseMutationOptions<TData, TError, TVariables> {
  const { onSuccess, ...rest } = options ?? {};
  return {
    ...rest,
    onSuccess: (data, variables, onMutateResult, context) => {
      invalidate();
      onSuccess?.(data, variables, onMutateResult, context);
    },
  };
}

function invalidateModelMutationQueries(
  queryClient: QueryClient,
  model: string
) {
  void queryClient.invalidateQueries({ queryKey: adminKeys.model(model) });
  void queryClient.invalidateQueries({ queryKey: adminKeys.models() });
  void queryClient.invalidateQueries({ queryKey: adminKeys.activities() });
}

// Logout mutation (clears local token and query cache even if the request fails).
// The caller's onSettled (typically navigating to /login) runs first and is
// awaited, so mounted queries are gone before the cache is cleared and cannot
// refetch without a token.
export function useLogout(options?: UseMutationOptions<{ message?: string }, Error, void>) {
  const queryClient = useQueryClient();
  const { onSettled, ...rest } = options ?? {};

  return useMutation({
    mutationFn: async () => {
      await queryClient.cancelQueries();
      return adminAPI.logout();
    },
    ...rest,
    onSettled: async (data, error, variables, onMutateResult, context) => {
      try {
        await onSettled?.(data, error, variables, onMutateResult, context);
      } finally {
        queryClient.clear();
      }
    },
  });
}

export function useDeleteSavedView(
  model: string,
  options?: UseMutationOptions<void, Error, string>
) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => adminAPI.deleteSavedView(model, id),
    ...withInvalidation(
      () =>
        queryClient.invalidateQueries({
          queryKey: adminKeys.savedViews(model),
        }),
      options
    ),
  });
}
export function useSaveSavedView(
  model: string,
  options?: UseMutationOptions<SavedView, Error, SavedViewRequest>
) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (request: SavedViewRequest) =>
      adminAPI.saveSavedView(model, request),
    ...withInvalidation(
      () =>
        queryClient.invalidateQueries({
          queryKey: adminKeys.savedViews(model),
        }),
      options
    ),
  });
}

// Model detail hook
export function useModelDetail<T = any>(
  model: string,
  id: string | number,
  options?: Omit<UseQueryOptions<T>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: adminKeys.modelDetail(model, id),
    queryFn: () => adminAPI.getObject<T>(model, id),
    enabled: !!model && !!id,
    ...options,
  });
}

// Model history hook
export function useModelHistory(
  model: string,
  id: string | number,
  options?: Omit<UseQueryOptions<HistoryResponse>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: adminKeys.modelHistory(model, id),
    queryFn: () => adminAPI.getHistory(model, id),
    enabled: !!model && !!id,
    ...options,
  });
}

// Create object mutation
export function useCreateObject<T = any>(
  model: string,
  options?: UseMutationOptions<T, Error, ModelFormData>
) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: ModelFormData) => adminAPI.createObject<T>(model, data),
    ...withInvalidation(
      () => invalidateModelMutationQueries(queryClient, model),
      options
    ),
  });
}

// Update object mutation
export function useUpdateObject<T = any>(
  model: string,
  options?: UseMutationOptions<
    T,
    Error,
    { id: string | number; data: Partial<ModelFormData> }
  >
) {
  const queryClient = useQueryClient();

  const { onSuccess, ...restOptions } = options ?? {};
  return useMutation({
    mutationFn: ({
      id,
      data,
    }: {
      id: string | number;
      data: Partial<ModelFormData>;
    }) => adminAPI.updateObject<T>(model, id, data),
    ...restOptions,
    onSuccess: (data, variables, onMutateResult, context) => {
      queryClient.invalidateQueries({
        queryKey: adminKeys.modelDetail(model, variables.id),
      });
      invalidateModelMutationQueries(queryClient, model);
      onSuccess?.(data, variables, onMutateResult, context);
    },
  });
}

// Delete object mutation
export function useDeleteObject(
  model: string,
  options?: UseMutationOptions<void, Error, string | number>
) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string | number) => adminAPI.deleteObject(model, id),
    ...withInvalidation(
      () => invalidateModelMutationQueries(queryClient, model),
      options
    ),
  });
}

// Bulk delete mutation (207-aware: partial failures surface in data)
export function useBulkDelete(
  model: string,
  options?: UseMutationOptions<BulkDeleteResponse, Error, (string | number)[]>
) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (ids: (string | number)[]) => adminAPI.bulkDelete(model, ids),
    ...options,
    onSuccess: async (...args) => {
      // Invalidation can reuse a list's initial fetch, which may have read
      // the rows before the deletion. Discard that fetch before refetching.
      await queryClient.cancelQueries({ queryKey: adminKeys.modelLists(model) });
      invalidateModelMutationQueries(queryClient, model);
      return options?.onSuccess?.(...args);
    },
  });
}

// Execute action mutation
export function useExecuteAction(
  model: string,
  action: string,
  options?: UseMutationOptions<BulkActionResponse, Error, BulkActionRequest>
) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (request: BulkActionRequest) =>
      adminAPI.executeAction(model, action, request),
    ...withInvalidation(
      () => invalidateModelMutationQueries(queryClient, model),
      options
    ),
  });
}

// Global search hook
export function useGlobalSearch(
  request: SearchRequest,
  options?: Omit<UseQueryOptions<SearchResponse>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: [...adminKeys.all, "search", request],
    queryFn: () => adminAPI.globalSearch(request),
    enabled: !!request.query && request.query.length > 0,
    ...options,
  });
}

// Global activity hook
export function useActivity(
  params?: ActivityParams,
  options?: Omit<UseQueryOptions<ActivityResponse>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: adminKeys.activity(params),
    queryFn: () => adminAPI.getActivity(params),
    ...options,
  });
}

// Autocomplete hook
export function useAutocomplete(
  model: string,
  field: string,
  query: string,
  options?: Omit<UseQueryOptions<AutocompleteResponse>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: [...adminKeys.model(model), "autocomplete", field, query],
    queryFn: () => adminAPI.autocomplete(model, field, query),
    enabled: !!model && !!field && query.length > 0,
    staleTime: 30 * 1000, // 30 seconds
    ...options,
  });
}
