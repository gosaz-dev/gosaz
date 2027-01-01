import { useState, type KeyboardEvent } from "react";
import { Bookmark, MoreHorizontal, Trash2 } from "lucide-react";
import type { SavedView } from "../../api/types";
import { ConfirmationDialog } from "../../components/ui/confirmation-dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "../../components/ui/dropdown-menu";
import { cn } from "../../lib/utils";

export interface ListViewTabsProps {
  savedViews: SavedView[];
  selectedSavedView: string;
  totalCount?: number;
  onSelectView: (viewId: string) => void;
  onOpenSaveView: () => void;
  onDeleteView: (viewId: string) => void | Promise<unknown>;
  deletePending?: boolean;
}

/**
 * Moves focus between tabs per the WAI-ARIA tabs pattern. Activation stays
 * manual (Enter or Space) because switching views refetches the list.
 */
function handleTablistKeyDown(event: KeyboardEvent<HTMLDivElement>) {
  const tabs = Array.from(
    event.currentTarget.querySelectorAll<HTMLElement>('[role="tab"]')
  );
  const current = tabs.indexOf(event.target as HTMLElement);
  if (current === -1 || tabs.length === 0) return;
  let next: number;
  switch (event.key) {
    case "ArrowRight":
      next = (current + 1) % tabs.length;
      break;
    case "ArrowLeft":
      next = (current - 1 + tabs.length) % tabs.length;
      break;
    case "Home":
      next = 0;
      break;
    case "End":
      next = tabs.length - 1;
      break;
    default:
      return;
  }
  event.preventDefault();
  tabs[next].focus();
}

/**
 * Horizontal tab strip for "All" and saved views, with a "+ Save view" trigger
 * and per-tab menu for deleting a saved view.
 */
export function ListViewTabs({
  savedViews,
  selectedSavedView,
  totalCount,
  onSelectView,
  onOpenSaveView,
  onDeleteView,
  deletePending = false,
}: ListViewTabsProps) {
  const [pendingDeleteView, setPendingDeleteView] = useState<SavedView | null>(
    null
  );
  const activeSavedView =
    savedViews.find((view) => view.id === selectedSavedView) ?? null;
  // The single tab stop; falls back to "All" when the selected view is gone.
  const tabStopId = activeSavedView ? activeSavedView.id : "";

  return (
    <>
    <div className="flex items-center gap-1 border-b border-border-subtle overflow-x-auto overflow-y-hidden">
      <div
        role="tablist"
        aria-label="Saved views"
        className="flex items-center gap-1"
        onKeyDown={handleTablistKeyDown}
      >
        <button
          type="button"
          role="tab"
          aria-selected={selectedSavedView === ""}
          tabIndex={tabStopId === "" ? 0 : -1}
          data-testid="view-tab-all"
          onClick={() => onSelectView("")}
          className={cn(
            "relative inline-flex h-9 shrink-0 items-center gap-2 whitespace-nowrap border-b-2 px-3 text-ui transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring",
            selectedSavedView === ""
              ? "border-primary text-foreground font-medium"
              : "border-transparent text-muted-foreground hover:text-foreground"
          )}
        >
          <span>All</span>
          {typeof totalCount === "number" && (
            <span className="font-mono text-micro text-muted-foreground tabular-nums">
              {totalCount.toLocaleString()}
            </span>
          )}
        </button>

        {savedViews.map((view) => {
          const isSelected = selectedSavedView === view.id;
          return (
            <button
              key={view.id}
              type="button"
              role="tab"
              aria-selected={isSelected}
              tabIndex={tabStopId === view.id ? 0 : -1}
              data-testid={`view-tab-${view.id}`}
              onClick={() => onSelectView(view.id)}
              className={cn(
                "relative inline-flex h-9 shrink-0 items-center whitespace-nowrap border-b-2 px-3 text-ui transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring",
                isSelected
                  ? "border-primary text-foreground font-medium"
                  : "border-transparent text-muted-foreground hover:text-foreground"
              )}
            >
              {view.name}
            </button>
          );
        })}
      </div>

      <div className="flex shrink-0 items-center gap-1">
        {activeSavedView && (
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <button
                type="button"
                data-testid={`view-tab-menu-${activeSavedView.id}`}
                aria-label={`Options for ${activeSavedView.name}`}
                className="inline-flex h-7 w-7 items-center justify-center rounded-sm text-muted-foreground hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                <MoreHorizontal className="h-3.5 w-3.5" aria-hidden />
              </button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem
                data-testid={`delete-view-${activeSavedView.id}`}
                disabled={deletePending}
                onClick={() => setPendingDeleteView(activeSavedView)}
                className="gap-2 text-danger focus:text-danger cursor-pointer"
              >
                <Trash2 className="h-3.5 w-3.5" aria-hidden />
                <span>Delete view</span>
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        )}

        <button
          type="button"
          data-testid="save-view-button"
          onClick={onOpenSaveView}
          className="inline-flex h-9 shrink-0 items-center gap-1.5 whitespace-nowrap px-3 text-meta text-muted-foreground hover:text-foreground transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <Bookmark className="h-3.5 w-3.5" aria-hidden />
          <span>+ Save view</span>
        </button>
      </div>
    </div>

    <ConfirmationDialog
      open={pendingDeleteView !== null}
      onOpenChange={(open) => {
        if (!open) setPendingDeleteView(null);
      }}
      testId="delete-view-dialog"
      title="Delete saved view"
      description={
        pendingDeleteView
          ? `Are you sure you want to delete the saved view "${pendingDeleteView.name}"? This action cannot be undone.`
          : ""
      }
      confirmLabel="Delete"
      variant="destructive"
      onConfirm={() => {
        if (!pendingDeleteView) return;
        return onDeleteView(pendingDeleteView.id);
      }}
    />
    </>
  );
}
