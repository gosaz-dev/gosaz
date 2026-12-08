import type { HistoryEntry } from "../../api/types";

export interface ActivityDayGroupData {
  key: string;
  label: string;
  entries: HistoryEntry[];
}

export function getDayKeyAndLabel(
  timestamp: string,
  now: Date = new Date()
): { key: string; label: string } {
  const date = new Date(timestamp);
  if (Number.isNaN(date.getTime())) {
    return { key: "unknown", label: "Unknown date" };
  }

  const startOfToday = new Date(
    now.getFullYear(),
    now.getMonth(),
    now.getDate()
  );
  const startOfYesterday = new Date(startOfToday);
  startOfYesterday.setDate(startOfYesterday.getDate() - 1);

  const startOfEntryDay = new Date(
    date.getFullYear(),
    date.getMonth(),
    date.getDate()
  );

  const key = `${startOfEntryDay.getFullYear()}-${String(
    startOfEntryDay.getMonth() + 1
  ).padStart(2, "0")}-${String(startOfEntryDay.getDate()).padStart(2, "0")}`;

  if (startOfEntryDay.getTime() === startOfToday.getTime()) {
    return { key, label: "Today" };
  }
  if (startOfEntryDay.getTime() === startOfYesterday.getTime()) {
    return { key, label: "Yesterday" };
  }

  const label = date.toLocaleDateString(undefined, {
    month: "short",
    day: "numeric",
    year: date.getFullYear() !== now.getFullYear() ? "numeric" : undefined,
  });
  return { key, label };
}

export function groupActivityByDay(
  entries: HistoryEntry[],
  now: Date = new Date()
): ActivityDayGroupData[] {
  const groups: ActivityDayGroupData[] = [];
  const byKey = new Map<string, ActivityDayGroupData>();

  entries.forEach((entry) => {
    const { key, label } = getDayKeyAndLabel(entry.timestamp, now);
    let group = byKey.get(key);
    if (!group) {
      group = { key, label, entries: [] };
      byKey.set(key, group);
      groups.push(group);
    }
    group.entries.push(entry);
  });

  return groups;
}

export function formatEntryTime(timestamp: string): string {
  const date = new Date(timestamp);
  if (Number.isNaN(date.getTime())) return timestamp;
  return date.toLocaleTimeString(undefined, {
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function formatExactTimestamp(timestamp: string): string {
  const date = new Date(timestamp);
  if (Number.isNaN(date.getTime())) return timestamp;
  return date.toLocaleString(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
}

export function getInitials(label: string): string {
  const parts = label
    .trim()
    .split(/[\s_.-]+/)
    .filter(Boolean);
  if (parts.length === 0) return "SY";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[1][0]).toUpperCase();
}

export function formatActionVerb(action?: string): string {
  const normalized = (action || "").trim().toLowerCase();
  if (
    normalized === "add" ||
    normalized === "addition" ||
    normalized === "create" ||
    normalized === "created"
  ) {
    return "created";
  }
  if (
    normalized === "change" ||
    normalized === "update" ||
    normalized === "updated" ||
    normalized === "edit" ||
    normalized === "edited"
  ) {
    return "updated";
  }
  if (
    normalized === "delete" ||
    normalized === "deletion" ||
    normalized === "deleted" ||
    normalized === "remove" ||
    normalized === "removed"
  ) {
    return "deleted";
  }
  return normalized || "updated";
}
