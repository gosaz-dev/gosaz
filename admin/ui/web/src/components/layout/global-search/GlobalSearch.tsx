import * as React from "react";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { Loader2, Search } from "lucide-react";
import { Command } from "cmdk";
import type { ModelListMetadata, SearchResultGroup } from "../../../api/types";
import { adminAPI } from "../../../api/client";
import { cn } from "../../../lib/utils";
import {
  Dialog,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogTitle,
} from "../../ui/dialog";
import {
  clearPendingOpen,
  consumePendingOpen,
  isMacPlatform,
  registerPaletteController,
} from "./palette-controller";
import { usePaletteItems } from "./usePaletteItems";
import { PaletteResults } from "./PaletteResults";

export interface GlobalSearchProps {
  models?: ModelListMetadata[];
  compact?: boolean;
  triggerLabel?: string;
  className?: string;
  onLogout?: () => void;
}

const SEARCH_DEBOUNCE_MS = 250;

export function GlobalSearch({
  models = [],
  compact = false,
  triggerLabel = "Search or jump to…",
  className,
  onLogout,
}: GlobalSearchProps) {
  const [open, setOpen] = React.useState(() => consumePendingOpen());
  const openRef = React.useRef(open);
  const [query, setQuery] = React.useState("");
  const [results, setResults] = React.useState<SearchResultGroup[]>([]);
  const [loadedQuery, setLoadedQuery] = React.useState<string | null>(null);
  const [searchError, setSearchError] = React.useState<string | null>(null);
  const inputRef = React.useRef<HTMLInputElement>(null);

  const isMac = isMacPlatform();
  const shortcutLabel = isMac ? "⌘K" : "Ctrl K";

  const trimmedQuery = query.trim();
  const normalizedQuery = trimmedQuery.toLowerCase();
  const isLoading = open && trimmedQuery !== "" && loadedQuery !== trimmedQuery;

  const openPalette = React.useCallback(() => {
    clearPendingOpen();
    // Keep the ref in step synchronously: an unmount in the same commit must
    // see the latest open state, not the one from the previous render.
    openRef.current = true;
    setOpen(true);
    setLoadedQuery(null);
    setSearchError(null);
  }, []);

  const closePalette = React.useCallback(() => {
    clearPendingOpen();
    openRef.current = false;
    setOpen(false);
    setQuery("");
    setResults([]);
    setLoadedQuery(null);
    setSearchError(null);
  }, []);

  React.useLayoutEffect(() => {
    openRef.current = open;
  }, [open]);

  React.useEffect(() => {
    if (!open) return;
    const frame = requestAnimationFrame(() => inputRef.current?.focus());
    return () => cancelAnimationFrame(frame);
  }, [open]);

  const onQueryChange = (value: string) => {
    setQuery(value);
    setSearchError(null);
    if (value.trim() === "") {
      setResults([]);
      setLoadedQuery(null);
    }
  };

  // Expose an imperative opener so other pages (dashboard Quick Find)
  // can launch the palette without synthesizing keyboard events.
  React.useEffect(() => {
    (window as any).__gosazOpenSearch = openPalette;
    return () => {
      if ((window as any).__gosazOpenSearch === openPalette) {
        delete (window as any).__gosazOpenSearch;
      }
    };
  }, [openPalette]);

  React.useLayoutEffect(() => {
    return registerPaletteController({
      isOpen: () => openRef.current,
      open: openPalette,
      close: closePalette,
      toggle: () => {
        if (openRef.current) closePalette();
        else openPalette();
      },
    });
  }, [openPalette, closePalette]);

  // Debounce server search directly in the effect so closing the palette
  // immediately cancels any pending timer or in-flight response.
  React.useEffect(() => {
    if (!open || trimmedQuery === "") {
      return;
    }
    let cancelled = false;
    const timer = setTimeout(() => {
      adminAPI
        .globalSearch({ query: trimmedQuery })
        .then((res) => {
          if (cancelled) return;
          setResults(res.results || []);
          setSearchError(null);
          setLoadedQuery(trimmedQuery);
        })
        .catch(() => {
          if (cancelled) return;
          setResults([]);
          setSearchError("Could not search records. Try again.");
          setLoadedQuery(trimmedQuery);
        });
    }, SEARCH_DEBOUNCE_MS);

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [open, trimmedQuery]);

  const showRecords =
    trimmedQuery !== "" && loadedQuery === trimmedQuery && !searchError;

  const {
    recents,
    jumpDestinations,
    recordItems,
    actionItems,
    handleSelectJump,
    handleSelectRecord,
    handleSelectRecent,
  } = usePaletteItems({
    models,
    normalizedQuery,
    results,
    showRecords,
    closePalette,
    onLogout,
  });

  const showRecents = normalizedQuery === "" && recents.length > 0;

  const handleInputKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Escape") {
      e.preventDefault();
      closePalette();
    }
  };

  return (
    <div className={cn("relative", className)}>
      <button
        type="button"
        data-testid="global-search-trigger"
        className={cn(
          "flex items-center gap-2 rounded border border-border bg-surface-2 text-body text-subtle-foreground transition-colors duration-fast hover:border-border-strong hover:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
          compact
            ? "h-8 w-8 justify-center p-0"
            : "h-8 w-8 justify-center p-0 sm:w-56 md:w-64 sm:justify-start sm:px-2.5"
        )}
        onClick={openPalette}
        aria-label="Open search"
        title={`Search or jump to (${isMac ? "⌘K" : "Ctrl+K"})`}
      >
        <Search className="h-3.5 w-3.5 shrink-0" aria-hidden />
        {!compact && (
          <>
            <span className="hidden flex-1 truncate text-left sm:block">
              {triggerLabel}
            </span>
            <kbd
              aria-hidden="true"
              className="hidden shrink-0 items-center whitespace-nowrap rounded-sm border border-border bg-surface-sunken px-1.5 py-0.5 font-mono text-micro text-muted-foreground sm:inline-flex"
            >
              {shortcutLabel}
            </kbd>
          </>
        )}
      </button>

      <Dialog
        open={open}
        onOpenChange={(nextOpen) => {
          if (nextOpen) openPalette();
          else closePalette();
        }}
      >
        <DialogPortal>
          <DialogOverlay
            data-testid="global-search-backdrop"
            onClick={closePalette}
            className="fixed inset-0 z-50 bg-foreground/35 backdrop-blur-xs"
          />
          <DialogPrimitive.Content
            aria-label="Global search"
            onOpenAutoFocus={(e) => {
              e.preventDefault();
              inputRef.current?.focus();
            }}
            className="fixed left-1/2 top-[12vh] z-50 w-[calc(100%-2rem)] max-w-2xl -translate-x-1/2 overflow-hidden rounded-lg border border-border bg-surface-3 shadow-dialog focus:outline-none"
          >
            <DialogTitle className="sr-only">Global search</DialogTitle>
            <DialogDescription className="sr-only">
              Search models, records, and commands.
            </DialogDescription>

            <Command
              shouldFilter={false}
              className="[&_[cmdk-group-heading]]:px-2.5 [&_[cmdk-group-heading]]:pb-1 [&_[cmdk-group-heading]]:pt-2.5 [&_[cmdk-group-heading]]:text-micro [&_[cmdk-group-heading]]:font-semibold [&_[cmdk-group-heading]]:uppercase [&_[cmdk-group-heading]]:tracking-[0.08em] [&_[cmdk-group-heading]]:text-subtle-foreground"
            >
              <div className="flex items-center gap-2.5 border-b border-border px-4">
                <Search
                  className="h-4 w-4 shrink-0 text-subtle-foreground"
                  aria-hidden
                />
                <Command.Input
                  ref={inputRef}
                  data-testid="global-search-input"
                  aria-label="Search models, records, and commands"
                  value={query}
                  onValueChange={onQueryChange}
                  onKeyDown={handleInputKeyDown}
                  placeholder="Search models, records and commands"
                  autoComplete="off"
                  className="h-grid-comfy w-full bg-transparent text-ui text-foreground outline-none placeholder:text-subtle-foreground"
                />
                {isLoading ? (
                  <Loader2
                    role="status"
                    className="h-4 w-4 shrink-0 animate-spin text-subtle-foreground"
                    aria-label="Searching"
                  />
                ) : (
                  <kbd
                    aria-hidden="true"
                    className="shrink-0 rounded-sm border border-border bg-surface-sunken px-1.5 py-0.5 font-mono text-micro text-muted-foreground"
                  >
                    esc
                  </kbd>
                )}
              </div>

              <PaletteResults
                trimmedQuery={trimmedQuery}
                isLoading={isLoading}
                searchError={searchError}
                showRecents={showRecents}
                recents={recents}
                jumpDestinations={jumpDestinations}
                recordItems={recordItems}
                actionItems={actionItems}
                onSelectRecent={handleSelectRecent}
                onSelectJump={handleSelectJump}
                onSelectRecord={handleSelectRecord}
              />

              <div className="flex flex-wrap items-center gap-3.5 border-t border-border px-4 py-2 text-meta text-subtle-foreground">
                <span className="flex items-center gap-1">
                  <kbd
                    aria-hidden="true"
                    className="rounded-sm border border-border bg-surface-sunken px-1 py-0.5 font-mono text-micro text-muted-foreground"
                  >
                    ↑
                  </kbd>
                  <kbd
                    aria-hidden="true"
                    className="rounded-sm border border-border bg-surface-sunken px-1 py-0.5 font-mono text-micro text-muted-foreground"
                  >
                    ↓
                  </kbd>
                  <span>move</span>
                </span>
                <span className="flex items-center gap-1">
                  <kbd
                    aria-hidden="true"
                    className="rounded-sm border border-border bg-surface-sunken px-1 py-0.5 font-mono text-micro text-muted-foreground"
                  >
                    ↵
                  </kbd>
                  <span>open</span>
                </span>
                <span className="flex items-center gap-1">
                  <kbd
                    aria-hidden="true"
                    className="rounded-sm border border-border bg-surface-sunken px-1 py-0.5 font-mono text-micro text-muted-foreground"
                  >
                    esc
                  </kbd>
                  <span>close</span>
                </span>
              </div>
            </Command>
          </DialogPrimitive.Content>
        </DialogPortal>
      </Dialog>
    </div>
  );
}
