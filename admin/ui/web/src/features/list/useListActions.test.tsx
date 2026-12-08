import { act, renderHook } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type React from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useListActions } from "./useListActions";

const deleteMutateAsync = vi.hoisted(() => vi.fn());
const bulkDeleteMutateAsync = vi.hoisted(() => vi.fn());
const saveViewMutateAsync = vi.hoisted(() => vi.fn());
const deleteSavedViewMutateAsync = vi.hoisted(() => vi.fn());
const toastMock = vi.hoisted(() => vi.fn());

vi.mock("../../api/hooks/adminHooks", () => ({
  adminKeys: { model: (m: string) => ["admin", "model", m] },
  useDeleteObject: () => ({ mutateAsync: deleteMutateAsync, isPending: false }),
  useBulkDelete: () => ({ mutateAsync: bulkDeleteMutateAsync, isPending: false }),
  useSaveSavedView: (_m: string, opts?: any) => ({
    mutateAsync: (...args: any[]) =>
      saveViewMutateAsync(...args).then(
        (res: any) => {
          opts?.onSuccess?.(res);
          return res;
        },
        (err: any) => {
          opts?.onError?.(err);
          throw err;
        }
      ),
    isPending: false,
  }),
  useDeleteSavedView: () => ({ mutateAsync: deleteSavedViewMutateAsync, isPending: false }),
}));

vi.mock("../../hooks/use-toast", () => ({
  useToast: () => ({ toast: toastMock }),
}));

function makeWrapper() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return function Wrapper({ children }: { children: React.ReactNode }) {
    return (
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    );
  };
}

describe("useListActions", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("compares ids as strings when removing a deleted inspector record from selectedIds", async () => {
    deleteMutateAsync.mockResolvedValue(undefined);
    let selected: (string | number)[] = [42, 99];
    const setSelectedIds: React.Dispatch<React.SetStateAction<(string | number)[]>> = (
      updater
    ) => {
      selected = typeof updater === "function" ? updater(selected) : updater;
    };
    const closeInspector = vi.fn();

    const { result } = renderHook(
      () =>
        useListActions({
          modelName: "products",
          displayFields: ["id"],
          selectedIds: selected,
          setSelectedIds,
          openId: "42",
          closeInspector,
          activeFilters: {},
          searchInput: "",
          debouncedSearch: "",
          selectedSavedView: "",
          setSelectedSavedView: vi.fn(),
        }),
      { wrapper: makeWrapper() }
    );

    act(() => {
      result.current.setDeleteId("42");
    });

    await act(async () => {
      await result.current.handleDelete();
    });

    expect(selected).toEqual([99]);
    expect(closeInspector).toHaveBeenCalledOnce();
  });

  it("keeps failed ids selected and populates bulkResult after a partial bulk delete", async () => {
    bulkDeleteMutateAsync.mockResolvedValue({
      deleted: 1,
      errors: [{ index: 1, code: "permission_denied", message: "Forbidden" }],
    });
    let selected: (string | number)[] = [10, 20];
    const setSelectedIds: React.Dispatch<React.SetStateAction<(string | number)[]>> = (
      updater
    ) => {
      selected = typeof updater === "function" ? updater(selected) : updater;
    };
    const closeInspector = vi.fn();

    const { result } = renderHook(
      () =>
        useListActions({
          modelName: "products",
          displayFields: ["id"],
          selectedIds: selected,
          setSelectedIds,
          openId: "20",
          closeInspector,
          activeFilters: {},
          searchInput: "",
          debouncedSearch: "",
          selectedSavedView: "",
          setSelectedSavedView: vi.fn(),
        }),
      { wrapper: makeWrapper() }
    );

    await act(async () => {
      await result.current.handleBulkDeleteConfirm();
    });

    expect(selected).toEqual([20]);
    expect(closeInspector).not.toHaveBeenCalled();
    expect(result.current.bulkResult).toEqual({
      label: "Delete",
      succeeded: 1,
      failures: [
        {
          id: 20,
          code: "permission_denied",
          message: "You don't have permission to change this record",
        },
      ],
    });
  });

  it("catches save-view rejection and prevents double submit while pending", async () => {
    let rejectSave!: (err: Error) => void;
    saveViewMutateAsync.mockReturnValue(
      new Promise((_resolve, reject) => {
        rejectSave = reject;
      })
    );

    const { result } = renderHook(
      () =>
        useListActions({
          modelName: "products",
          displayFields: ["id"],
          selectedIds: [],
          setSelectedIds: vi.fn(),
          openId: null,
          closeInspector: vi.fn(),
          activeFilters: {},
          searchInput: "",
          debouncedSearch: "",
          selectedSavedView: "",
          setSelectedSavedView: vi.fn(),
        }),
      { wrapper: makeWrapper() }
    );

    act(() => {
      result.current.setSaveViewName("Active items");
    });

    let p1!: Promise<void>;
    let p2!: Promise<void>;
    act(() => {
      p1 = result.current.handleSaveViewConfirm();
      p2 = result.current.handleSaveViewConfirm();
    });

    expect(saveViewMutateAsync).toHaveBeenCalledTimes(1);

    await act(async () => {
      rejectSave(new Error("Name already exists"));
      await expect(p1).resolves.toBeUndefined();
      await expect(p2).resolves.toBeUndefined();
    });

    expect(toastMock).toHaveBeenCalledWith(
      expect.objectContaining({
        title: "Could not save view",
        variant: "destructive",
      })
    );
  });
});
