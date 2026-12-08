import { describe, expect, it } from "vitest";
import {
  fromDateInput,
  fromDateTimeLocal,
  isZeroTime,
  toDateInput,
  toDateTimeLocal,
} from "./datetime";

describe("datetime-local conversion", () => {
  it("shows an RFC 3339 timestamp in local time and round-trips it", () => {
    const shown = toDateTimeLocal("2026-09-19T14:30:05Z");
    expect(shown).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}$/);
    expect(fromDateTimeLocal(shown)).toBe("2026-09-19T14:30:05.000Z");
  });

  it("leaves a zone-less local value alone", () => {
    expect(toDateTimeLocal("2026-09-19T14:30")).toBe("2026-09-19T14:30");
  });

  it("shows nothing for empty or invalid input", () => {
    expect(toDateTimeLocal("")).toBe("");
    expect(toDateTimeLocal(null)).toBe("");
    expect(toDateTimeLocal("garbage")).toBe("");
    expect(fromDateTimeLocal("")).toBe("");
  });

  it("treats Go year-0001 zero times as empty", () => {
    expect(isZeroTime("0001-01-01T00:00:00Z")).toBe(true);
    expect(isZeroTime("0001-01-01T00:00:00+00:00")).toBe(true);
    expect(isZeroTime("0001-01-01T00:00:00+03:30")).toBe(true);
    expect(isZeroTime("0001-01-01")).toBe(true);
    expect(isZeroTime("2026-09-19T14:30:05Z")).toBe(false);

    expect(toDateTimeLocal("0001-01-01T00:00:00Z")).toBe("");
    expect(toDateTimeLocal("0001-01-01T00:00:00+03:30")).toBe("");
    expect(toDateTimeLocal("0001-01-01")).toBe("");
    expect(toDateInput("0001-01-01T00:00:00Z")).toBe("");
    expect(toDateInput("0001-01-01")).toBe("");
  });

  it("converts RFC 3339 timestamps and date-only strings to YYYY-MM-DD without timezone shift", () => {
    expect(toDateInput("2026-09-19")).toBe("2026-09-19");
    expect(toDateInput("2026-09-19T00:00:00Z")).toBe("2026-09-19");
    expect(toDateInput("2026-09-19T23:45:00-08:00")).toBe("2026-09-19");
    expect(toDateInput("2026-01-01T00:30:00+09:00")).toBe("2026-01-01");
    expect(toDateInput("")).toBe("");
    expect(toDateInput(null)).toBe("");
    expect(toDateInput("not-a-date")).toBe("");
  });

  it("converts date-only strings for datetime-local and handles RFC 3339 with offsets", () => {
    expect(toDateTimeLocal("2026-09-19")).toBe("2026-09-19T00:00:00");

    const withOffset = "2026-09-19T16:30:05+02:00";
    const localVal = toDateTimeLocal(withOffset);
    expect(localVal).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}$/);
    expect(fromDateTimeLocal(localVal)).toBe("2026-09-19T14:30:05.000Z");
  });

  it("handles DST transition timestamps and preserves instant on round-trip", () => {
    // Spring-forward / fall-back edge instants (US & EU DST boundaries)
    const springDst = "2026-03-08T07:30:15Z";
    const fallDst = "2026-11-01T05:30:45-04:00";

    const springLocal = toDateTimeLocal(springDst);
    expect(springLocal).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}$/);
    expect(fromDateTimeLocal(springLocal)).toBe(new Date(springDst).toISOString());

    const fallLocal = toDateTimeLocal(fallDst);
    expect(fallLocal).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}$/);
    expect(fromDateTimeLocal(fallLocal)).toBe(new Date(fallDst).toISOString());
  });

  it("returns null when clearing nullable date or datetime inputs", () => {
    expect(fromDateInput("", true)).toBeNull();
    expect(fromDateInput("", false)).toBe("");
    expect(fromDateInput("2026-09-19", true)).toBe("2026-09-19");
    expect(fromDateTimeLocal("", true)).toBeNull();
    expect(fromDateTimeLocal("", false)).toBe("");
  });
});
