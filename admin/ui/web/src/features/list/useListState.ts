import { useState, useEffect, useCallback } from "react";
import type React from "react";
import type { ListParams, SavedView } from "../../api/types";
import { useDensity, type Density } from "../../components/layout/DensityToggle";
import { isSafeKey } from "../../lib/safeRecord";

export type ListDensity = Density;

export const FILTER_DEBOUNCE_MS = 350;

/**
 * Drops empty-string, null, undefined, and unsafe keys from filter maps so
 * requests never send `?field=` (which filters `field = ''` or 500s on bools).
 */
export function sanitizeFilters(
  filters: Record<string, any> | undefined | null
): Record<string, any> {
  if (!filters || typeof filters !== "object") return {};
  return Object.fromEntries(
    Object.entries(filters).filter(
      ([key, value]) =>
        isSafeKey(key) && value !== "" && value !== null && value !== undefined
    )
  );
}

/**
 * Builds defensive list query params, omitting any empty/null/undefined keys.
 */
export function buildListParams(params: ListParams): ListParams {
  const result: ListParams = {};
  for (const [key, value] of Object.entries(params)) {
    if (!isSafeKey(key)) continue;
    if (value === "" || value === null || value === undefined) continue;
    result[key] = value;
  }
  return result;
}

/**
 * Clamps out-of-range page numbers back to the last valid page when the
 * server responds with `total_pages >= 1` and `page > total_pages`.
 * The URL sync in `useListState` writes the clamped page with `replaceState`.
 */
export function usePageClamp(
  page: number,
  totalPages: number | undefined,
  setPage: React.Dispatch<React.SetStateAction<number>>,
  isPlaceholderData = false
) {
  useEffect(() => {
    if (
      !isPlaceholderData &&
      typeof totalPages === "number" &&
      totalPages >= 1 &&
      page > totalPages
    ) {
      setPage(totalPages);
    }
  }, [isPlaceholderData, page, totalPages, setPage]);
}

const EMPTY_SELECTED_IDS: (string | number)[] = [];

const RESERVED_PARAMS = new Set([
  "open",
  "search",
  "page",
  "page_size",
  "ordering",
  "view",
]);

interface ParsedUrlState {
  openId: string | null;
  searchInput: string;
  page: number;
  pageSize: number | null;
  sortField: string | null;
  sortDir: "asc" | "desc" | null;
  selectedSavedView: string;
  activeFilters: Record<string, any>;
}

function parseUrlState(): ParsedUrlState {
  if (typeof window === "undefined") {
    return {
      openId: null,
      searchInput: "",
      page: 1,
      pageSize: null,
      sortField: null,
      sortDir: null,
      selectedSavedView: "",
      activeFilters: {},
    };
  }
  const sp = new URLSearchParams(window.location.search);
  const ordering = sp.get("ordering") || "";
  const sortDir: "asc" | "desc" | null = ordering
    ? ordering.startsWith("-")
      ? "desc"
      : "asc"
    : null;
  const sortField = ordering ? ordering.replace(/^-/, "") : null;
  const rawPage = Number(sp.get("page"));
  const flooredPage = Number.isFinite(rawPage) ? Math.floor(rawPage) : 0;
  const rawPageSize = sp.get("page_size");
  const parsedPageSize = rawPageSize ? Number(rawPageSize) : null;
  const flooredPageSize =
    parsedPageSize !== null && Number.isFinite(parsedPageSize)
      ? Math.floor(parsedPageSize)
      : null;

  const activeFilters: Record<string, any> = Object.fromEntries(
    Array.from(sp.entries()).filter(
      ([key, value]) =>
        !RESERVED_PARAMS.has(key) && isSafeKey(key) && value !== ""
    )
  );

  return {
    openId: sp.get("open") || null,
    searchInput: sp.get("search") || "",
    page: flooredPage >= 1 ? flooredPage : 1,
    pageSize:
      flooredPageSize !== null && flooredPageSize > 0
        ? flooredPageSize
        : null,
    sortField,
    sortDir,
    selectedSavedView: sp.get("view") || "",
    activeFilters,
  };
}

/**
 * Manages list query state (search, filters, sort, pagination, saved view,
 * selection, row focus, density, and inspector `?open=<id>`) with URL sync.
 */
