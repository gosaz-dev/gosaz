import { useMemo, useRef, useCallback } from "react";
import { Link, useParams, useNavigate } from "@tanstack/react-router";
import { Loader2 } from "lucide-react";
import { useModelMetadata, useModelList, useSavedViews } from "../api/hooks/adminHooks";
import { getApiErrorStatus, isRetryableError, parseApiError } from "../api/errors";
import AdminLayout from "../components/layout/AdminLayout";
import { Button } from "../components/ui/button";
import { ErrorState } from "../components/ui/error-state";
import { BulkResultPanel } from "../components/list/BulkResultPanel";
import { useUIComponent } from "../hooks/useUIComponent";
import { cn } from "../lib/utils";
import { useListState, usePageClamp } from "../features/list/useListState";
import { resolveDisplayFields } from "../features/list/displayFields";
import { useListKeyboard } from "../features/list/useListKeyboard";
import { useListActions } from "../features/list/useListActions";
import { ListHeader } from "../features/list/ListHeader";
import { ListViewTabs } from "../features/list/ListViewTabs";
import { ListToolbarBar } from "../features/list/ListToolbarBar";
import { ListTableSection } from "../features/list/ListTableSection";
import { RecordInspector } from "../features/list/RecordInspector";
import { BulkBar } from "../features/list/BulkBar";
import { ListDialogs } from "../features/list/ListDialogs";

const PAGE_SIZE_OPTIONS = [10, 20, 50, 100];

export default function ModelListPage() {
  const { model } = useParams({ strict: false }) as { model?: string };
  const modelName = model as string;
  return <ModelListPageContent key={modelName} modelName={modelName} />;
}

