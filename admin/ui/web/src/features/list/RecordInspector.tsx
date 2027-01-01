import { useId, useRef, useSyncExternalStore } from "react";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import type { useNavigate } from "@tanstack/react-router";
import { ExternalLink, Loader2, Trash2, X } from "lucide-react";
import type { FieldMetadata, Metadata, RelationMetadata } from "../../api/types";
import { useModelDetail, useModelHistory } from "../../api/hooks/adminHooks";
import { Button } from "../../components/ui/button";
import {
  Dialog,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogTitle,
} from "../../components/ui/dialog";
import { EmptyValue } from "../../components/ui/empty-state";
import { StatusBadge } from "../../components/ui/status-badge";
import {
  choiceTone,
  formatCalendarOrTimestamp,
  isZeroTimeValue,
} from "../../components/list/ListCell";
import {
  fieldTypeKind,
  isDateFieldType,
  isNumericFieldType,
  isUnsetForeignKey,
} from "../../lib/field-types";

export interface RecordInspectorProps {
  modelName: string;
  recordId: string;
  metadata: Metadata;
  fallbackRecord?: Record<string, any>;
  display?: Record<string, Record<string, string>>;
  navigate: ReturnType<typeof useNavigate>;
  onClose: () => void;
  onDelete: (id: string | number) => void;
}

function formatInspectorDate(val: unknown): string {
  try {
    const d = new Date(val as string | number);
    if (isNaN(d.getTime())) return String(val);
    return d.toLocaleString(undefined, {
      year: "numeric",
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  } catch {
    return String(val);
  }
}

function renderFieldValue(
  field: FieldMetadata,
  val: unknown,
  relation?: RelationMetadata,
  display?: Record<string, Record<string, string>>
) {
  const isDate =
    isDateFieldType(field.type) ||
    field.name.endsWith("_at") ||
    field.name.endsWith("_date");
  if (
    val === null ||
    val === undefined ||
    val === "" ||
    isZeroTimeValue(val, isDate) ||
    (relation !== undefined && isUnsetForeignKey(val))
  ) {
    return <EmptyValue />;
  }
  if (fieldTypeKind(field.type) === "boolean" || typeof val === "boolean") {
    return (
      <StatusBadge tone={val ? "success" : "danger"} dot>
        {val ? "Yes" : "No"}
      </StatusBadge>
    );
  }
  const matchedChoice = field.choices?.find(
    (c) => String(c.value) === String(val)
  );
  if (matchedChoice) {
    return (
      <StatusBadge tone={choiceTone(val)} dot>
        {matchedChoice.label}
      </StatusBadge>
    );
  }
  if (isDate) {
    return (
      <span className="font-mono text-meta tabular-nums text-muted-foreground">
        {fieldTypeKind(field.type) === "date"
          ? formatCalendarOrTimestamp(val)
          : formatInspectorDate(val)}
      </span>
    );
  }
  if (relation) {
    const labels = display?.[relation.name] ?? display?.[field.name];
    const label = labels?.[String(val)];
    if (typeof label === "string" && label.trim() !== "") {
      return (
        <span className="truncate">
          {label}{" "}
          <span className="font-mono text-meta text-muted-foreground tabular-nums">
            #{String(val)}
          </span>
        </span>
      );
    }
    return (
      <span className="font-mono text-meta tabular-nums text-muted-foreground">
        #{String(val)}
      </span>
    );
  }
  if (
    field.name === "id" ||
    isNumericFieldType(field.type) ||
    typeof val === "number"
  ) {
    return <span className="font-mono tabular-nums">{String(val)}</span>;
  }
  if (typeof val === "object") {
    return (
      <pre className="w-full overflow-x-auto rounded border border-border-subtle bg-surface-sunken px-2.5 py-2 font-mono text-micro leading-relaxed text-foreground whitespace-pre-wrap break-words">
        {JSON.stringify(val, null, 2)}
      </pre>
    );
  }
  return <span className="break-words">{String(val)}</span>;
}

const NARROW_INSPECTOR_QUERY = "(max-width: 1099.98px)";

function subscribeNarrowViewport(callback: () => void): () => void {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return () => {};
  }
  const mql = window.matchMedia(NARROW_INSPECTOR_QUERY);
  if (typeof mql.addEventListener === "function") {
    mql.addEventListener("change", callback);
    return () => mql.removeEventListener("change", callback);
  }
  mql.addListener(callback);
  return () => mql.removeListener(callback);
}

function getNarrowViewportSnapshot(): boolean {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return false;
  }
  return window.matchMedia(NARROW_INSPECTOR_QUERY).matches;
}

