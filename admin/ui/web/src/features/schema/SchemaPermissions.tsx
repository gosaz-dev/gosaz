import { Check, X } from "lucide-react";
import type { ActionMetadata, PermissionMetadata } from "../../api/types";
import { SchemaActions } from "./SchemaActions";

interface SchemaPermissionsProps {
  permissions?: PermissionMetadata | null;
  actions?: ActionMetadata[] | null;
}

const PERMISSION_ENTRIES: Array<{
  key: keyof PermissionMetadata;
  label: string;
}> = [
  { key: "view", label: "view" },
  { key: "add", label: "add" },
  { key: "change", label: "change" },
  { key: "delete", label: "delete" },
];

export function SchemaPermissions({
  permissions,
  actions,
}: SchemaPermissionsProps) {
  return (
    <section
      aria-labelledby="schema-permissions-heading"
      className="overflow-hidden rounded-lg border border-border bg-surface-2"
    >
      <header className="border-b border-border px-4 py-3">
        <h2
          id="schema-permissions-heading"
          className="font-display text-lead text-foreground"
        >
          Your permissions
        </h2>
      </header>
      <div className="space-y-4 p-4">
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
          {PERMISSION_ENTRIES.map(({ key, label }) => {
            const allowed = Boolean(permissions?.[key]);
            return (
              <div
                key={key}
                className="flex flex-col items-center justify-center rounded border border-border bg-surface-1 px-3 py-2.5 text-center"
              >
                {allowed ? (
                  <Check
                    className="h-4 w-4 text-success"
                    aria-hidden="true"
                  />
                ) : (
                  <X
                    className="h-4 w-4 text-subtle-foreground"
                    aria-hidden="true"
                  />
                )}
                <span className="mt-1 text-body font-medium text-foreground">
                  {label}
                </span>
                <span className="sr-only">
                  {allowed ? "allowed" : "denied"}
                </span>
              </div>
            );
          })}
        </div>

        {Array.isArray(actions) && <SchemaActions actions={actions} />}
      </div>
    </section>
  );
}
