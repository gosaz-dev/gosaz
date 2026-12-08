import type { RelationMetadata } from "../../api/types";
import { EmptyValue } from "../../components/ui/empty-state";

interface SchemaRelationsProps {
  relations?: RelationMetadata[] | null;
  registeredModels: Set<string>;
  onSelectModel: (modelName: string) => void;
}

export function SchemaRelations({
  relations,
  registeredModels,
  onSelectModel,
}: SchemaRelationsProps) {
  const safeRelations = Array.isArray(relations) ? relations : [];
  if (safeRelations.length === 0) return null;

  return (
    <section
      aria-labelledby="schema-relations-heading"
      className="overflow-hidden rounded-lg border border-border bg-surface-2"
    >
      <header className="border-b border-border px-4 py-3">
        <h2
          id="schema-relations-heading"
          className="font-display text-lead text-foreground"
        >
          Relations
        </h2>
      </header>
      <div className="overflow-x-auto">
        <table className="w-full border-collapse text-body">
          <thead>
            <tr className="border-b border-border text-left text-meta font-medium text-subtle-foreground">
              <th scope="col" className="px-4 py-2.5">
                Relation
              </th>
              <th scope="col" className="px-4 py-2.5">
                Type
              </th>
              <th scope="col" className="px-4 py-2.5">
                Target
              </th>
            </tr>
          </thead>
          <tbody>
            {safeRelations.map((rel, idx) => {
              const targetModel = rel?.related_model ?? "";
              const targetRegistered =
                Boolean(targetModel) && registeredModels.has(targetModel);
              const relationType =
                typeof rel?.type === "string" && rel.type.trim() !== ""
                  ? rel.type.replace(/_/g, " ")
                  : null;

              return (
                <tr
                  key={`${rel?.name ?? idx}-${targetModel}`}
                  className="border-b border-border-subtle last:border-b-0"
                >
                  <td className="px-4 py-2.5 font-mono text-foreground">
                    {rel?.name || <EmptyValue />}
                  </td>
                  <td className="px-4 py-2.5 text-muted-foreground">
                    {relationType ? (
                      <>
                        {relationType}
                        {rel?.inline ? " · inline" : ""}
                      </>
                    ) : (
                      <EmptyValue />
                    )}
                  </td>
                  <td className="px-4 py-2.5 font-mono">
                    {targetRegistered ? (
                      <button
                        type="button"
                        onClick={() => onSelectModel(targetModel)}
                        className="text-primary-ink hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                      >
                        {targetModel}
                      </button>
                    ) : targetModel ? (
                      <span className="text-foreground">{targetModel}</span>
                    ) : (
                      <EmptyValue />
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </section>
  );
}