function useIsNarrowViewport(): boolean {
  return useSyncExternalStore(
    subscribeNarrowViewport,
    getNarrowViewportSnapshot,
    () => false
  );
}

/**
 * Contextual right-hand record inspector for the workbench list view.
 * Renders sticky beside the table on wide viewports (>=1100px) and as a modal
 * dialog sheet on narrower screens (<1100px).
 */
export function RecordInspector({
  modelName,
  recordId,
  metadata,
  fallbackRecord,
  display,
  navigate,
  onClose,
  onDelete,
}: RecordInspectorProps) {
  const headingId = useId();
  const dialogContentRef = useRef<HTMLDivElement>(null);
  const previousFocusRef = useRef<HTMLElement | null>(null);
  const isNarrow = useIsNarrowViewport();
  const {
    data: detailData,
    isLoading: detailLoading,
    error: detailError,
    refetch: refetchDetail,
  } = useModelDetail<Record<string, any>>(modelName, recordId, {
    enabled: Boolean(modelName && recordId),
  });
  const { data: historyData, isLoading: historyLoading } = useModelHistory(
    modelName,
    recordId,
    { enabled: Boolean(modelName && recordId) }
  );

  const record = detailData ?? fallbackRecord;
  const primaryTitle =
    record?.name ||
    record?.title ||
    record?.label ||
    record?.email ||
    record?.username ||
    `${metadata.verbose_name} #${recordId}`;

  const relationByField = new Map<string, RelationMetadata>();
  (metadata.relations ?? []).forEach((rel) => {
    if (!rel?.name) return;
    relationByField.set(rel.name, rel);
    relationByField.set(`${rel.name}_id`, rel);
  });

  const recentHistory = (historyData?.entries ?? []).slice(0, 5);

  const inspectorContent = (
    <>
      <header className="border-b border-border bg-surface-sunken/50 px-4 py-3.5 space-y-3">
        <div className="flex items-start justify-between gap-2">
          <div className="min-w-0">
            <div className="flex items-center gap-2">
              {isNarrow ? (
                <DialogTitle className="font-display text-lead text-foreground truncate">
                  {primaryTitle}
                </DialogTitle>
              ) : (
                <h2
                  id={headingId}
                  className="font-display text-lead text-foreground truncate"
                >
                  {primaryTitle}
                </h2>
              )}
              {!String(primaryTitle).includes(`#${recordId}`) && (
                <span className="rounded-sm border border-border bg-surface-2 px-1.5 py-0.5 font-mono text-micro text-muted-foreground tabular-nums shrink-0">
                  #{recordId}
                </span>
              )}
            </div>
            {isNarrow ? (
              <DialogDescription className="text-meta text-muted-foreground mt-0.5">
                {metadata.verbose_name}
              </DialogDescription>
            ) : (
              <p className="text-meta text-muted-foreground mt-0.5">
                {metadata.verbose_name}
              </p>
            )}
          </div>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            data-testid="inspector-close"
            aria-label="Close inspector"
            onClick={onClose}
            className="h-7 w-7 shrink-0 text-muted-foreground hover:text-foreground"
          >
            <X className="h-4 w-4" aria-hidden />
          </Button>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button
            type="button"
            variant="outline"
            size="sm"
            data-testid="inspector-open-full"
            onClick={() =>
              navigate({
                to: metadata.permissions.change ? "/$model/$id" : "/$model/$id/view",
                params: { model: modelName, id: String(recordId) },
              })
            }
            className="h-8 gap-1.5 text-meta font-medium"
          >
            <ExternalLink className="h-3.5 w-3.5" aria-hidden />
            <span>Open full record</span>
          </Button>
          {metadata.permissions.delete && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              data-testid="inspector-delete"
              onClick={() => onDelete(recordId)}
              className="h-8 gap-1.5 text-meta font-medium text-danger hover:bg-danger-surface hover:text-danger"
            >
              <Trash2 className="h-3.5 w-3.5" aria-hidden />
              <span>Delete</span>
            </Button>
          )}
        </div>
      </header>

      <div className="flex-1 overflow-y-auto p-4 space-y-6">
        <section aria-label="Record fields" className="space-y-2">
          <h3 className="text-micro text-muted-foreground uppercase tracking-wider">
            Fields
          </h3>
          {detailLoading && !record ? (
            <div
              role="status"
              className="flex items-center gap-2 py-6 text-meta text-muted-foreground"
            >
              <Loader2 className="h-4 w-4 animate-spin" aria-hidden />
              <span>Loading record…</span>
            </div>
          ) : detailError && !record ? (
            <div
              role="alert"
              className="flex flex-col items-start gap-2.5 rounded border border-border-subtle bg-danger-surface p-3 text-meta text-danger"
            >
              <p>Could not load record details.</p>
              <Button
                type="button"
                variant="outline"
                size="sm"
                data-testid="inspector-retry"
                onClick={() => refetchDetail?.()}
                className="h-7 text-meta"
              >
                Retry
              </Button>
            </div>
          ) : record ? (
            <dl className="divide-y divide-border-subtle border-y border-border-subtle">
              {metadata.fields.map((field) => (
                <div
                  key={field.name}
                  className="grid grid-cols-[120px_minmax(0,1fr)] items-start gap-3 py-2.5 text-body"
                >
                  <dt className="pt-0.5 text-meta text-muted-foreground truncate">
                    {field.label || field.name}
                  </dt>
                  <dd className="min-w-0 text-foreground flex items-start">
                    {renderFieldValue(
                      field,
                      record[field.name],
                      relationByField.get(field.name),
                      display
                    )}
                  </dd>
                </div>
              ))}
            </dl>
          ) : null}
        </section>

        <section aria-label="Recent history" className="space-y-2.5">
          <h3 className="text-micro text-muted-foreground uppercase tracking-wider">
            Recent history
          </h3>
          {historyLoading ? (
            <div
              role="status"
              className="flex items-center gap-2 py-2 text-meta text-muted-foreground"
            >
              <Loader2 className="h-3.5 w-3.5 animate-spin" aria-hidden />
              <span>Loading history…</span>
            </div>
          ) : recentHistory.length === 0 ? (
            <p className="text-meta text-muted-foreground">
              No history entries yet.
            </p>
          ) : (
            <ol
              data-testid="inspector-history"
              className="space-y-3 border-l border-border-strong pl-3.5 ml-1"
            >
              {recentHistory.map((entry) => (
                <li key={entry.id} className="text-meta space-y-0.5">
                  <div className="flex items-baseline justify-between gap-2">
                    <span className="font-medium text-foreground">
                      {entry.user_name || entry.user_id || "System"}
                      {entry.action ? ` · ${entry.action}` : ""}
                    </span>
                    <span className="font-mono text-micro text-muted-foreground tabular-nums shrink-0">
                      {formatInspectorDate(entry.timestamp)}
                    </span>
                  </div>
                  {entry.change_stats && (
                    <p className="font-mono text-micro text-muted-foreground break-words">
                      {entry.change_stats}
                    </p>
                  )}
                </li>
              ))}
            </ol>
          )}
        </section>
      </div>
    </>
  );

  if (isNarrow) {
    return (
      <Dialog
        open
        onOpenChange={(open) => {
          if (!open) onClose();
        }}
      >
        <DialogPortal>
          <DialogOverlay className="fixed inset-0 z-40 bg-background/60" />
          <DialogPrimitive.Content
            ref={dialogContentRef}
            data-testid="record-inspector"
            onOpenAutoFocus={() => {
              if (
                document.activeElement instanceof HTMLElement &&
                !dialogContentRef.current?.contains(document.activeElement)
              ) {
                previousFocusRef.current = document.activeElement;
              }
            }}
            onCloseAutoFocus={(event) => {
              event.preventDefault();
              if (
                document.activeElement &&
                document.activeElement !== document.body &&
                !dialogContentRef.current?.contains(document.activeElement)
              ) {
                return;
              }
              const prev = previousFocusRef.current;
              if (prev && prev.isConnected) {
                prev.focus();
              }
            }}
            className="fixed inset-y-0 right-0 z-50 flex w-full max-w-[420px] flex-col border-l border-border-subtle bg-surface-2 shadow-dialog focus:outline-none"
          >
            {inspectorContent}
          </DialogPrimitive.Content>
        </DialogPortal>
      </Dialog>
    );
  }

  return (
    <aside
      role="complementary"
      aria-labelledby={headingId}
      data-testid="record-inspector"
      className="sticky top-[52px] flex h-[calc(100vh-52px)] w-[420px] flex-col border-l border-border-subtle bg-surface-2"
    >
      {inspectorContent}
    </aside>
  );
}