export function useListState(modelName: string) {
  const [initial] = useState<ParsedUrlState>(parseUrlState);

  const [searchInput, setSearchInput] = useState(initial.searchInput);
  const [debouncedSearch, setDebouncedSearch] = useState(initial.searchInput);
  useEffect(() => {
    if (searchInput === debouncedSearch) return;
    const timer = setTimeout(
      () => setDebouncedSearch(searchInput),
      FILTER_DEBOUNCE_MS
    );
    return () => clearTimeout(timer);
  }, [searchInput, debouncedSearch]);

  const restoreSearch = useCallback((value: string) => {
    setSearchInput(value);
    setDebouncedSearch(value);
  }, []);
  const [page, setPage] = useState(initial.page);
  const [pageSize, setPageSize] = useState<number | null>(initial.pageSize);
  const [selectedIds, setSelectedIds] = useState<(string | number)[]>([]);
  const [activeFilters, setActiveFiltersState] = useState<Record<string, any>>(
    initial.activeFilters
  );
  const setActiveFilters = useCallback<
    React.Dispatch<React.SetStateAction<Record<string, any>>>
  >((updater) => {
    setActiveFiltersState((prev) => {
      const rawNext = typeof updater === "function" ? updater(prev) : updater;
      return sanitizeFilters(rawNext);
    });
    setSelectedIds([]);
  }, []);
  const [sortField, setSortField] = useState<string | null>(initial.sortField);
  const [sortDir, setSortDir] = useState<"asc" | "desc" | null>(
    initial.sortDir
  );
  const [selectedSavedView, setSelectedSavedView] = useState<string>(
    initial.selectedSavedView
  );
  const [isFilterOpen, setIsFilterOpen] = useState(false);
  const [openId, setOpenId] = useState<string | null>(initial.openId);
  const [focusedIndex, setFocusedIndex] = useState<number>(-1);
  const [density, , setDensity] = useDensity();

  const [prevModelName, setPrevModelName] = useState(modelName);
  let modelReset: ParsedUrlState | null = null;
  if (prevModelName !== modelName) {
    modelReset = parseUrlState();
    setPrevModelName(modelName);
    setSearchInput(modelReset.searchInput);
    setDebouncedSearch(modelReset.searchInput);
    setPage(modelReset.page);
    setPageSize(modelReset.pageSize);
    setSelectedIds([]);
    setActiveFiltersState(modelReset.activeFilters);
    setSortField(modelReset.sortField);
    setSortDir(modelReset.sortDir);
    setSelectedSavedView(modelReset.selectedSavedView);
    setIsFilterOpen(false);
    setOpenId(modelReset.openId);
    setFocusedIndex(-1);
  }

  const currentSearchInput = modelReset ? modelReset.searchInput : searchInput;
  const currentDebouncedSearch = modelReset
    ? modelReset.searchInput
    : debouncedSearch;
  const currentPage = modelReset ? modelReset.page : page;
  const currentPageSize = modelReset ? modelReset.pageSize : pageSize;
  const currentSelectedIds = modelReset ? EMPTY_SELECTED_IDS : selectedIds;
  const currentActiveFilters = modelReset
    ? modelReset.activeFilters
    : activeFilters;
  const currentSortField = modelReset ? modelReset.sortField : sortField;
  const currentSortDir = modelReset ? modelReset.sortDir : sortDir;
  const currentSelectedSavedView = modelReset
    ? modelReset.selectedSavedView
    : selectedSavedView;
  const currentIsFilterOpen = modelReset ? false : isFilterOpen;
  const currentOpenId = modelReset ? modelReset.openId : openId;
  const currentFocusedIndex = modelReset ? -1 : focusedIndex;

  useEffect(() => {
    if (typeof window === "undefined") return;
    const handlePopState = () => {
      const next = parseUrlState();
      restoreSearch(next.searchInput);
      setPage(next.page);
      setPageSize(next.pageSize);
      setSelectedIds([]);
      setActiveFiltersState(next.activeFilters);
      setSortField(next.sortField);
      setSortDir(next.sortDir);
      setSelectedSavedView(next.selectedSavedView);
      setOpenId(next.openId);
      setFocusedIndex(-1);
    };
    window.addEventListener("popstate", handlePopState);
    return () => window.removeEventListener("popstate", handlePopState);
  }, [restoreSearch]);

  const ordering =
    currentSortField && currentSortDir
      ? currentSortDir === "desc"
        ? `-${currentSortField}`
        : currentSortField
      : undefined;

  // Sync state to URL search params without clobbering router state.
  useEffect(() => {
    if (typeof window === "undefined") return;
    const sp = new URLSearchParams();
    if (openId) sp.set("open", openId);
    if (debouncedSearch) sp.set("search", debouncedSearch);
    if (page > 1) sp.set("page", String(page));
    if (pageSize !== null) sp.set("page_size", String(pageSize));
    if (ordering) sp.set("ordering", ordering);
    if (selectedSavedView) sp.set("view", selectedSavedView);
    Object.entries(activeFilters).forEach(([key, value]) => {
      if (value !== "" && value !== null && value !== undefined) {
        sp.set(key, String(value));
      }
    });
    const nextQuery = sp.toString();
    const currentUrl = `${window.location.pathname}${window.location.search}${window.location.hash}`;
    const nextUrl = `${window.location.pathname}${nextQuery ? `?${nextQuery}` : ""}${window.location.hash}`;
    if (nextUrl !== currentUrl) {
      window.history.replaceState(window.history.state, "", nextUrl);
    }
  }, [
    openId,
    debouncedSearch,
    page,
    pageSize,
    ordering,
    selectedSavedView,
    activeFilters,
  ]);

  const resetPage = useCallback(() => {
    setPage(1);
    setFocusedIndex(-1);
  }, []);

  const handleSearchChange = useCallback(
    (value: string) => {
      setSearchInput(value);
      setSelectedIds([]);
      resetPage();
    },
    [resetPage]
  );

  const removeFilter = useCallback(
    (key: string) => {
      setActiveFilters((prev) => {
        const next = { ...prev };
        delete next[key];
        return next;
      });
      resetPage();
    },
    [resetPage, setActiveFilters]
  );

  const clearSearchAndFilters = useCallback(() => {
    restoreSearch("");
    setActiveFilters({});
    setSortField(null);
    setSortDir(null);
    setSelectedSavedView("");
    setSelectedIds([]);
    resetPage();
  }, [resetPage, restoreSearch, setActiveFilters]);

  const handleToggleSort = useCallback(
    (fieldName: string) => {
      if (sortField !== fieldName) {
        setSortField(fieldName);
        setSortDir("asc");
      } else if (sortDir === "asc") {
        setSortDir("desc");
      } else {
        setSortField(null);
        setSortDir(null);
      }
      resetPage();
    },
    [sortField, sortDir, resetPage]
  );

  const handleSelectAll = useCallback(
    (checked: boolean, pageIds: (string | number)[]) => {
      if (checked) {
        setSelectedIds((prev) => {
          const prevSet = new Set(prev.map(String));
          return [...prev, ...pageIds.filter((id) => !prevSet.has(String(id)))];
        });
      } else {
        const pageSet = new Set(pageIds.map(String));
        setSelectedIds((prev) => prev.filter((id) => !pageSet.has(String(id))));
      }
    },
    []
  );

  const toggleSelect = useCallback((id: string | number) => {
    const target = String(id);
    setSelectedIds((prev) =>
      prev.some((i) => String(i) === target)
        ? prev.filter((i) => String(i) !== target)
        : [...prev, id]
    );
  }, []);

  const applySavedView = useCallback(
    (viewId: string, savedViews: SavedView[]) => {
      setSelectedSavedView(viewId);
      setSelectedIds([]);
      const view = savedViews.find((item) => item.id === viewId);
      restoreSearch(view?.search ?? "");
      if (!view) {
        setActiveFilters({});
        setSortField(null);
        setSortDir(null);
        resetPage();
        return;
      }
      setActiveFilters(view.filters || {});
      const firstOrdering = view.ordering?.[0];
      if (firstOrdering) {
        setSortDir(firstOrdering.startsWith("-") ? "desc" : "asc");
        setSortField(firstOrdering.replace(/^-/, ""));
      } else {
        setSortField(null);
        setSortDir(null);
      }
      resetPage();
    },
    [resetPage, restoreSearch, setActiveFilters]
  );

  const openInspector = useCallback(
    (id: string | number, rowIndex?: number) => {
      setOpenId(String(id));
      if (typeof rowIndex === "number" && rowIndex >= 0) {
        setFocusedIndex(rowIndex);
      }
    },
    []
  );

  const closeInspector = useCallback(() => {
    setOpenId(null);
  }, []);

  return {
    searchInput: currentSearchInput,
    debouncedSearch: currentDebouncedSearch,
    handleSearchChange,
    page: currentPage,
    setPage,
    pageSize: currentPageSize,
    setPageSize,
    resetPage,
    selectedIds: currentSelectedIds,
    setSelectedIds,
    handleSelectAll,
    toggleSelect,
    activeFilters: currentActiveFilters,
    setActiveFilters,
    removeFilter,
    clearSearchAndFilters,
    sortField: currentSortField,
    sortDir: currentSortDir,
    ordering,
    handleToggleSort,
    selectedSavedView: currentSelectedSavedView,
    setSelectedSavedView,
    applySavedView,
    isFilterOpen: currentIsFilterOpen,
    setIsFilterOpen,
    openId: currentOpenId,
    setOpenId,
    openInspector,
    closeInspector,
    focusedIndex: currentFocusedIndex,
    setFocusedIndex,
    density,
    setDensity,
  };
}
