import { describe, expect, it } from "vitest";
import type { HistoryEntry } from "../../api/types";
import {
  formatActionVerb,
  getDayKeyAndLabel,
  groupActivityByDay,
} from "./activityGrouping";

function makeEntry(id: number, timestamp: string): HistoryEntry {
  return {
    id,
    timestamp,
    user_name: "Ada",
    model_name: "products",
    object_id: String(id),
    object_repr: `Item ${id}`,
    action: "change",
  };
}

describe("activityGrouping", () => {
  const fixedNow = new Date(2026, 4, 15, 16, 0, 0); // May 15, 2026

  it("labels Today, Yesterday, same-year date, prior-year date, and invalid timestamps", () => {
    const today = new Date(2026, 4, 15, 9, 30, 0);
    const yesterday = new Date(2026, 4, 14, 21, 0, 0);
    const earlierSameYear = new Date(2026, 4, 10, 12, 0, 0);
    const priorYear = new Date(2025, 11, 20, 8, 15, 0);

    expect(getDayKeyAndLabel(today.toISOString(), fixedNow)).toEqual({
      key: "2026-05-15",
      label: "Today",
    });

    expect(getDayKeyAndLabel(yesterday.toISOString(), fixedNow)).toEqual({
      key: "2026-05-14",
      label: "Yesterday",
    });

    expect(getDayKeyAndLabel(earlierSameYear.toISOString(), fixedNow)).toEqual({
      key: "2026-05-10",
      label: earlierSameYear.toLocaleDateString(undefined, {
        month: "short",
        day: "numeric",
        year: undefined,
      }),
    });

    expect(getDayKeyAndLabel(priorYear.toISOString(), fixedNow)).toEqual({
      key: "2025-12-20",
      label: priorYear.toLocaleDateString(undefined, {
        month: "short",
        day: "numeric",
        year: "numeric",
      }),
    });

    expect(getDayKeyAndLabel("not-a-date", fixedNow)).toEqual({
      key: "unknown",
      label: "Unknown date",
    });
  });

  it("groups entries sharing a calendar day while preserving encounter order", () => {
    const entries = [
      makeEntry(1, new Date(2026, 4, 15, 15, 0, 0).toISOString()),
      makeEntry(2, new Date(2026, 4, 15, 10, 0, 0).toISOString()),
      makeEntry(3, new Date(2026, 4, 14, 18, 0, 0).toISOString()),
      makeEntry(4, "invalid"),
    ];

    const groups = groupActivityByDay(entries, fixedNow);

    expect(groups).toHaveLength(3);
    expect(groups[0].key).toBe("2026-05-15");
    expect(groups[0].label).toBe("Today");
    expect(groups[0].entries.map((e) => e.id)).toEqual([1, 2]);

    expect(groups[1].key).toBe("2026-05-14");
    expect(groups[1].label).toBe("Yesterday");
    expect(groups[1].entries.map((e) => e.id)).toEqual([3]);

    expect(groups[2].key).toBe("unknown");
    expect(groups[2].label).toBe("Unknown date");
    expect(groups[2].entries.map((e) => e.id)).toEqual([4]);
  });

  it("returns an empty list when given no entries", () => {
    expect(groupActivityByDay([], fixedNow)).toEqual([]);
  });

  it("D-19: normalizes deletion/remove/addition/edit action variants", () => {
    expect(formatActionVerb("delete")).toBe("deleted");
    expect(formatActionVerb("deletion")).toBe("deleted");
    expect(formatActionVerb("remove")).toBe("deleted");
    expect(formatActionVerb("addition")).toBe("created");
    expect(formatActionVerb("edit")).toBe("updated");
  });
});
