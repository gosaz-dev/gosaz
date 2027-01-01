import React, { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import {
  addMonths,
  eachDayOfInterval,
  endOfMonth,
  endOfWeek,
  format,
  isSameDay,
  isSameMonth,
  startOfMonth,
  startOfWeek,
  subMonths,
} from "date-fns";
import { Calendar, ChevronLeft, ChevronRight, Clock } from "lucide-react";
import { cn } from "../../lib/utils";
import { Input } from "./input";
import { Button } from "./button";

export interface DateInputProps
  extends Omit<
    React.InputHTMLAttributes<HTMLInputElement>,
    "type" | "value" | "onChange"
  > {
  type: "date" | "datetime-local";
  value: string;
  onValueChange: (value: string) => void;
}

const WEEKDAYS = ["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"];

function pad2(n: number): string {
  return String(n).padStart(2, "0");
}

function parseDateValue(value: string): {
  date: Date | null;
  hours: number;
  minutes: number;
  seconds: number;
} {
  if (!value) {
    return { date: null, hours: 0, minutes: 0, seconds: 0 };
  }
  const match = value.match(
    /^(\d{4})-(\d{2})-(\d{2})(?:T(\d{2}):(\d{2})(?::(\d{2}))?)?/
  );
  if (!match) {
    return { date: null, hours: 0, minutes: 0, seconds: 0 };
  }
  const year = Number(match[1]);
  const month = Number(match[2]) - 1;
  const day = Number(match[3]);
  const hours = match[4] ? Number(match[4]) : 0;
  const minutes = match[5] ? Number(match[5]) : 0;
  const seconds = match[6] ? Number(match[6]) : 0;
  const parsed = new Date(year, month, day, hours, minutes, seconds);
  if (Number.isNaN(parsed.getTime())) {
    return { date: null, hours: 0, minutes: 0, seconds: 0 };
  }
  return { date: parsed, hours, minutes, seconds };
}

function formatForInput(
  date: Date,
  type: "date" | "datetime-local",
  hours: number,
  minutes: number,
  seconds: number
): string {
  const datePart = `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}`;
  if (type === "date") return datePart;
  return `${datePart}T${pad2(hours)}:${pad2(minutes)}:${pad2(seconds)}`;
}

export function DateInput({
  type,
  value,
  onValueChange,
  disabled,
  required,
  className,
  id,
  step,
  ...rest
}: DateInputProps) {
  const wrapperRef = useRef<HTMLSpanElement>(null);
  const popoverRef = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState(false);
  const [coords, setCoords] = useState<{ top: number; left: number } | null>(
    null
  );

  const parsed = useMemo(() => parseDateValue(value), [value]);
  const [viewMonth, setViewMonth] = useState<Date>(
    () => parsed.date ?? new Date()
  );

  const handleOpenToggle = () => {
    if (disabled) return;
    if (!open) {
      setViewMonth(parsed.date ?? new Date());
    }
    setOpen((prev) => !prev);
  };

  useLayoutEffect(() => {
    if (!open || !wrapperRef.current) return;
    const updatePosition = () => {
      if (!wrapperRef.current) return;
      const rect = wrapperRef.current.getBoundingClientRect();
      const popWidth = 284;
      const popHeight = type === "datetime-local" ? 372 : 312;
      const spaceBelow = window.innerHeight - rect.bottom;
      const openAbove = spaceBelow < popHeight && rect.top > popHeight;
      const top = openAbove
        ? Math.max(8, rect.top - popHeight - 6)
        : Math.min(window.innerHeight - popHeight - 8, rect.bottom + 6);
      const left = Math.max(
        8,
        Math.min(rect.left, window.innerWidth - popWidth - 8)
      );
      setCoords({ top, left });
    };
    updatePosition();
    window.addEventListener("scroll", updatePosition, true);
    window.addEventListener("resize", updatePosition);
    return () => {
      window.removeEventListener("scroll", updatePosition, true);
      window.removeEventListener("resize", updatePosition);
    };
  }, [open, type]);

  useEffect(() => {
    if (!open) return;
    const onMouseDown = (event: MouseEvent) => {
      const target = event.target as Node | null;
      if (!target) return;
      if (wrapperRef.current?.contains(target)) return;
      if (popoverRef.current?.contains(target)) return;
      setOpen(false);
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", onMouseDown);
    document.addEventListener("keydown", onKeyDown, true);
    return () => {
      document.removeEventListener("mousedown", onMouseDown);
      document.removeEventListener("keydown", onKeyDown, true);
    };
  }, [open]);

  const calendarDays = useMemo(() => {
    const start = startOfWeek(startOfMonth(viewMonth), { weekStartsOn: 0 });
    const end = endOfWeek(endOfMonth(viewMonth), { weekStartsOn: 0 });
    return eachDayOfInterval({ start, end });
  }, [viewMonth]);

  const today = new Date();

  const selectDay = (day: Date) => {
    const now = new Date();
    const h = parsed.date ? parsed.hours : now.getHours();
    const m = parsed.date ? parsed.minutes : now.getMinutes();
    const s = parsed.date ? parsed.seconds : 0;
    onValueChange(formatForInput(day, type, h, m, s));
    setViewMonth(day);
    if (type === "date") {
      setOpen(false);
    }
  };

  const updateTimePart = (part: "hours" | "minutes" | "seconds", raw: string) => {
    const max = part === "hours" ? 23 : 59;
    const num = Math.max(0, Math.min(max, Number.parseInt(raw || "0", 10) || 0));
    const base = parsed.date ?? new Date();
    const h = part === "hours" ? num : parsed.hours;
    const m = part === "minutes" ? num : parsed.minutes;
    const s = part === "seconds" ? num : parsed.seconds;
    onValueChange(formatForInput(base, "datetime-local", h, m, s));
  };

  const setNowOrToday = () => {
    const now = new Date();
    onValueChange(
      formatForInput(
        now,
        type,
        now.getHours(),
        now.getMinutes(),
        now.getSeconds()
      )
    );
    setViewMonth(now);
    if (type === "date") {
      setOpen(false);
    }
  };

  return (
    <span ref={wrapperRef} className="relative flex flex-1 min-w-0">
      <Input
        id={id}
        type={type}
        step={type === "datetime-local" ? (step ?? "1") : step}
        value={value}
        onChange={(e) => onValueChange(e.target.value)}
        disabled={disabled}
        required={required}
        className={cn(
          "gosaz-date-input font-mono tabular-nums",
          !disabled && "pr-9",
          className
        )}
        {...rest}
      />

      {!disabled && (
        <button
          type="button"
          onClick={handleOpenToggle}
          aria-label="Open calendar"
          aria-expanded={open}
          data-testid={id ? `${id}-calendar-trigger` : undefined}
          className="absolute right-1 top-1/2 grid h-7 w-7 -translate-y-1/2 place-items-center rounded-sm text-muted-foreground transition-colors duration-fast hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <Calendar className="h-4 w-4" aria-hidden />
        </button>
      )}

      {open &&
        coords &&
        typeof document !== "undefined" &&
        createPortal(
          <div
            ref={popoverRef}
            data-date-popover="true"
            role="dialog"
            aria-label="Choose date"
            style={{ top: coords.top, left: coords.left }}
            className="fixed z-50 w-[284px] rounded-lg border border-border-strong bg-surface-3 p-3 text-foreground shadow-dialog"
          >
            {/* Month navigation */}
            <div className="mb-2.5 flex items-center justify-between gap-1">
              <button
                type="button"
                aria-label="Previous month"
                onClick={() => setViewMonth((m) => subMonths(m, 1))}
                className="grid h-7 w-7 place-items-center rounded-sm text-muted-foreground transition-colors hover:bg-surface-sunken hover:text-foreground"
              >
                <ChevronLeft className="h-4 w-4" aria-hidden />
              </button>
              <span className="font-display text-body font-semibold text-foreground">
                {format(viewMonth, "MMMM yyyy")}
              </span>
              <button
                type="button"
                aria-label="Next month"
                onClick={() => setViewMonth((m) => addMonths(m, 1))}
                className="grid h-7 w-7 place-items-center rounded-sm text-muted-foreground transition-colors hover:bg-surface-sunken hover:text-foreground"
              >
                <ChevronRight className="h-4 w-4" aria-hidden />
              </button>
            </div>

            {/* Weekday labels */}
            <div className="mb-1 grid grid-cols-7 text-center">
              {WEEKDAYS.map((day) => (
                <span
                  key={day}
                  className="py-1 font-mono text-micro text-subtle-foreground"
                >
                  {day}
                </span>
              ))}
            </div>

            {/* Day grid */}
            <div className="grid grid-cols-7 gap-0.5">
              {calendarDays.map((day) => {
                const inMonth = isSameMonth(day, viewMonth);
                const selected = parsed.date ? isSameDay(day, parsed.date) : false;
                const isToday = isSameDay(day, today);
                return (
                  <button
                    key={day.toISOString()}
                    type="button"
                    onClick={() => selectDay(day)}
                    aria-label={format(day, "PPP")}
                    aria-pressed={selected}
                    className={cn(
                      "grid h-8 w-full place-items-center rounded-sm font-mono text-meta tabular-nums transition-colors duration-fast",
                      selected
                        ? "bg-primary font-semibold text-primary-foreground"
                        : inMonth
                          ? "text-foreground hover:bg-surface-sunken"
                          : "text-subtle-foreground/50 hover:bg-surface-sunken/60",
                      isToday && !selected && "ring-1 ring-primary/60 font-semibold text-primary"
                    )}
                  >
                    {day.getDate()}
                  </button>
                );
              })}
            </div>

            {/* Time inputs for datetime-local */}
            {type === "datetime-local" && (
              <div className="mt-2.5 flex items-center gap-2 border-t border-border-subtle pt-2.5">
                <Clock className="h-3.5 w-3.5 shrink-0 text-subtle-foreground" aria-hidden />
                <div className="flex flex-1 items-center gap-1 font-mono text-meta">
                  <input
                    type="number"
                    min={0}
                    max={23}
                    aria-label="Hours"
                    value={pad2(parsed.hours)}
                    onChange={(e) => updateTimePart("hours", e.target.value)}
                    className="h-7 w-12 rounded-sm border border-border bg-surface-2 px-1.5 text-center text-foreground focus:border-primary focus:outline-none"
                  />
                  <span className="text-subtle-foreground">:</span>
                  <input
                    type="number"
                    min={0}
                    max={59}
                    aria-label="Minutes"
                    value={pad2(parsed.minutes)}
                    onChange={(e) => updateTimePart("minutes", e.target.value)}
                    className="h-7 w-12 rounded-sm border border-border bg-surface-2 px-1.5 text-center text-foreground focus:border-primary focus:outline-none"
                  />
                  <span className="text-subtle-foreground">:</span>
                  <input
                    type="number"
                    min={0}
                    max={59}
                    aria-label="Seconds"
                    value={pad2(parsed.seconds)}
                    onChange={(e) => updateTimePart("seconds", e.target.value)}
                    className="h-7 w-12 rounded-sm border border-border bg-surface-2 px-1.5 text-center text-foreground focus:border-primary focus:outline-none"
                  />
                </div>
              </div>
            )}

            {/* Quick actions */}
            <div className="mt-2.5 flex items-center justify-between gap-2 border-t border-border-subtle pt-2.5">
              <div className="flex items-center gap-1.5">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  className="h-7 px-2 text-meta"
                  onClick={setNowOrToday}
                >
                  {type === "datetime-local" ? "Now" : "Today"}
                </Button>
                {!required && Boolean(value) && (
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="h-7 px-2 text-meta text-muted-foreground"
                    onClick={() => {
                      onValueChange("");
                      setOpen(false);
                    }}
                  >
                    Clear
                  </Button>
                )}
              </div>
              <Button
                type="button"
                variant="default"
                size="sm"
                className="h-7 px-2.5 text-meta"
                onClick={() => setOpen(false)}
              >
                Done
              </Button>
            </div>
          </div>,
          document.body
        )}
    </span>
  );
}
