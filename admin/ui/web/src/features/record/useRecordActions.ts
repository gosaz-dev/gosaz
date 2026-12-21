import { useState, type MutableRefObject } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { adminAPI } from "../../api/client";
import { formatApiErrorMessage } from "../../api/errors";
import { adminKeys, useDeleteObject } from "../../api/hooks/adminHooks";
import type { ActionMetadata, BulkActionResponse, Metadata } from "../../api/types";
import { useToast } from "../../hooks/use-toast";

interface UseRecordActionsParams {
  modelName: string;
  objectId: string;
  metadata: Metadata | undefined;
  bypassBlockRef: MutableRefObject<boolean>;
  onNavigateList: () => void;
  onDeleteStateChange?: (active: boolean) => void;
}

function formatActionErrorMessage(data: BulkActionResponse | undefined): string {
  const errMsgs = (data?.errors ?? [])
    .map((e) => e?.message)
    .filter((m): m is string => typeof m === "string" && m.trim() !== "");
  if (errMsgs.length > 0) {
    return errMsgs.join("; ");
  }
  if (data?.message && data.message.trim() !== "") {
    return data.message;
  }
  return "Action failed.";
}

/**
 * Manages record deletion and single-object action execution with confirmation state.
 */
export function useRecordActions({
  modelName,
  objectId,
  metadata,
  bypassBlockRef,
  onNavigateList,
  onDeleteStateChange,
}: UseRecordActionsParams) {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [isDeletingLocal, setIsDeletingLocal] = useState(false);
  const [isDeleted, setIsDeleted] = useState(false);
  const [pendingAction, setPendingAction] = useState<ActionMetadata | null>(
    null
  );

  const deleteMutation = useDeleteObject(modelName);

  const actionMutation = useMutation({
    mutationFn: (actionName: string) =>
      adminAPI.executeAction(modelName, actionName, { ids: [objectId] }),
    onSuccess: (data) => {
      queryClient.invalidateQueries({ queryKey: adminKeys.model(modelName) });
      queryClient.invalidateQueries({
        queryKey: adminKeys.modelDetail(modelName, objectId),
      });

      const hasErrors = Array.isArray(data?.errors) && data.errors.length > 0;
      const failed = data?.success === false || hasErrors;

      if (failed) {
        toast({
          title: "Action failed",
          description: formatActionErrorMessage(data),
          variant: "destructive",
        });
      } else {
        toast({
          title: "Success",
          description: data?.message || "Action executed successfully",
        });
      }
      setPendingAction(null);
    },
    onError: (err) => {
      toast({
        title: "Action failed",
        description: formatApiErrorMessage(err, "Failed to execute action"),
        variant: "destructive",
      });
      setPendingAction(null);
    },
  });

  const handleDelete = async () => {
    if (isDeletingLocal || deleteMutation.isPending) return;
    setIsDeletingLocal(true);
    onDeleteStateChange?.(true);
    try {
      await queryClient.cancelQueries({
        queryKey: adminKeys.modelDetail(modelName, objectId),
      });
      await deleteMutation.mutateAsync(objectId);
      setIsDeleted(true);
      queryClient.removeQueries({
        queryKey: adminKeys.modelDetail(modelName, objectId),
      });
      bypassBlockRef.current = true;
      onNavigateList();
      toast({
        title: "Record deleted",
        description: `${metadata?.verbose_name || "Record"} #${objectId} was successfully removed.`,
      });
    } catch (err) {
      setIsDeleted(false);
      onDeleteStateChange?.(false);
      toast({
        title: "Deletion failed",
        description: formatApiErrorMessage(err, "Failed to delete record."),
        variant: "destructive",
      });
    } finally {
      setIsDeletingLocal(false);
      setDeleteDialogOpen(false);
    }
  };

  const handleExecuteAction = (action: ActionMetadata) => {
    if (action.confirmation || action.dangerous) {
      setPendingAction(action);
    } else {
      actionMutation.mutate(action.name);
    }
  };

  return {
    deleteDialogOpen,
    setDeleteDialogOpen,
    isDeleting: isDeletingLocal || deleteMutation.isPending,
    isDeleted,
    pendingAction,
    setPendingAction,
    actionPending: actionMutation.isPending,
    executePendingAction: () => {
      if (pendingAction) {
        actionMutation.mutate(pendingAction.name);
      }
    },
    handleDelete,
    handleExecuteAction,
  };
}
