import { Loader2, Trash2, X, Zap } from "lucide-react";
import type { ActionMetadata, PermissionMetadata } from "../../api/types";
import { Button } from "../../components/ui/button";
import { cn } from "../../lib/utils";

export interface BulkBarProps {
  selectedIds: (string | number)[];
  onClear: () => void;
  actions: ActionMetadata[];
  permissions: PermissionMetadata;
  onActionClick: (action: ActionMetadata) => void;
  actionLoading: boolean;
  onBulkDelete: () => void;
  bulkDeletePending: boolean;
}

/**
 * Checks whether the current user's model permissions allow executing a bulk
 * action. Backend actions always require change permission plus any declared
 * action permissions (e.g. "delete", "add", or "<model>.delete").
 */
export function canRunBulkAction(
  action: ActionMetadata,
  permissions: PermissionMetadata
): boolean {
  if (!permissions.change) return false;
  if (!action.permissions || action.permissions.length === 0) return true;
  return action.permissions.every((raw) => {
    const perm = String(raw).trim().toLowerCase().split(".").pop();
    if (perm === "add") return permissions.add;
    if (perm === "change") return permissions.change;
    if (perm === "delete") return permissions.delete;
    if (perm === "view") return permissions.view;
    return true;
  });
}

/**
 * Floating bottom-center action bar displayed whenever one or more table
 * rows are selected.
 */
export function BulkBar({
  selectedIds,
  onClear,
  actions,
  permissions,
  onActionClick,
  actionLoading,
  onBulkDelete,
  bulkDeletePending,
}: BulkBarProps) {
  if (selectedIds.length === 0) return null;

  const allowedActions = actions.filter((action) =>
    canRunBulkAction(action, permissions)
  );

  return (
    <div
      role="toolbar"
      aria-label="Bulk actions"
      data-testid="bulk-toolbar"
      className="fixed bottom-5 left-1/2 z-30 -translate-x-1/2 flex max-w-[calc(100%-2rem)] flex-wrap items-center gap-1.5 rounded-lg bg-foreground px-3.5 py-1.5 text-background shadow-dialog"
    >
      <span className="font-mono text-meta font-medium tabular-nums mr-1">
        {selectedIds.length} selected
      </span>

      <Button
        type="button"
        variant="ghost"
        size="sm"
        data-testid="bulk-cancel"
        onClick={onClear}
        className="h-7 px-2 text-meta text-background/80 hover:bg-background/15 hover:text-background"
      >
        <X className="h-3.5 w-3.5 mr-1" aria-hidden />
        Clear
      </Button>

      {(allowedActions.length > 0 || permissions.delete) && (
        <div className="h-4 w-px bg-background/20 mx-0.5" aria-hidden />
      )}

      {allowedActions.map((action) => (
        <Button
          key={action.name}
          type="button"
          variant="ghost"
          size="sm"
          data-testid={`bulk-action-${action.name}`}
          onClick={() => onActionClick(action)}
          disabled={actionLoading}
          className={cn(
            "h-7 px-2.5 text-meta font-medium text-background hover:bg-background/15 hover:text-background",
            action.dangerous && "underline decoration-danger/70 underline-offset-4"
          )}
        >
          {actionLoading ? (
            <Loader2 className="h-3 w-3 animate-spin mr-1.5" aria-hidden />
          ) : (
            <Zap className="h-3 w-3 mr-1.5 opacity-80" aria-hidden />
          )}
          {action.label}
        </Button>
      ))}

      {permissions.delete && (
        <Button
          type="button"
          variant="destructive"
          size="sm"
          data-testid="bulk-delete-button"
          onClick={onBulkDelete}
          disabled={bulkDeletePending}
          className="h-7 px-2.5 text-meta font-medium gap-1.5"
        >
          {bulkDeletePending ? (
            <Loader2 className="h-3 w-3 animate-spin" aria-hidden />
          ) : (
            <Trash2 className="h-3 w-3" aria-hidden />
          )}
          Delete (
          <span className="font-mono tabular-nums">{selectedIds.length}</span>)
        </Button>
      )}
    </div>
  );
}
