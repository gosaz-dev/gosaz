import type { FieldsetMetadata } from "../../api/types";
import { EmptyValue } from "../../components/ui/empty-state";

interface SchemaFieldsetsProps {
  fieldsets?: FieldsetMetadata[] | null;
}

export function SchemaFieldsets({ fieldsets }: SchemaFieldsetsProps) {
  const safeFieldsets = Array.isArray(fieldsets) ? fieldsets : [];
  if (safeFieldsets.length === 0) return null;

  return (
    <section
      aria-labelledby="schema-fieldsets-heading"
      className="overflow-hidden rounded-lg border border-border bg-surface-2"
    >
      <header className="border-b border-border px-4 py-3">
        <h2
          id="schema-fieldsets-heading"
          className="font-display text-lead text-foreground"
        >
          Fieldsets
        </h2>
      </header>
      <ul className="divide-y divide-border-subtle">
        {safeFieldsets.map((fs, idx) => {
          const fsFields = Array.isArray(fs?.fields) ? fs.fields : [];
          return (
            <li key={fs?.name || idx} className="space-y-1.5 px-4 py-3">
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-body font-medium text-foreground">
                  {fs?.name || <EmptyValue />}
                </span>
                {fs?.collapsed && (
                  <span className="rounded-sm border border-border bg-surface-1 px-1.5 py-0.5 text-meta text-subtle-foreground">
                    collapsed
                  </span>
                )}
              </div>
              {fs?.description && (
                <p className="text-meta text-muted-foreground">
                  {fs.description}
                </p>
              )}
              <div className="flex flex-wrap gap-1.5">
                {fsFields.length > 0 ? (
                  fsFields.map((fieldName) => (
                    <span
                      key={fieldName}
                      className="rounded-sm border border-border bg-surface-1 px-1.5 py-0.5 font-mono text-meta text-muted-foreground"
                    >
                      {fieldName}
                    </span>
                  ))
                ) : (
                  <EmptyValue />
                )}
              </div>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
