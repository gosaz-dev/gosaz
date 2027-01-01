import { useEffect, useMemo, useRef, useState } from "react";
import {
  ArrowLeft,
  Check,
  Copy,
  Edit,
  Loader2,
  MoreHorizontal,
  Trash2,
} from "lucide-react";
import type { ActionMetadata, Metadata, PermissionMetadata } from "../../api/types";
import { Button } from "../../components/ui/button";
import { StatusBadge } from "../../components/ui/status-badge";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "../../components/ui/dropdown-menu";
import type { StatusTone } from "./sections";

function isActionAllowed(
  action: ActionMetadata,
  permissions: PermissionMetadata | undefined
): boolean {
  if (!permissions) return true;
  if (Array.isArray(action.permissions) && action.permissions.length > 0) {
    return action.permissions.every((perm) => {
      const normalized = perm.toLowerCase();
      if (normalized === "add") return Boolean(permissions.add);
      if (normalized === "change") return Boolean(permissions.change);
      if (normalized === "delete") return Boolean(permissions.delete);
      if (normalized === "view") return Boolean(permissions.view);
      return Boolean(permissions.change);
    });
  }
  if (action.dangerous || action.name.toLowerCase().includes("delete")) {
    return Boolean(permissions.delete);
  }
  // By default, record actions mutate data and require change permission.
  return Boolean(permissions.change);
}

interface RecordHeaderProps {
  metadata: Metadata;
  mode: "create" | "edit" | "detail";
  objectId: string;
  title: string;
  readOnly: boolean;
  canEdit?: boolean;
  statusInfo: { label: string; tone: StatusTone } | null;
  actions: ActionMetadata[];
  actionPending: boolean;
  deletePending?: boolean;
  onBack: () => void;
  onEdit?: () => void;
  onExecuteAction: (action: ActionMetadata) => void;
  onRequestDelete: () => void;
}

export function RecordHeader({
  metadata,
  mode,
  objectId,
  title,
  readOnly,
  canEdit = false,
  statusInfo,
  actions,
  actionPending,
  deletePending = false,
  onBack,
  onEdit,
  onExecuteAction,
  onRequestDelete,
}: RecordHeaderProps) {
  const [copiedId, setCopiedId] = useState(false);
  const copyTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const isExisting = mode === "edit" || mode === "detail";

  useEffect(() => {
    return () => {
      if (copyTimerRef.current) clearTimeout(copyTimerRef.current);
    };
  }, []);

  const visibleActions = useMemo(
    () =>
      actions.filter((action) =>
        isActionAllowed(action, metadata.permissions)
      ),
    [actions, metadata.permissions]
  );

  const copyId = async () => {
    if (!navigator.clipboard?.writeText) return;
    try {
      await navigator.clipboard.writeText(objectId);
      setCopiedId(true);
      if (copyTimerRef.current) clearTimeout(copyTimerRef.current);
      copyTimerRef.current = setTimeout(() => setCopiedId(false), 1500);
    } catch {
      setCopiedId(false);
    }
  };

  return (
    <header className="flex flex-col gap-3 border-b border-border-subtle pb-5">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="min-w-0 flex-1 space-y-1.5">
          <div className="flex flex-wrap items-center gap-2 text-micro text-muted-foreground">
            <button
              type="button"
              onClick={onBack}
              className="inline-flex items-center gap-1 hover:text-foreground transition-colors"
            >
              <ArrowLeft className="h-3 w-3" aria-hidden />
              <span>{metadata.verbose_name_plural}</span>
            </button>
            <span aria-hidden="true">/</span>
            <span>{metadata.verbose_name}</span>
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            <h1 className="font-display text-title text-foreground truncate">
              {title === `#${objectId}` ? `${metadata.verbose_name} #${objectId}` : title}
            </h1>
            {isExisting && objectId && (
              <span className="inline-flex items-center gap-1 rounded-sm border border-border bg-surface-sunken px-1.5 py-0.5 font-mono text-meta tabular-nums text-muted-foreground">
                {title !== `#${objectId}` && <>#{objectId}</>}
                <button
                  type="button"
                  onClick={copyId}
                  aria-label="Copy record ID"
                  title={`Copy ID #${objectId}`}
                  className="inline-flex items-center gap-1 text-subtle-foreground hover:text-foreground transition-colors"
                >
                  {copiedId ? (
                    <Check className="h-3 w-3 text-success" aria-hidden />
                  ) : (
                    <Copy className="h-3 w-3" aria-hidden />
                  )}
                  {title === `#${objectId}` && <span className="text-micro">Copy ID</span>}
                </button>
              </span>
            )}
            {statusInfo && (
              <StatusBadge tone={statusInfo.tone} dot>
                {statusInfo.label}
              </StatusBadge>
            )}
            {readOnly && (
              <StatusBadge tone="neutral">Read-only</StatusBadge>
            )}
          </div>

          {mode === "create" && (
            <p className="text-body text-muted-foreground">
              Fields marked <span className="text-primary">*</span> are required.
            </p>
          )}
        </div>

        {isExisting && (
          <div className="flex shrink-0 flex-wrap items-center gap-2">
            {mode === "detail" && canEdit && onEdit && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                data-testid="edit-record"
                onClick={onEdit}
                disabled={deletePending}
                className="gap-1.5"
              >
                <Edit className="h-3.5 w-3.5" aria-hidden />
                Edit
              </Button>
            )}

            {visibleActions.length > 0 && (
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={actionPending || deletePending}
                    data-testid="record-actions-trigger"
                    className="gap-1.5"
                  >
                    <MoreHorizontal className="h-4 w-4" aria-hidden />
                    Actions
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  {visibleActions.map((action) => (
                    <DropdownMenuItem
                      key={action.name}
                      onSelect={() => onExecuteAction(action)}
                      className={
                        action.dangerous
                          ? "text-danger focus:text-danger"
                          : undefined
                      }
                    >
                      {action.label}
                    </DropdownMenuItem>
                  ))}
                </DropdownMenuContent>
              </DropdownMenu>
            )}

            {metadata.permissions?.delete && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                data-testid="delete-record"
                disabled={deletePending}
                onClick={onRequestDelete}
                className="gap-1.5 border-danger/30 text-danger hover:bg-danger-surface hover:text-danger"
              >
                {deletePending ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" aria-hidden />
                ) : (
                  <Trash2 className="h-3.5 w-3.5" aria-hidden />
                )}
                {deletePending ? "Deleting…" : "Delete"}
              </Button>
            )}
          </div>
        )}
      </div>
    </header>
  );
}
