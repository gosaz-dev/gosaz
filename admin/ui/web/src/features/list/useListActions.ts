import { useRef, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  adminKeys,
  useBulkDelete,
  useDeleteObject,
  useDeleteSavedView,
  useSaveSavedView,
} from "../../api/hooks/adminHooks";
import { adminAPI } from "../../api/client";
import { formatApiErrorMessage } from "../../api/errors";
import type { ActionMetadata, BulkActionRequest, Metadata } from "../../api/types";
import {
  bulkErrorsFromRejection,
  bulkFailures,
  type BulkResult,
} from "../../components/list/bulk-result";
import { useToast } from "../../hooks/use-toast";
import { getActionForm } from "../../lib/extensions/api";
import { sanitizeFilters } from "./useListState";

export interface UseListActionsOptions {
  modelName: string;
  metadata?: Metadata;
  displayFields: string[];
  selectedIds: (string | number)[];
  setSelectedIds: React.Dispatch<React.SetStateAction<(string | number)[]>>;
  openId: string | null;
  closeInspector: () => void;
  activeFilters: Record<string, any>;
  searchInput: string;
  debouncedSearch: string;
  ordering?: string;
  selectedSavedView: string;
  setSelectedSavedView: (id: string) => void;
}

/**
 * Encapsulates row delete, bulk delete, bulk model actions, export, and
 * saved-view create/delete mutations for ModelListPage.
 */
