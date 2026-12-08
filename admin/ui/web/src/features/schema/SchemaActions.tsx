import type { ActionMetadata } from "../../api/types";
import { StatusBadge } from "../../components/ui/status-badge";

interface SchemaActionsProps {
  actions?: ActionMetadata[] | null;
}

export function SchemaActions({ actions }: SchemaActionsProps) {
  const safeActions = Array.isArray(actions) ? actions : [];
  return (
    <div className="space-y-2 border-t border-border-subtle pt-3">
      <h3 className="text-micro uppercase text-subtle-foreground">Actions</h3>
      {safeActions.length === 0 ? (
        <p className="text-meta text-subtle-foreground">
          No bulk actions configured.
        </p>
      ) : (
        <div className="flex flex-wrap gap-1.5">
          {safeActions.map((action) =>
            action.dangerous ? (
              <StatusBadge key={action.name} tone="danger">
                {action.label || action.name} · dangerous
              </StatusBadge>
            ) : (
              <span
                key={action.name}
                className="inline-flex items-center rounded-sm border border-border bg-surface-1 px-2 py-0.5 text-meta text-foreground"
              >
                {action.label || action.name}
              </span>
            )
          )}
        </div>
      )}
    </div>
  );
}
