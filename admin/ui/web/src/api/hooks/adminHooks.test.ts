import { createElement, type ReactNode } from "react";
import { describe, expect, it, vi, beforeEach } from "vitest";
import { renderHook, act, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  useUpdateObject,
  useCreateObject,
  useDeleteObject,
  useBulkDelete,
  useExecuteAction,
  useLogout,
  useModelList,
  useModels,
  useActivity,
  adminKeys,
} from "./adminHooks";
import { adminAPI } from "../client";

vi.mock("../client", () => ({
  adminAPI: {
    updateObject: vi.fn(),
    createObject: vi.fn(),
    deleteObject: vi.fn(),
    bulkDelete: vi.fn(),
    executeAction: vi.fn(),
    logout: vi.fn(),
    listObjects: vi.fn(),
    getMetadata: vi.fn(),
    getActivity: vi.fn(),
  },
}));

describe("adminHooks mutation callbacks", () => {
  let queryClient: QueryClient;

  beforeEach(() => {
    vi.clearAllMocks();
    queryClient = new QueryClient({
      defaultOptions: {
        queries: { retry: false },
        mutations: { retry: false },
      },
    });
  });

  const createWrapper = () => {
    return ({ children }: { children: ReactNode }) =>
      createElement(QueryClientProvider, { client: queryClient }, children);
  };

  it("refreshes a searched list whose first request started before a partial bulk delete", async () => {
    const parent = { id: 1 };
    const child = { id: 2, parent_id: parent.id };
    const loose = { id: 3 };
    const staleList = { count: 3, page: 1, page_size: 20, total_pages: 1, results: [parent, child, loose] };
    const refreshedList = { ...staleList, count: 2, results: [parent, child] };
    let finishInitialList!: (value: typeof staleList) => void;
    vi.mocked(adminAPI.listObjects)
      .mockImplementationOnce(() => new Promise((resolve) => { finishInitialList = resolve; }))
      .mockResolvedValueOnce(refreshedList);
    vi.mocked(adminAPI.bulkDelete).mockResolvedValue({
      deleted: 1,
      errors: [{ index: 0, code: "in_use", message: "Other records still refer to this record" }],
    });

    const { result } = renderHook(() => ({
      list: useModelList("categories", { search: "fixture" }),
      deletion: useBulkDelete("categories"),
    }), { wrapper: createWrapper() });

    expect(adminAPI.listObjects).toHaveBeenCalledTimes(1);
    expect(result.current.list.isLoading).toBe(true);

    await act(async () => {
      await result.current.deletion.mutateAsync([parent.id, loose.id]);
      finishInitialList(staleList);
    });

    await waitFor(() => expect(result.current.list.data).toEqual(refreshedList));
  });

  it("forwards all 4 arguments to onSuccess in useUpdateObject (including onMutateResult and context)", async () => {
    const invalidateQueriesSpy = vi.spyOn(queryClient, "invalidateQueries");
    const resolvedData = { id: 42, title: "Updated Item" };
    const variables = { id: 42, data: { title: "Updated Item" } };
    const onMutate = vi.fn().mockReturnValue({ tag: "m" });
    const onSuccess = vi.fn();

    vi.mocked(adminAPI.updateObject).mockResolvedValue(resolvedData);

    const { result } = renderHook(
      () =>
        useUpdateObject("products", {
          onMutate,
          onSuccess,
        }),
      { wrapper: createWrapper() }
    );

    await act(async () => {
      await result.current.mutateAsync(variables);
    });

    // Verify onMutate was called
    expect(onMutate).toHaveBeenCalledWith(variables, expect.anything());

    // Verify onSuccess was called with 4 arguments: (data, variables, onMutateResult, context)
    expect(onSuccess).toHaveBeenCalledTimes(1);
    expect(onSuccess).toHaveBeenCalledWith(
      resolvedData,
      variables,
      { tag: "m" },
      expect.anything()
    );

    // Verify invalidateQueries ran for both detail and model list
    expect(invalidateQueriesSpy).toHaveBeenCalledWith({
      queryKey: adminKeys.modelDetail("products", 42),
    });
    expect(invalidateQueriesSpy).toHaveBeenCalledWith({
      queryKey: adminKeys.model("products"),
    });
  });

  it("forwards all 4 arguments to onSuccess in mutations using withInvalidation", async () => {
    const invalidateQueriesSpy = vi.spyOn(queryClient, "invalidateQueries");
    const resolvedData = { id: 99, title: "Created Item" };
    const variables = { title: "Created Item" };
    const onMutate = vi.fn().mockReturnValue({ tag: "create-tag" });
    const onSuccess = vi.fn();

    vi.mocked(adminAPI.createObject).mockResolvedValue(resolvedData);

    const { result } = renderHook(
      () =>
        useCreateObject("products", {
          onMutate,
          onSuccess,
        }),
      { wrapper: createWrapper() }
    );

    await act(async () => {
      await result.current.mutateAsync(variables);
    });

    expect(onMutate).toHaveBeenCalledWith(variables, expect.anything());
    expect(onSuccess).toHaveBeenCalledTimes(1);
    expect(onSuccess).toHaveBeenCalledWith(
      resolvedData,
      variables,
      { tag: "create-tag" },
      expect.anything()
    );

    expect(invalidateQueriesSpy).toHaveBeenCalledWith({
      queryKey: adminKeys.model("products"),
    });
  });

  it("keeps previous rows rendered in useModelList when params change while refetching", async () => {
    const page1 = {
      count: 2,
      page: 1,
      page_size: 20,
      total_pages: 1,
      results: [{ id: 1, title: "Laptop Pro" }],
    };
    const page2 = {
      count: 1,
      page: 1,
      page_size: 20,
      total_pages: 1,
      results: [{ id: 2, title: "Wireless Mouse" }],
    };
    let resolveSecond!: (value: typeof page2) => void;
    vi.mocked(adminAPI.listObjects)
      .mockResolvedValueOnce(page1)
      .mockImplementationOnce(
        () => new Promise((resolve) => { resolveSecond = resolve; })
      );

    const { result, rerender } = renderHook(
      ({ search }: { search?: string }) => useModelList("products", { page: 1, search }),
      { initialProps: { search: undefined as string | undefined }, wrapper: createWrapper() }
    );

    await waitFor(() => expect(result.current.data).toEqual(page1));

    rerender({ search: "mouse" });

    // While the second request is in-flight, previous rows stay rendered.
    await waitFor(() => expect(result.current.isFetching).toBe(true));
    expect(result.current.isLoading).toBe(false);
    expect(result.current.data).toEqual(page1);

    await act(async () => {
      resolveSecond(page2);
    });

    await waitFor(() => expect(result.current.data).toEqual(page2));
  });

  it("invalidates model, models (sidebar/dashboard), and activity caches on create, update, delete, bulkDelete, and executeAction", async () => {
    vi.mocked(adminAPI.getMetadata).mockResolvedValue({ models: [], plugins: [] });
    vi.mocked(adminAPI.getActivity).mockResolvedValue({ count: 0, limit: 8, offset: 0, results: [] });
    vi.mocked(adminAPI.createObject).mockResolvedValue({ id: 1 });
    vi.mocked(adminAPI.updateObject).mockResolvedValue({ id: 1 });
    vi.mocked(adminAPI.deleteObject).mockResolvedValue(undefined);
    vi.mocked(adminAPI.bulkDelete).mockResolvedValue({ deleted: 1 });
    vi.mocked(adminAPI.executeAction).mockResolvedValue({ success: true, affected: 1 });

    const { result } = renderHook(
      () => ({
        models: useModels(),
        activity: useActivity({ limit: 8 }),
        create: useCreateObject("products"),
        update: useUpdateObject("products"),
        remove: useDeleteObject("products"),
        bulkRemove: useBulkDelete("products"),
        action: useExecuteAction("products", "publish"),
      }),
      { wrapper: createWrapper() }
    );

    await waitFor(() => {
      expect(result.current.models.isSuccess).toBe(true);
      expect(result.current.activity.isSuccess).toBe(true);
    });

    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");

    const cases: Array<() => Promise<unknown>> = [
      () => result.current.create.mutateAsync({ title: "New" }),
      () => result.current.update.mutateAsync({ id: 1, data: { title: "Edit" } }),
      () => result.current.remove.mutateAsync(1),
      () => result.current.bulkRemove.mutateAsync([1]),
      () => result.current.action.mutateAsync({ ids: [1] }),
    ];

    for (const run of cases) {
      invalidateSpy.mockClear();
      vi.mocked(adminAPI.getMetadata).mockClear();
      vi.mocked(adminAPI.getActivity).mockClear();

      await act(async () => {
        await run();
      });

      expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: adminKeys.model("products") });
      expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: adminKeys.models() });
      expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: adminKeys.activities() });
      await waitFor(() => {
        expect(adminAPI.getMetadata).toHaveBeenCalledTimes(1);
        expect(adminAPI.getActivity).toHaveBeenCalledTimes(1);
      });
    }
  });

  it("waits for the caller's onSettled before clearing the cache in useLogout", async () => {
    const order: string[] = [];
    vi.spyOn(queryClient, "clear").mockImplementation(() => {
      order.push("clear");
    });
    let finishNavigation: () => void = () => {};
    const onSettled = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          order.push("navigate:start");
          finishNavigation = () => {
            order.push("navigate:done");
            resolve();
          };
        })
    );
    vi.mocked(adminAPI.logout).mockResolvedValueOnce({});

    const { result } = renderHook(() => useLogout({ onSettled }), {
      wrapper: createWrapper(),
    });

    let done: Promise<unknown> = Promise.resolve();
    act(() => {
      done = result.current.mutateAsync();
    });
    await waitFor(() => expect(onSettled).toHaveBeenCalledTimes(1));
    expect(order).toEqual(["navigate:start"]);

    await act(async () => {
      finishNavigation();
      await done;
    });
    expect(order).toEqual(["navigate:start", "navigate:done", "clear"]);
  });

  it("clears QueryClient cache in useLogout even when /logout fails", async () => {
    queryClient.setQueryData(adminKeys.models(), { models: [{ name: "secret" }] });
    const clearSpy = vi.spyOn(queryClient, "clear");
    const onSettled = vi.fn();

    vi.mocked(adminAPI.logout).mockRejectedValueOnce(new Error("Network error"));

    const { result } = renderHook(() => useLogout({ onSettled }), {
      wrapper: createWrapper(),
    });

    await act(async () => {
      try {
        await result.current.mutateAsync();
      } catch {
        // expected failure
      }
    });

    expect(clearSpy).toHaveBeenCalledTimes(1);
    expect(queryClient.getQueryData(adminKeys.models())).toBeUndefined();
    expect(onSettled).toHaveBeenCalledTimes(1);
  });
});