export function useListActions({
  modelName,
  metadata,
  displayFields,
  selectedIds,
  setSelectedIds,
  openId,
  closeInspector,
  activeFilters,
  searchInput,
  debouncedSearch,
  ordering,
  selectedSavedView,
  setSelectedSavedView,
}: UseListActionsOptions) {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  const [deleteId, setDeleteId] = useState<string | number | null>(null);
  const [bulkDeleteConfirmOpen, setBulkDeleteConfirmOpen] = useState(false);
  const [bulkAction, setBulkAction] = useState<ActionMetadata | null>(null);
  const [saveViewOpen, setSaveViewOpen] = useState(false);
  const [saveViewName, setSaveViewName] = useState("");
  const [exporting, setExporting] = useState(false);
  const [bulkResult, setBulkResult] = useState<BulkResult | null>(null);
  const saveViewSubmittingRef = useRef(false);

  const deleteMutation = useDeleteObject(modelName);
  const bulkDeleteMutation = useBulkDelete(modelName);
  const deleteSavedViewMutation = useDeleteSavedView(modelName);

  const actionLabel = (name: string) =>
    metadata?.actions?.find((a) => a.name === name)?.label || name;

  const { mutateAsync: saveView, isPending: saveViewPending } =
    useSaveSavedView(modelName, {
      onSuccess: (view) => {
        setSelectedSavedView(view.id);
        setSaveViewOpen(false);
        setSaveViewName("");
        toast({
          title: "View saved",
          description: `"${view.name}" is now available in Saved views.`,
        });
      },
      onError: (err: any) => {
        toast({
          title: "Could not save view",
          description: formatApiErrorMessage(err, "Failed to save view"),
          variant: "destructive",
        });
      },
    });

  // `mutate` (not mutateAsync): failures are reported by onError, and callers
  // do not await, so a rejected promise would go unhandled.
  const { mutate: runAction, isPending: actionLoading } = useMutation({
    mutationFn: ({ action, ...request }: BulkActionRequest & { action: string }) =>
      adminAPI.executeAction(modelName, action, request),
    onSuccess: (data, { action, ids }) => {
      const failures = bulkFailures(data?.errors, ids);
      const label = actionLabel(action);
      if (failures.length > 0) {
        setBulkResult({ label, succeeded: data.affected ?? 0, failures });
        const failedIdSet = new Set(failures.map((f) => String(f.id)));
        setSelectedIds(ids.filter((id) => failedIdSet.has(String(id))));
        toast({
          title: "Partially applied",
          description: data.message,
          variant: "destructive",
        });
      } else {
        setBulkResult(null);
        setSelectedIds([]);
        toast({
          title: "Success",
          description: data.message || "Action executed successfully",
        });
      }
      setBulkAction(null);
      queryClient.invalidateQueries({ queryKey: adminKeys.model(modelName) });
    },
    onError: (err: any, { action, ids }) => {
      const failures = bulkFailures(bulkErrorsFromRejection(err), ids);
      setBulkResult(
        failures.length > 0
          ? { label: actionLabel(action), succeeded: 0, failures }
          : null
      );
      toast({
        title: "Action failed",
        description: formatApiErrorMessage(err, "Failed to execute action"),
        variant: "destructive",
      });
      setBulkAction(null);
    },
  });

  const handleDelete = async () => {
    if (deleteId === null) return;
    const targetId = deleteId;
    try {
      await deleteMutation.mutateAsync(targetId);
      setSelectedIds((prev) =>
        prev.filter((id) => String(id) !== String(targetId))
      );
      if (openId !== null && String(targetId) === String(openId)) {
        closeInspector();
      }
      setDeleteId(null);
      toast({
        title: "Delete Successful",
        description: "The item has been removed.",
      });
    } catch (err: any) {
      toast({
        title: "Delete failed",
        description: formatApiErrorMessage(err, "The item could not be removed."),
        variant: "destructive",
      });
      throw err;
    }
  };

  const handleBulkDeleteConfirm = async () => {
    const ids = selectedIds;
    try {
      const result = await bulkDeleteMutation.mutateAsync(ids);
      const total = ids.length;
      const deleted = result?.deleted ?? total;
      const failures = bulkFailures(result?.errors, ids);
      const failed = failures.length;
      if (failed > 0) {
        const failedIdSet = new Set(failures.map((f) => String(f.id)));
        setSelectedIds(ids.filter((id) => failedIdSet.has(String(id))));
      } else {
        setSelectedIds([]);
      }
      if (
        openId !== null &&
        ids.some((id) => String(id) === String(openId)) &&
        !failures.some((f) => String(f.id) === String(openId))
      ) {
        closeInspector();
      }
      setBulkResult(
        failed > 0 ? { label: "Delete", succeeded: deleted, failures } : null
      );
      setBulkDeleteConfirmOpen(false);
      if (failed > 0) {
        toast({
          title: "Partial delete",
          description: `Deleted ${deleted} of ${total} records. ${failed} failed.`,
          variant: "destructive",
        });
      } else {
        toast({
          title: "Bulk Delete Successful",
          description: `Successfully removed ${deleted} records.`,
        });
      }
    } catch (err: any) {
      const failures = bulkFailures(bulkErrorsFromRejection(err), ids);
      setBulkResult(
        failures.length > 0 ? { label: "Delete", succeeded: 0, failures } : null
      );
      toast({
        title: "Bulk Delete Failed",
        description: formatApiErrorMessage(err, "Failed to delete records."),
        variant: "destructive",
      });
      throw err;
    }
  };

  const handleActionClick = (action: ActionMetadata) => {
    if (getActionForm(action.name) || action.confirmation || action.dangerous) {
      setBulkAction(action);
    } else {
      runAction({ action: action.name, ids: selectedIds });
    }
  };

  const handleExportChange = async (format: "csv" | "json") => {
    setExporting(true);
    try {
      const filteredParams = sanitizeFilters(activeFilters);
      const { blob, filename } = await adminAPI.downloadExport(
        modelName,
        format,
        {
          search: debouncedSearch || undefined,
          ordering,
          ...filteredParams,
        }
      );
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = filename;
      document.body.appendChild(link);
      link.click();
      link.remove();
      window.URL.revokeObjectURL(url);
      toast({
        title: "Export ready",
        description: `${filename} has been downloaded.`,
      });
    } catch (err: any) {
      toast({
        title: "Export failed",
        description: formatApiErrorMessage(err, "Could not export records."),
        variant: "destructive",
      });
    } finally {
      setExporting(false);
    }
  };

  const handleSaveViewConfirm = async () => {
    const name = saveViewName.trim();
    if (!name || saveViewPending || saveViewSubmittingRef.current) return;
    saveViewSubmittingRef.current = true;
    try {
      await saveView({
        name,
        search: searchInput,
        filters: sanitizeFilters(activeFilters),
        ordering: ordering ? [ordering] : [],
        display: displayFields,
      });
    } catch {
      // Handled by useSaveSavedView onError; prevent unhandled promise rejection.
    } finally {
      saveViewSubmittingRef.current = false;
    }
  };

  const handleDeleteSavedView = async (viewId: string) => {
    if (!viewId) return;
    try {
      await deleteSavedViewMutation.mutateAsync(viewId);
      if (selectedSavedView === viewId) {
        setSelectedSavedView("");
      }
      toast({ title: "View deleted" });
    } catch (err: any) {
      toast({
        title: "Could not delete view",
        description: formatApiErrorMessage(err, "Failed to delete view"),
        variant: "destructive",
      });
      throw err;
    }
  };

  return {
    deleteId,
    setDeleteId,
    deletePending: deleteMutation.isPending,
    handleDelete,
    bulkDeleteConfirmOpen,
    setBulkDeleteConfirmOpen,
    bulkDeletePending: bulkDeleteMutation.isPending,
    handleBulkDeleteConfirm,
    bulkAction,
    setBulkAction,
    runAction,
    actionLoading,
    handleActionClick,
    bulkResult,
    setBulkResult,
    saveViewOpen,
    setSaveViewOpen,
    saveViewName,
    setSaveViewName,
    saveViewPending,
    handleSaveViewConfirm,
    deleteViewPending: deleteSavedViewMutation.isPending,
    handleDeleteSavedView,
    exporting,
    handleExportChange,
  };
}
