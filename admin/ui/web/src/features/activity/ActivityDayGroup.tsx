import { ActivityEntry } from "./ActivityEntry";
import type { ActivityDayGroupData } from "./activityGrouping";

interface ActivityDayGroupProps {
  group: ActivityDayGroupData;
  modelLabelMap: Map<string, string>;
}

export function ActivityDayGroup({
  group,
  modelLabelMap,
}: ActivityDayGroupProps) {
  return (
    <section aria-label={group.label}>
      <header className="sticky top-[var(--topbar-height)] z-10 flex items-baseline gap-2.5 bg-surface-1 pb-2 pt-1">
        <h2 className="font-display text-lead text-foreground">
          {group.label}
        </h2>
        <span className="font-mono text-meta tabular-nums text-subtle-foreground">
          {group.entries.length}{" "}
          {group.entries.length === 1 ? "change" : "changes"}
        </span>
      </header>

      <div className="overflow-hidden rounded-lg border border-border bg-surface-2">
        <ul className="divide-y divide-border-subtle">
          {group.entries.map((entry, idx) => (
            <ActivityEntry
              key={entry.id ?? `${group.key}-${idx}`}
              entry={entry}
              modelLabelMap={modelLabelMap}
            />
          ))}
        </ul>
      </div>
    </section>
  );
}
