import {
  Activity,
  AlertCircle,
  Clock,
  FileText,
  LayoutDashboard,
  Network,
} from "lucide-react";
import { Command } from "cmdk";
import { ModelIcon } from "../../ModelIcon";
import type { RecentItem } from "../../../store/recents";
import type {
  JumpDestination,
  PaletteAction,
  PaletteRecordItem,
} from "./usePaletteItems";

interface PaletteResultsProps {
  trimmedQuery: string;
  isLoading: boolean;
  searchError: string | null;
  showRecents: boolean;
  recents: RecentItem[];
  jumpDestinations: JumpDestination[];
  recordItems: PaletteRecordItem[];
  actionItems: PaletteAction[];
  onSelectRecent: (item: RecentItem) => void;
  onSelectJump: (dest: JumpDestination) => void;
  onSelectRecord: (item: PaletteRecordItem) => void;
}

const ITEM_CLASS =
  "flex h-[38px] w-full cursor-pointer items-center gap-2.5 rounded px-2.5 text-left text-body text-muted-foreground transition-colors duration-fast data-[selected=true]:bg-surface-sunken data-[selected=true]:text-foreground aria-selected:bg-surface-sunken aria-selected:text-foreground";

function renderPageIcon(pageIcon?: JumpDestination["pageIcon"]) {
  switch (pageIcon) {
    case "dashboard":
      return (
        <LayoutDashboard
          className="h-4 w-4 shrink-0 text-subtle-foreground"
          aria-hidden
        />
      );
    case "activity":
      return (
        <Activity
          className="h-4 w-4 shrink-0 text-subtle-foreground"
          aria-hidden
        />
      );
    case "schema":
      return (
        <Network
          className="h-4 w-4 shrink-0 text-subtle-foreground"
          aria-hidden
        />
      );
    default:
      return null;
  }
}

export function PaletteResults({
  trimmedQuery,
  isLoading,
  searchError,
  showRecents,
  recents,
  jumpDestinations,
  recordItems,
  actionItems,
  onSelectRecent,
  onSelectJump,
  onSelectRecord,
}: PaletteResultsProps) {
  const hasAnyResults =
    showRecents ||
    jumpDestinations.length > 0 ||
    recordItems.length > 0 ||
    actionItems.length > 0;

  return (
    <Command.List
      id="global-search-results"
      className="max-h-[min(420px,55vh)] overflow-y-auto p-1.5"
    >
      {searchError && (
        <div
          role="alert"
          className="mx-1.5 my-1 flex items-center gap-2 rounded border border-danger/30 bg-danger-surface px-3 py-2 text-body text-danger"
        >
          <AlertCircle className="h-4 w-4 shrink-0" aria-hidden />
          <span>{searchError}</span>
        </div>
      )}

      {!isLoading && !searchError && !hasAnyResults && (
        <Command.Empty className="px-4 py-7 text-center text-meta text-subtle-foreground">
          {trimmedQuery === ""
            ? "No models registered."
            : `Nothing matches “${trimmedQuery}”.`}
        </Command.Empty>
      )}
      {(isLoading || searchError) && !hasAnyResults && (
        <Command.Empty className="sr-only">{""}</Command.Empty>
      )}

      {showRecents && (
        <Command.Group heading="Recent">
          {recents.map((item) => (
            <Command.Item
              key={`recent-${item.path}`}
              value={`recent-${item.path}`}
              onSelect={() => onSelectRecent(item)}
              className={ITEM_CLASS}
            >
              <Clock
                className="h-4 w-4 shrink-0 text-subtle-foreground"
                aria-hidden
              />
              <span className="flex-1 truncate font-medium">{item.label}</span>
              {item.subtitle && (
                <span className="shrink-0 text-meta text-subtle-foreground">
                  {item.subtitle}
                </span>
              )}
            </Command.Item>
          ))}
        </Command.Group>
      )}

      {jumpDestinations.length > 0 && (
        <Command.Group heading="Jump to">
          {jumpDestinations.map((dest) => (
            <Command.Item
              key={dest.key}
              value={dest.key}
              onSelect={() => onSelectJump(dest)}
              className={ITEM_CLASS}
            >
              {dest.kind === "model" && dest.model ? (
                <ModelIcon
                  name={dest.model.icon}
                  className="h-4 w-4 shrink-0 text-subtle-foreground"
                />
              ) : (
                renderPageIcon(dest.pageIcon)
              )}
              <span className="flex-1 truncate font-medium">{dest.label}</span>
              {dest.hint && (
                <span className="shrink-0 font-mono text-meta tabular-nums text-subtle-foreground">
                  {dest.hint}
                </span>
              )}
            </Command.Item>
          ))}
        </Command.Group>
      )}

      {recordItems.length > 0 && (
        <Command.Group heading="Records">
          {recordItems.map((item) => (
            <Command.Item
              key={item.key}
              value={item.key}
              onSelect={() => onSelectRecord(item)}
              className={ITEM_CLASS}
            >
              <FileText
                className="h-4 w-4 shrink-0 text-subtle-foreground"
                aria-hidden
              />
              <span className="flex-1 truncate font-mono font-medium">
                {item.label}
              </span>
              <span className="shrink-0 font-mono text-meta tabular-nums text-subtle-foreground">
                {item.sub}
              </span>
            </Command.Item>
          ))}
        </Command.Group>
      )}

      {actionItems.length > 0 && (
        <Command.Group heading="Actions">
          {actionItems.map((action) => (
            <Command.Item
              key={action.key}
              value={action.key}
              onSelect={action.run}
              className={ITEM_CLASS}
            >
              {action.icon}
              <span className="flex-1 truncate font-medium">{action.label}</span>
              {action.hint && (
                <span className="shrink-0 text-meta text-subtle-foreground">
                  {action.hint}
                </span>
              )}
            </Command.Item>
          ))}
        </Command.Group>
      )}
    </Command.List>
  );
}