function ModelListPageContent({ modelName }: { modelName: string }) {
  const navigate = useNavigate();

  const searchInputRef = useRef<HTMLInputElement>(null);
  const rowRefs = useRef<Map<string, HTMLTableRowElement>>(new Map());

  const state = useListState(modelName);
  const {
    data: metadata,
    isLoading: metaLoading,
    error: metaError,
    refetch: refetchMeta,
  } = useModelMetadata(modelName);
  const { data: savedViewsData } = useSavedViews(modelName);

  const effectivePageSize = state.pageSize ?? metadata?.pagination?.page_size ?? 20;
  const maxPageSize = metadata?.pagination?.max_page_size ?? 100;
  const pageSizeOptions = Array.from(new Set([effectivePageSize, ...PAGE_SIZE_OPTIONS]))
    .filter((s) => s <= maxPageSize)
    .sort((a, b) => a - b);

  const {
    data: listData,
    isLoading: listLoading,
    isFetching: listFetching,
    isPlaceholderData: listPlaceholderData,
    error,
    refetch,
  } = useModelList(modelName, {
    page: state.page,
    page_size: effectivePageSize,
    search: state.debouncedSearch || undefined,
    ordering: state.ordering,
    ...state.activeFilters,
  });

  usePageClamp(state.page, listData?.total_pages, state.setPage, listPlaceholderData);

  // UI override slots called unconditionally before early returns.
  const ListTitle = useUIComponent(metadata?.ui_overrides?.["list.title"] || "", "div");
  const ActionHeader = useUIComponent(metadata?.ui_overrides?.["list.actions"] || "", "div");
  const ListItem = useUIComponent(metadata?.ui_overrides?.["list.row"] || "", "tr");

  const savedViews = useMemo(() => savedViewsData?.views || [], [savedViewsData]);
  const activeSavedViewObj = useMemo(
    () => savedViews.find((v) => v.id === state.selectedSavedView),
    [savedViews, state.selectedSavedView]
  );
  const displayFields = useMemo(
    () => resolveDisplayFields(metadata, activeSavedViewObj?.display),
    [activeSavedViewObj, metadata]
  );

  const relationByField = useMemo(() => {
    const map = new Map<string, any>();
    (metadata?.relations ?? []).forEach((rel) => {
      if (!rel?.name) return;
      map.set(rel.name, rel);
      map.set(`${rel.name}_id`, rel);
    });
    return map;
  }, [metadata]);

  const registerRowRef = useCallback((id: string | number, el: HTMLTableRowElement | null) => {
    const key = String(id);
    if (el) rowRefs.current.set(key, el);
    else rowRefs.current.delete(key);
  }, []);

  const handleCloseInspector = useCallback(() => {
    const closingId = state.openId;
    state.closeInspector();
    if (closingId) rowRefs.current.get(closingId)?.focus();
  }, [state]);

  const actions = useListActions({
    modelName,
    metadata,
    displayFields,
    selectedIds: state.selectedIds,
    setSelectedIds: state.setSelectedIds,
    openId: state.openId,
    closeInspector: handleCloseInspector,
    activeFilters: state.activeFilters,
    searchInput: state.searchInput,
    debouncedSearch: state.debouncedSearch,
    ordering: state.ordering,
    selectedSavedView: state.selectedSavedView,
    setSelectedSavedView: state.setSelectedSavedView,
  });

  const objects: Record<string, any>[] = listData?.results || [];

  useListKeyboard({
    rows: objects,
    openId: state.openId,
    selectedIds: state.selectedIds,
    focusedIndex: state.focusedIndex,
    setFocusedIndex: state.setFocusedIndex,
    onOpen: (id, idx) => state.openInspector(id, idx),
    onCloseInspector: handleCloseInspector,
    onToggleSelect: state.toggleSelect,
    onClearSelection: () => state.setSelectedIds([]),
    onFocusSearch: () => searchInputRef.current?.focus(),
    enabled:
      !actions.saveViewOpen &&
      !actions.bulkDeleteConfirmOpen &&
      !actions.bulkAction &&
      actions.deleteId === null,
  });

  if (metaLoading || (listLoading && !listData)) {
    return (
      <AdminLayout>
        <div className="flex flex-col items-center justify-center h-96 gap-3" role="status" aria-label="Loading records">
          <Loader2 className="h-8 w-8 animate-spin text-primary" aria-hidden />
          <p className="text-ui text-muted-foreground">Loading records…</p>
        </div>
      </AdminLayout>
    );
  }

  if (metaError || !metadata) {
    const metaStatus = getApiErrorStatus(metaError);
    const backToDashboard = (
      <Button asChild variant="outline">
        <Link to="/">Back to dashboard</Link>
      </Button>
    );

    if (metaStatus === 404 || (!metaError && !metadata)) {
      return (
        <AdminLayout>
          <ErrorState
            status={404}
            title="Model not found"
            description={`No model named "${modelName}" is registered.`}
            action={backToDashboard}
          />
        </AdminLayout>
      );
    }

    if (metaStatus === 403) {
      return (
        <AdminLayout>
          <ErrorState
            status={403}
            title="Permission denied"
            description={`You don't have permission to view ${modelName}.`}
            action={backToDashboard}
          />
        </AdminLayout>
      );
    }

    const parsedMeta = parseApiError(
      metaError,
      `Failed to load metadata for "${modelName}".`
    );
    return (
      <AdminLayout>
        <ErrorState
          status={metaStatus}
          requestId={parsedMeta.requestId}
          title="Could not load model"
          description={parsedMeta.message}
          action={
            <div className="flex flex-wrap items-center justify-center gap-2">
              {isRetryableError(metaError) && (
                <Button data-testid="list-retry" variant="outline" onClick={() => refetchMeta?.()}>
                  Retry
                </Button>
              )}
              {backToDashboard}
            </div>
          }
        />
      </AdminLayout>
    );
  }

  if (error) {
    const status = getApiErrorStatus(error);

    if (status === 403) {
      return (
        <AdminLayout>
          <ErrorState
            status={403}
            title="Permission denied"
            description={`You don't have permission to view ${metadata.verbose_name_plural || modelName}.`}
          />
        </AdminLayout>
      );
    }

    if (status === 404) {
      const parsed404 = parseApiError(
        error,
        `No model named "${modelName}" is registered.`
      );
      return (
        <AdminLayout>
          <ErrorState
            status={404}
            title="Not found"
            description={parsed404.message}
            action={
              <Button asChild variant="outline">
                <Link to="/">Back to dashboard</Link>
              </Button>
            }
          />
        </AdminLayout>
      );
    }

    const parsed = parseApiError(
      error,
      "Failed to load records. Please try again."
    );
    return (
      <AdminLayout>
        <ErrorState
          status={status}
          requestId={parsed.requestId}
          title="Could not load records"
          description={parsed.message}
          action={
            isRetryableError(error) ? (
              <Button data-testid="list-retry" variant="outline" onClick={() => refetch()}>
                Retry
              </Button>
            ) : undefined
          }
        />
      </AdminLayout>
    );
  }

  if (!listData) {
    return (
      <AdminLayout>
        <ErrorState
          title="Could not load records"
          description="No data was returned for this model."
          action={
            <Button data-testid="list-retry" variant="outline" onClick={() => refetch()}>
              Retry
            </Button>
          }
        />
      </AdminLayout>
    );
  }

  const fieldsByName = new Map([...metadata.fields, ...(metadata.list_fields ?? [])].map((f) => [f.name, f]));
  const totalCount = listData.count ?? 0;
  const activeFilterCount = Object.values(state.activeFilters).filter(
    (v) => v !== "" && v !== null && v !== undefined
  ).length;
  const hasActiveSearchOrFilters = state.debouncedSearch !== "" || activeFilterCount > 0;
  const openRecordFallback = state.openId
    ? objects.find((o) => String(o.id) === String(state.openId))
    : undefined;
  const handleCreateModel = () => navigate({ to: "/$model/create", params: { model: modelName } });

  return (
    <AdminLayout>
      <div className={cn("grid grid-cols-1 items-start gap-6", state.openId && "min-[1100px]:grid-cols-[minmax(0,1fr)_420px]")}>
        <div className={cn("min-w-0 flex flex-col gap-4", state.selectedIds.length > 0 && "pb-16")}>
          <ListHeader
            metadata={metadata}
            totalCount={totalCount}
            exporting={actions.exporting}
            onExport={actions.handleExportChange}
            onCreate={handleCreateModel}
            ListTitle={ListTitle}
            ActionHeader={ActionHeader}
          />

          <ListViewTabs
            savedViews={savedViews}
            selectedSavedView={state.selectedSavedView}
            totalCount={totalCount}
            onSelectView={(id) => state.applySavedView(id, savedViews)}
            onOpenSaveView={() => {
              actions.setSaveViewName("");
              actions.setSaveViewOpen(true);
            }}
            onDeleteView={actions.handleDeleteSavedView}
            deletePending={actions.deleteViewPending}
          />

          <ListToolbarBar
            searchInputRef={searchInputRef}
            searchLabel={metadata.verbose_name_plural}
            searchInput={state.searchInput}
            onSearchChange={state.handleSearchChange}
            filters={metadata.filters}
            activeFilters={state.activeFilters}
            setActiveFilters={state.setActiveFilters}
            onRemoveFilter={state.removeFilter}
            onClearAll={state.clearSearchAndFilters}
            resetPage={state.resetPage}
            isFilterOpen={state.isFilterOpen}
            setIsFilterOpen={state.setIsFilterOpen}
            density={state.density}
            setDensity={state.setDensity}
          />

          {actions.bulkResult && (
            <BulkResultPanel result={actions.bulkResult} onDismiss={() => actions.setBulkResult(null)} />
          )}

          <div data-testid="list-table-region" aria-busy={Boolean(listFetching)}>
            <ListTableSection
              modelName={modelName}
              metadata={metadata}
              objects={objects}
              displayFields={displayFields}
              fieldsByName={fieldsByName}
              relationByField={relationByField}
              display={listData?.display}
              selectedIds={state.selectedIds}
              openId={state.openId}
              focusedIndex={state.focusedIndex}
              sortField={state.sortField}
              sortDir={state.sortDir}
              page={state.page}
              totalPages={listData.total_pages || 1}
              totalCount={totalCount}
              effectivePageSize={effectivePageSize}
              pageSizeOptions={pageSizeOptions}
              hasActiveSearchOrFilters={hasActiveSearchOrFilters}
              ListItem={ListItem}
              navigate={navigate}
              registerRowRef={registerRowRef}
              onSelectAll={(checked) => state.handleSelectAll(checked, objects.map((o) => o.id))}
              onToggleSelect={state.toggleSelect}
              onToggleSort={state.handleToggleSort}
              onOpenInspector={state.openInspector}
              onDelete={actions.setDeleteId}
              deletePending={actions.deletePending}
              onClearFilters={state.clearSearchAndFilters}
              onCreate={handleCreateModel}
              onPageSizeChange={(v) => { state.setPageSize(Number(v)); state.resetPage(); }}
              onPrev={() => state.setPage((p) => Math.max(1, p - 1))}
              onNext={() => state.setPage((p) => Math.min(listData.total_pages || 1, p + 1))}
            />
          </div>
        </div>

        {state.openId !== null && (
          <RecordInspector
            modelName={modelName}
            recordId={state.openId}
            metadata={metadata}
            fallbackRecord={openRecordFallback}
            display={listData?.display}
            navigate={navigate}
            onClose={handleCloseInspector}
            onDelete={(id) => actions.setDeleteId(id)}
          />
        )}
      </div>

      <BulkBar
        selectedIds={state.selectedIds}
        onClear={() => state.setSelectedIds([])}
        actions={metadata.actions}
        permissions={metadata.permissions}
        onActionClick={actions.handleActionClick}
        actionLoading={actions.actionLoading}
        onBulkDelete={() => actions.setBulkDeleteConfirmOpen(true)}
        bulkDeletePending={actions.bulkDeletePending}
      />

      <ListDialogs
        metadata={metadata}
        selectedCount={state.selectedIds.length}
        saveViewOpen={actions.saveViewOpen}
        setSaveViewOpen={actions.setSaveViewOpen}
        saveViewName={actions.saveViewName}
        setSaveViewName={actions.setSaveViewName}
        onSaveViewConfirm={actions.handleSaveViewConfirm}
        saveViewPending={actions.saveViewPending}
        deleteId={actions.deleteId}
        setDeleteId={actions.setDeleteId}
        onDeleteConfirm={actions.handleDelete}
        bulkAction={actions.bulkAction}
        setBulkAction={actions.setBulkAction}
        bulkActionPending={actions.actionLoading}
        modelName={modelName}
        selectedIds={state.selectedIds}
        onBulkActionConfirm={(params) => {
          if (actions.bulkAction && !actions.actionLoading) {
            actions.runAction({ action: actions.bulkAction.name, ids: state.selectedIds, params });
          }
        }}
        bulkDeleteConfirmOpen={actions.bulkDeleteConfirmOpen}
        setBulkDeleteConfirmOpen={actions.setBulkDeleteConfirmOpen}
        onBulkDeleteConfirm={actions.handleBulkDeleteConfirm}
      />
    </AdminLayout>
  );
}
