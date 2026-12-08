import { createElement } from "react";
import type { ActionMetadata, BulkActionRequest, Metadata } from "../../api/types";
import { ConfirmationDialog } from "../../components/ui/confirmation-dialog";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "../../components/ui/dialog";
import { getActionForm } from "../../lib/extensions/api";
import { SaveViewDialog } from "../../components/list/SaveViewDialog";

export interface ListDialogsProps {
  metadata: Metadata;
  selectedCount: number;
  saveViewOpen: boolean;
  setSaveViewOpen: (open: boolean) => void;
  saveViewName: string;
  setSaveViewName: (name: string) => void;
  onSaveViewConfirm: () => void;
  saveViewPending: boolean;
  deleteId: string | number | null;
  setDeleteId: (id: string | number | null) => void;
  onDeleteConfirm: () => void | Promise<unknown>;
  bulkAction: ActionMetadata | null;
  setBulkAction: (action: ActionMetadata | null) => void;
  onBulkActionConfirm: (params?: BulkActionRequest["params"]) => void;
  bulkActionPending: boolean;
  modelName: string;
  selectedIds: BulkActionRequest["ids"];
  bulkDeleteConfirmOpen: boolean;
  setBulkDeleteConfirmOpen: (open: boolean) => void;
  onBulkDeleteConfirm: () => void | Promise<unknown>;
}

/**
 * Confirmation and save-view modal dialogs for ModelListPage.
 */
export function ListDialogs({
  metadata,
  selectedCount,
  saveViewOpen,
  setSaveViewOpen,
  saveViewName,
  setSaveViewName,
  onSaveViewConfirm,
  saveViewPending,
  deleteId,
  setDeleteId,
  onDeleteConfirm,
  bulkAction,
  setBulkAction,
  onBulkActionConfirm,
  bulkActionPending,
  modelName,
  selectedIds,
  bulkDeleteConfirmOpen,
  setBulkDeleteConfirmOpen,
  onBulkDeleteConfirm,
}: ListDialogsProps) {
  const countNoun = selectedCount === 1 ? "record" : "records";

  const ActionForm = bulkAction && getActionForm(bulkAction.name);
  const actionTitle = `Confirm ${bulkAction?.label}`;
  const actionDescription = bulkAction?.confirmation
    ? `${bulkAction.confirmation} (${selectedCount} ${countNoun} selected)`
    : `Are you sure you want to run "${bulkAction?.label}" on ${selectedCount} selected ${countNoun}?`;
  const onActionOpenChange = (open: boolean) => {
    if (!open) setBulkAction(null);
  };

  return (
    <>
      <SaveViewDialog
        open={saveViewOpen}
        onOpenChange={setSaveViewOpen}
        name={saveViewName}
        onNameChange={setSaveViewName}
        onConfirm={onSaveViewConfirm}
        pending={saveViewPending}
      />

      <ConfirmationDialog
        open={deleteId !== null}
        onOpenChange={(open) => !open && setDeleteId(null)}
        testId="delete-dialog"
        title="Delete Item"
        description="Are you sure you want to delete this item? This action cannot be undone."
        confirmLabel="Delete"
        variant="destructive"
        onConfirm={onDeleteConfirm}
      />

      {ActionForm ? (
        <Dialog open onOpenChange={onActionOpenChange}>
          <DialogContent data-testid="bulk-action-dialog">
            <DialogHeader>
              <DialogTitle>{actionTitle}</DialogTitle>
              <DialogDescription>{actionDescription}</DialogDescription>
            </DialogHeader>
            {createElement(ActionForm, {
              model: modelName,
              ids: selectedIds,
              pending: bulkActionPending,
              onSubmit: onBulkActionConfirm,
            })}
          </DialogContent>
        </Dialog>
      ) : (
        <ConfirmationDialog
          open={!!bulkAction}
          onOpenChange={onActionOpenChange}
          testId="bulk-action-dialog"
          title={actionTitle}
          description={actionDescription}
          variant={bulkAction?.dangerous ? "destructive" : "default"}
          confirmLabel="Confirm"
          onConfirm={() => onBulkActionConfirm()}
        />
      )}

      <ConfirmationDialog
        open={bulkDeleteConfirmOpen}
        onOpenChange={setBulkDeleteConfirmOpen}
        testId="bulk-delete-dialog"
        title={`Delete ${selectedCount} ${selectedCount === 1 ? metadata.verbose_name : metadata.verbose_name_plural}`}
        description={`Are you sure you want to delete ${selectedCount} selected records? This action cannot be undone.`}
        confirmLabel="Delete Selected"
        variant="destructive"
        onConfirm={onBulkDeleteConfirm}
      />
    </>
  );
}
