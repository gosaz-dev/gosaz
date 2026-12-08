import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  DENSITY_EVENT,
  DENSITY_STORAGE_KEY,
  setDensity as setGlobalDensity,
} from "../../components/layout/DensityToggle";
import { buildListParams, useListState, usePageClamp } from "./useListState";

describe("useListState", () => {
  beforeEach(() => {
    localStorage.clear();
    delete document.documentElement.dataset.density;
  });

  afterEach(() => {
    window.history.replaceState(null, "", "/");
    localStorage.clear();
    delete document.documentElement.dataset.density;
  });

  it("ignores prototype-polluting URL query keys and keeps safe filters", () => {
    window.history.replaceState(
      null,
      "",
      "/?__proto__=x&constructor=y&prototype=z&status=a"
    );

    const { result } = renderHook(() => useListState("products"));

    expect(result.current.activeFilters).toEqual({ status: "a" });
    expect(
      Object.prototype.hasOwnProperty.call(
        result.current.activeFilters,
        "__proto__"
      )
    ).toBe(false);
    expect(
      Object.prototype.hasOwnProperty.call(
        result.current.activeFilters,
        "constructor"
      )
    ).toBe(false);
    expect(
      Object.prototype.hasOwnProperty.call(
        result.current.activeFilters,
        "prototype"
      )
    ).toBe(false);
    expect(Object.getPrototypeOf(result.current.activeFilters)).toBe(
      Object.prototype
    );
    expect(({} as Record<string, unknown>).x).toBeUndefined();
  });

  it("syncs density via gosaz.density, documentElement.dataset.density, and gosaz:density-change", () => {
    const events: string[] = [];
    const listener = (e: Event) => {
      events.push((e as CustomEvent<string>).detail);
    };
    window.addEventListener(DENSITY_EVENT, listener);

    const { result } = renderHook(() => useListState("products"));
    expect(result.current.density).toBe("comfortable");
    expect(document.documentElement.dataset.density).toBeUndefined();

    act(() => {
      result.current.setDensity("compact");
    });

    expect(result.current.density).toBe("compact");
    expect(localStorage.getItem(DENSITY_STORAGE_KEY)).toBe("compact");
    expect(document.documentElement.dataset.density).toBe("compact");
    expect(events).toEqual(["compact"]);

    act(() => {
      setGlobalDensity("comfortable");
    });

    expect(result.current.density).toBe("comfortable");
    expect(localStorage.getItem(DENSITY_STORAGE_KEY)).toBe("comfortable");
    expect(document.documentElement.dataset.density).toBeUndefined();
    expect(events).toEqual(["compact", "comfortable"]);

    window.removeEventListener(DENSITY_EVENT, listener);
  });

  it("drops empty, null, and undefined filter values defensively", () => {
    const { result } = renderHook(() => useListState("products"));

    act(() => {
      result.current.setActiveFilters({
        status: "",
        active: null,
        category: undefined,
        sku: "ABC",
        price__gte: "0",
      });
    });

    expect(result.current.activeFilters).toEqual({
      sku: "ABC",
      price__gte: "0",
    });
    expect("status" in result.current.activeFilters).toBe(false);
    expect("active" in result.current.activeFilters).toBe(false);
    expect("category" in result.current.activeFilters).toBe(false);

    const built = buildListParams({
      page: 1,
      page_size: 20,
      search: "",
      ordering: undefined,
      status: "",
      active: null,
      sku: "ABC",
    });
    expect(built).toEqual({ page: 1, page_size: 20, sku: "ABC" });
    expect("search" in built).toBe(false);
    expect("status" in built).toBe(false);
    expect("active" in built).toBe(false);
  });

  it("clamps out-of-range page to last valid page using history.replaceState, not pushState", () => {
    window.history.replaceState(null, "", "/products?page=5");
    const pushSpy = vi.spyOn(window.history, "pushState");
    const replaceSpy = vi.spyOn(window.history, "replaceState");

    const { result, rerender } = renderHook(
      ({ totalPages }: { totalPages?: number }) => {
        const state = useListState("products");
        usePageClamp(state.page, totalPages, state.setPage);
        return state;
      },
      { initialProps: { totalPages: undefined as number | undefined } }
    );

    expect(result.current.page).toBe(5);

    rerender({ totalPages: 3 });
    expect(result.current.page).toBe(3);
    expect(window.location.search).toBe("?page=3");
    expect(pushSpy).not.toHaveBeenCalled();
    expect(replaceSpy).toHaveBeenCalled();

    // Does not clamp below 1 when total_pages is 0
    rerender({ totalPages: 0 });
    expect(result.current.page).toBe(3);

    pushSpy.mockRestore();
    replaceSpy.mockRestore();
  });

  it("clears selectedIds when search, filters, or saved view change", () => {
    const { result } = renderHook(() => useListState("products"));

    act(() => {
      result.current.setSelectedIds([1, 2]);
    });
    expect(result.current.selectedIds).toEqual([1, 2]);

    act(() => {
      result.current.handleSearchChange("laptop");
    });
    expect(result.current.selectedIds).toEqual([]);

    act(() => {
      result.current.setSelectedIds([1, 2]);
    });
    act(() => {
      result.current.setActiveFilters({ status: "active" });
    });
    expect(result.current.selectedIds).toEqual([]);

    act(() => {
      result.current.setSelectedIds([3]);
    });
    act(() => {
      result.current.removeFilter("status");
    });
    expect(result.current.selectedIds).toEqual([]);

    act(() => {
      result.current.setSelectedIds([4, 5]);
    });
    act(() => {
      result.current.applySavedView("v1", [
        {
          id: "v1",
          name: "Active",
          search: "",
          filters: { active: "true" },
          ordering: [],
          display: [],
          created_at: "",
          updated_at: "",
        },
      ]);
    });
    expect(result.current.selectedIds).toEqual([]);
  });

  it("compares ids as strings in toggleSelect and handleSelectAll", () => {
    const { result } = renderHook(() => useListState("products"));

    act(() => {
      result.current.setSelectedIds([42]);
    });
    act(() => {
      result.current.toggleSelect("42");
    });
    expect(result.current.selectedIds).toEqual([]);

    act(() => {
      result.current.setSelectedIds(["10"]);
    });
    act(() => {
      result.current.handleSelectAll(true, [10, 20]);
    });
    expect(result.current.selectedIds).toHaveLength(2);

    act(() => {
      result.current.handleSelectAll(false, [10, 20]);
    });
    expect(result.current.selectedIds).toEqual([]);
  });
});
