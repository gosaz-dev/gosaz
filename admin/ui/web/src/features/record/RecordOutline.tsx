import { useState } from "react";
import { ChevronDown, ChevronRight } from "lucide-react";
import type { Metadata } from "../../api/types";
import { isZeroTime } from "../../components/form/datetime";
import { cn } from "../../lib/utils";
import type { OutlineSectionItem } from "./sections";

interface RecordOutlineProps {
  items: OutlineSectionItem[];
  activeSectionId: string;
  onSelectSection: (id: string) => void;
  metadata: Metadata;
  mode: "create" | "edit" | "detail";
  objectId: string;
  objectData?: Record<string, any>;
}

function formatMetaDate(val: unknown): string {
  if (!val || isZeroTime(val)) return "—";
  const d = new Date(String(val));
  if (Number.isNaN(d.getTime())) return String(val);
  return d.toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function RecordOutline({
  items,
  activeSectionId,
  onSelectSection,
  metadata,
  mode,
  objectId,
  objectData,
}: RecordOutlineProps) {
  const isExisting = mode === "edit" || mode === "detail";
  const [sectionsCollapsed, setSectionsCollapsed] = useState(false);
  const [metaCollapsed, setMetaCollapsed] = useState(false);

  return (
    <aside className="space-y-4 lg:sticky lg:top-20 lg:self-start">
      {items.length > 0 && (
        <div className="rounded-lg border border-border bg-surface-2 p-3.5">
          <button
            type="button"
            aria-expanded={!sectionsCollapsed}
            onClick={() => setSectionsCollapsed((v) => !v)}
            className={cn(
              "flex w-full items-center justify-between gap-2 text-left text-micro uppercase tracking-wider text-muted-foreground hover:text-foreground transition-colors",
              !sectionsCollapsed && "mb-2.5"
            )}
          >
            <span>On this record</span>
            {sectionsCollapsed ? (
              <ChevronRight className="h-3.5 w-3.5 shrink-0" aria-hidden />
            ) : (
              <ChevronDown className="h-3.5 w-3.5 shrink-0" aria-hidden />
            )}
          </button>
          {!sectionsCollapsed && (
          <nav aria-label="Record sections">
            <ul className="m-0 list-none space-y-0.5 p-0">
              {items.map((item) => {
                const isActive = activeSectionId === item.id;
                return (
                  <li key={item.id}>
                    <a
                      href={`#${item.id}`}
                      data-testid={item.testId}
                      aria-current={isActive ? "location" : undefined}
                      onClick={(e) => {
                        e.preventDefault();
                        onSelectSection(item.id);
                      }}
                      className={cn(
                        "flex items-center gap-2.5 rounded-sm px-2.5 py-1.5 text-body transition-colors",
                        isActive
                          ? "bg-surface-sunken font-medium text-foreground"
                          : "text-muted-foreground hover:bg-surface-sunken/60 hover:text-foreground"
                      )}
                    >
                      <span
                        aria-hidden="true"
                        className={cn(
                          "h-2 w-2 shrink-0 rounded-full border",
                          item.errorCount > 0
                            ? "border-danger bg-danger"
                            : item.changedCount > 0
                              ? "border-warning bg-warning"
                              : isActive
                                ? "border-primary bg-primary"
                                : "border-border-strong bg-transparent"
                        )}
                      />
                      <span className="min-w-0 flex-1 truncate">
                        {item.label}
                      </span>
                      {item.errorCount > 0 && (
                        <span className="font-mono text-micro text-danger">
                          {item.errorCount}
                        </span>
                      )}
                      {item.errorCount === 0 && item.changedCount > 0 && (
                        <span className="font-mono text-micro text-warning">
                          {item.changedCount}
                        </span>
                      )}
                    </a>
                  </li>
                );
              })}
            </ul>
          </nav>
          )}
        </div>
      )}

      {isExisting && objectData && (
        <div className="rounded-lg border border-border bg-surface-2 p-3.5">
          <button
            type="button"
            aria-expanded={!metaCollapsed}
            onClick={() => setMetaCollapsed((v) => !v)}
            className={cn(
              "flex w-full items-center justify-between gap-2 text-left text-micro uppercase tracking-wider text-muted-foreground hover:text-foreground transition-colors",
              !metaCollapsed && "mb-2.5"
            )}
          >
            <span>Record metadata</span>
            {metaCollapsed ? (
              <ChevronRight className="h-3.5 w-3.5 shrink-0" aria-hidden />
            ) : (
              <ChevronDown className="h-3.5 w-3.5 shrink-0" aria-hidden />
            )}
          </button>
          {!metaCollapsed && (
          <dl className="m-0 grid grid-cols-[auto_1fr] gap-x-3 gap-y-2 text-meta">
            <dt className="text-muted-foreground">ID</dt>
            <dd className="m-0 text-right font-mono tabular-nums text-foreground">
              {objectId}
            </dd>
            <dt className="text-muted-foreground">Model</dt>
            <dd className="m-0 truncate text-right font-mono text-foreground">
              {metadata.name}
            </dd>
            {objectData.created_at && (
              <>
                <dt className="text-muted-foreground">Created</dt>
                <dd className="m-0 whitespace-nowrap text-right font-mono tabular-nums text-foreground">
                  {formatMetaDate(objectData.created_at)}
                </dd>
              </>
            )}
            {objectData.updated_at && (
              <>
                <dt className="text-muted-foreground">Updated</dt>
                <dd className="m-0 whitespace-nowrap text-right font-mono tabular-nums text-foreground">
                  {formatMetaDate(objectData.updated_at)}
                </dd>
              </>
            )}
          </dl>
          )}
        </div>
      )}
    </aside>
  );
}
