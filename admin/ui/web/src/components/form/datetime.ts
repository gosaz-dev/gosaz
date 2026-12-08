// Helpers for converting between API date/timestamp strings and native HTML
// date / datetime-local inputs.
//
// Backend facts:
// - Non-null Go zero time.Time serializes as "0001-01-01T00:00:00Z" (or with
//   an offset or date-only "0001-01-01"). Treat all year <= 1 zero times as empty.
// - Date fields may arrive as RFC 3339 timestamps ("2026-09-19T00:00:00Z");
//   <input type="date"> requires "YYYY-MM-DD" with no timezone shift.
// - <input type="datetime-local"> requires "YYYY-MM-DDTHH:mm[:ss]" in local time
//   with a 4-digit padded year.

const pad2 = (n: number) => String(n).padStart(2, "0");
const pad4 = (n: number) => String(n).padStart(4, "0");

const DATE_ONLY_RE = /^(\d{4})-(\d{2})-(\d{2})$/;
const DATE_PREFIX_RE = /^(\d{4})-(\d{2})-(\d{2})(?:$|T|\s)/;
const LOCAL_DATETIME_RE =
  /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})(?::(\d{2})(?:\.(\d+))?)?$/;
const ZERO_TIME_PREFIX_RE = /^0*1-01-01(?:$|T|\s)/;

function isValidCalendarDate(year: number, month: number, day: number): boolean {
  if (year <= 1 || month < 1 || month > 12 || day < 1 || day > 31) return false;
  const check = new Date(0);
  check.setUTCFullYear(year, month - 1, day);
  return (
    check.getUTCFullYear() === year &&
    check.getUTCMonth() + 1 === month &&
    check.getUTCDate() === day
  );
}

function isValidTimeOfDay(hours: number, minutes: number, seconds: number): boolean {
  return (
    hours >= 0 &&
    hours <= 23 &&
    minutes >= 0 &&
    minutes <= 59 &&
    seconds >= 0 &&
    seconds <= 59
  );
}

/** Returns true when a timestamp represents Go's year-0001 zero time. */
export function isZeroTime(value: unknown): boolean {
  if (typeof value !== "string") return false;
  const trimmed = value.trim();
  if (trimmed === "") return false;
  if (ZERO_TIME_PREFIX_RE.test(trimmed)) return true;
  const parsed = new Date(trimmed);
  if (!Number.isNaN(parsed.getTime()) && parsed.getUTCFullYear() <= 1) {
    return true;
  }
  return false;
}

/**
 * Converts an API date or RFC 3339 timestamp to "YYYY-MM-DD" for <input type="date">
 * using the calendar date directly (no timezone shift).
 */
export function toDateInput(value: unknown): string {
  if (typeof value !== "string") return "";
  const trimmed = value.trim();
  if (trimmed === "" || isZeroTime(trimmed)) return "";

  const prefixMatch = trimmed.match(DATE_PREFIX_RE);
  if (prefixMatch) {
    const year = Number(prefixMatch[1]);
    const month = Number(prefixMatch[2]);
    const day = Number(prefixMatch[3]);
    if (!isValidCalendarDate(year, month, day)) return "";
    return `${pad4(year)}-${pad2(month)}-${pad2(day)}`;
  }

  const parsed = new Date(trimmed);
  if (Number.isNaN(parsed.getTime()) || parsed.getUTCFullYear() <= 1) {
    return "";
  }
  return `${pad4(parsed.getUTCFullYear())}-${pad2(parsed.getUTCMonth() + 1)}-${pad2(parsed.getUTCDate())}`;
}

/** Converts a <input type="date"> value back to an API date string or null. */
export function fromDateInput(value: string, nullable = false): string | null {
  if (value === "") return nullable ? null : "";
  return value;
}

/** Converts an API timestamp to the value a datetime-local input shows. */
export function toDateTimeLocal(value: unknown): string {
  if (typeof value !== "string") return "";
  const trimmed = value.trim();
  if (trimmed === "" || isZeroTime(trimmed)) return "";

  // Already a local value (no zone): validate calendar date, time bounds, and
  // clamp fractional seconds to <= 3 digits for <input type="datetime-local">.
  const localMatch = trimmed.match(LOCAL_DATETIME_RE);
  if (localMatch) {
    const year = Number(localMatch[1]);
    const month = Number(localMatch[2]);
    const day = Number(localMatch[3]);
    const hours = Number(localMatch[4]);
    const minutes = Number(localMatch[5]);
    const seconds = localMatch[6] !== undefined ? Number(localMatch[6]) : 0;
    if (
      !isValidCalendarDate(year, month, day) ||
      !isValidTimeOfDay(hours, minutes, seconds)
    ) {
      return "";
    }
    const base = `${pad4(year)}-${pad2(month)}-${pad2(day)}T${pad2(hours)}:${pad2(minutes)}`;
    if (localMatch[6] === undefined) {
      return base;
    }
    const secPart = `:${pad2(seconds)}`;
    if (localMatch[7] === undefined) {
      return `${base}${secPart}`;
    }
    return `${base}${secPart}.${localMatch[7].slice(0, 3)}`;
  }

  // Date-only string: interpret as local midnight rather than UTC midnight.
  const dateOnlyMatch = trimmed.match(DATE_ONLY_RE);
  if (dateOnlyMatch) {
    const year = Number(dateOnlyMatch[1]);
    const month = Number(dateOnlyMatch[2]);
    const day = Number(dateOnlyMatch[3]);
    if (!isValidCalendarDate(year, month, day)) return "";
    return `${pad4(year)}-${pad2(month)}-${pad2(day)}T00:00:00`;
  }

  const date = new Date(trimmed);
  if (
    Number.isNaN(date.getTime()) ||
    date.getUTCFullYear() <= 1 ||
    date.getFullYear() <= 1
  ) {
    return "";
  }
  return (
    `${pad4(date.getFullYear())}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}` +
    `T${pad2(date.getHours())}:${pad2(date.getMinutes())}:${pad2(date.getSeconds())}`
  );
}

/** Converts a datetime-local value back to an RFC 3339 UTC timestamp (or null when nullable & empty). */
export function fromDateTimeLocal(
  value: string,
  nullable = false
): string | null {
  if (value === "") return nullable ? null : "";

  const localMatch = value.trim().match(LOCAL_DATETIME_RE);
  if (localMatch) {
    const year = Number(localMatch[1]);
    const month = Number(localMatch[2]);
    const day = Number(localMatch[3]);
    const hours = Number(localMatch[4]);
    const minutes = Number(localMatch[5]);
    const seconds = localMatch[6] ? Number(localMatch[6]) : 0;
    if (
      !isValidCalendarDate(year, month, day) ||
      !isValidTimeOfDay(hours, minutes, seconds)
    ) {
      return value;
    }
    const ms = localMatch[7]
      ? Number(localMatch[7].slice(0, 3).padEnd(3, "0"))
      : 0;
    const date = new Date(0);
    date.setFullYear(year, month - 1, day);
    date.setHours(hours, minutes, seconds, ms);
    return Number.isNaN(date.getTime()) ? value : date.toISOString();
  }

  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toISOString();
}
