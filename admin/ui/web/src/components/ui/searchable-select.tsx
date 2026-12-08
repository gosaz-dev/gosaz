import * as React from "react";
import { Check, ChevronsUpDown, Loader2, Search, X } from "lucide-react";
import { adminAPI } from "../../api/client";
import { parseApiError } from "../../api/errors";
import type { AutocompleteItem } from "../../api/types";
import { cn } from "../../lib/utils";

export interface SearchableSelectProps {
  /** id of the trigger button, so a <label htmlFor> names the control. */
  id?: string;
  model: string;
  value: unknown;
  onChange: (value: unknown) => void;
  placeholder?: string;
  required?: boolean;
  disabled?: boolean;
  requireSearch?: boolean;
  clearable?: boolean;
  "aria-invalid"?: boolean;
  "aria-describedby"?: string;
  "aria-required"?: boolean;
}

type SuggestionsState =
  | { status: "idle" }
  | { status: "loaded"; model: string; search: string; items: AutocompleteItem[] }
  | { status: "error"; model: string; search: string; message: string };

interface ResolvedLabel {
  model: string;
  value: string;
  label: string;
}

function extractCurrentValue(value: unknown): string | number | null | undefined {
  if (value !== null && value !== undefined && typeof value === "object") {
    const id = (value as Record<string, unknown>).id;
    if (typeof id === "string" || typeof id === "number") return id;
    return undefined;
  }
  if (typeof value === "string" || typeof value === "number") return value;
  return null;
}

export function SearchableSelect({
  id,
  model,
  value,
  onChange,
  placeholder = "Select item...",
  disabled = false,
  requireSearch = false,
  clearable = false,
  required,
  "aria-invalid": ariaInvalid,
  "aria-describedby": ariaDescribedBy,
  "aria-required": ariaRequired,
}: SearchableSelectProps) {
  const uid = React.useId();
  const listboxId = `${uid}-listbox`;
  const optionId = (index: number) => `${uid}-option-${index}`;

  const [open, setOpen] = React.useState(false);
  const [search, setSearch] = React.useState("");
  const [suggestions, setSuggestions] = React.useState<SuggestionsState>({
    status: "idle",
  });
  const [resolvedLabel, setResolvedLabel] = React.useState<ResolvedLabel | null>(
    null
  );
  const [activeIndex, setActiveIndex] = React.useState(-1);

  const containerRef = React.useRef<HTMLDivElement>(null);
  const triggerRef = React.useRef<HTMLButtonElement>(null);
  const clearRef = React.useRef<HTMLButtonElement>(null);
  const labelReqIdRef = React.useRef(0);
  const searchReqIdRef = React.useRef(0);

  const currentValue = extractCurrentValue(value);
  // Go models store an unset integer foreign key as 0.
  const isEmptyValue =
    currentValue === null ||
    currentValue === undefined ||
    currentValue === "" ||
    currentValue === 0 ||
    currentValue === "0";
  const valueKey = isEmptyValue ? "" : String(currentValue);

  const [prevTrack, setPrevTrack] = React.useState({ model, valueKey });
  if (prevTrack.model !== model || prevTrack.valueKey !== valueKey) {
    setPrevTrack({ model, valueKey });
    if (
      isEmptyValue ||
      (resolvedLabel &&
        (resolvedLabel.model !== model || resolvedLabel.value !== valueKey))
    ) {
      setResolvedLabel(null);
    }
  }

  const hasMatchingLabel =
    resolvedLabel !== null &&
    resolvedLabel.model === model &&
    (isEmptyValue || resolvedLabel.value === valueKey);
  const selectedLabel = hasMatchingLabel ? resolvedLabel.label : "";

  // Fetch label whenever value or model changes externally.
  React.useEffect(() => {
    const reqId = ++labelReqIdRef.current;
    if (isEmptyValue) return;
    if (
      resolvedLabel !== null &&
      resolvedLabel.model === model &&
      resolvedLabel.value === valueKey
    ) {
      return;
    }

    let cancelled = false;
    adminAPI
      .getObject<Record<string, unknown>>(model, currentValue)
      .then((obj) => {
        if (cancelled || reqId !== labelReqIdRef.current) return;
        const candidate = obj?.name ?? obj?.title ?? obj?.label ?? obj?.email;
        const label =
          typeof candidate === "string" && candidate.trim() !== ""
            ? candidate
            : `ID: ${valueKey}`;
        setResolvedLabel({ model, value: valueKey, label });
      })
      .catch(() => {
        if (cancelled || reqId !== labelReqIdRef.current) return;
        setResolvedLabel({ model, value: valueKey, label: `ID: ${valueKey}` });
      });

    return () => {
      cancelled = true;
    };
  }, [currentValue, isEmptyValue, model, resolvedLabel, valueKey]);

  const canSearch = !requireSearch || search.trim() !== "";
  const matchesCurrentQuery =
    suggestions.status !== "idle" &&
    suggestions.model === model &&
    suggestions.search === search;
  const options =
    matchesCurrentQuery && suggestions.status === "loaded"
      ? suggestions.items
      : undefined;
  const errorMessage =
    matchesCurrentQuery && suggestions.status === "error"
      ? suggestions.message
      : null;

  // Debounced autocomplete fetch with out-of-order response protection.
  React.useEffect(() => {
    if (!open || disabled || !canSearch) return;

    let cancelled = false;
    const reqId = ++searchReqIdRef.current;

    const timer = setTimeout(() => {
      adminAPI
        .autocomplete(model, "", search, 10)
        .then((response) => {
          if (cancelled || reqId !== searchReqIdRef.current) return;
          setSuggestions({
            status: "loaded",
            model,
            search,
            items: response.results ?? [],
          });
        })
        .catch((err) => {
          if (cancelled || reqId !== searchReqIdRef.current) return;
          setSuggestions({
            status: "error",
            model,
            search,
            message: parseApiError(err, "Failed to load options.").message,
          });
        });
    }, 300);

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [search, model, open, disabled, canSearch]);

  // Click outside handler.
  React.useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (
        containerRef.current &&
        !containerRef.current.contains(event.target as Node)
      ) {
        setOpen(false);
        setActiveIndex(-1);
      }
    };
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, []);

  const setOpenState = (next: boolean) => {
    setOpen(next);
    setActiveIndex(-1);
  };

  const selectOption = (option: AutocompleteItem) => {
    setResolvedLabel({
      model,
      value: String(option.value),
      label: option.label,
    });
    onChange(option.value);
    setOpenState(false);
    triggerRef.current?.focus();
  };

  const handleClear = () => {
    setResolvedLabel(null);
    setSearch("");
    setOpenState(false);
    onChange(null);
    triggerRef.current?.focus();
  };

  const effectiveActiveIndex =
    open && options && activeIndex >= 0 && activeIndex < options.length
      ? activeIndex
      : -1;

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (disabled) return;

    if (e.key === "Escape") {
      if (open) {
        e.preventDefault();
        setOpenState(false);
        triggerRef.current?.focus();
      }
      return;
    }

    if (e.key === "ArrowDown") {
      e.preventDefault();
      if (!open) {
        setOpenState(true);
        return;
      }
      if (options && options.length > 0) {
        setActiveIndex((prev) =>
          prev < 0 || prev >= options.length - 1 ? 0 : prev + 1
        );
      }
      return;
    }

    if (e.key === "ArrowUp") {
      e.preventDefault();
      if (!open) {
        setOpenState(true);
        return;
      }
      if (options && options.length > 0) {
        setActiveIndex((prev) =>
          prev <= 0 || prev >= options.length ? options.length - 1 : prev - 1
        );
      }
      return;
    }

    if (e.key === "Enter" && open && e.target !== clearRef.current) {
      // Enter inside the open popup never submits the surrounding form; it
      // selects the highlighted option when there is one.
      e.preventDefault();
      const option =
        options && effectiveActiveIndex >= 0
          ? options[effectiveActiveIndex]
          : undefined;
      if (option) {
        selectOption(option);
      }
    }
  };

  const activeDescendantId =
    effectiveActiveIndex >= 0 ? optionId(effectiveActiveIndex) : undefined;

  const showClear = clearable && !disabled && !isEmptyValue;

  return (
    <div
      className="relative w-full"
      ref={containerRef}
      onKeyDown={handleKeyDown}
      onBlur={(e) => {
        if (
          open &&
          containerRef.current &&
          !containerRef.current.contains(e.relatedTarget as Node | null)
        ) {
          setOpenState(false);
        }
      }}
    >
      <div className="relative flex items-center">
        <button
          ref={triggerRef}
          id={id}
          type="button"
          role={open ? undefined : "combobox"}
          aria-expanded={open}
          aria-haspopup="listbox"
          aria-controls={listboxId}
          aria-invalid={ariaInvalid}
          aria-describedby={ariaDescribedBy}
          aria-required={ariaRequired ?? (required || undefined)}
          onClick={() => {
            if (disabled) return;
            setOpenState(!open);
          }}
          className={cn(
            "flex h-9 w-full items-center justify-between rounded border border-border bg-surface-2 px-3 py-1.5 text-ui text-foreground transition-colors duration-fast ease-out focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:border-border-strong disabled:cursor-not-allowed disabled:opacity-50",
            isEmptyValue && "text-muted-foreground",
            showClear && "pr-14"
          )}
          disabled={disabled}
        >
          <span className="truncate">{selectedLabel || placeholder}</span>
          <ChevronsUpDown
            className={cn(
              "ml-2 h-4 w-4 shrink-0 text-muted-foreground",
              showClear && "mr-5"
            )}
            aria-hidden
          />
        </button>

        {showClear && (
          <button
            ref={clearRef}
            type="button"
            data-testid="searchable-select-clear"
            aria-label="Clear selection"
            onClick={handleClear}
            className="absolute right-8 inline-flex h-6 w-6 items-center justify-center rounded-sm text-muted-foreground hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            <X className="h-3.5 w-3.5" aria-hidden />
          </button>
        )}
      </div>

      {open && !disabled && (
        <div className="absolute z-50 mt-1 max-h-60 w-full overflow-hidden rounded border border-border bg-surface-3 text-foreground shadow-overlay">
          <div className="flex items-center border-b border-border-subtle px-3">
            <Search
              className="mr-2 h-4 w-4 shrink-0 text-muted-foreground"
              aria-hidden
            />
            <input
              autoFocus
              role="combobox"
              aria-expanded={open}
              aria-haspopup="listbox"
              aria-autocomplete="list"
              aria-label="Filter options"
              aria-controls={listboxId}
              aria-activedescendant={activeDescendantId}
              className="flex h-9 w-full bg-transparent py-2 text-ui text-foreground outline-none placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:opacity-50"
              placeholder="Search..."
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
                setActiveIndex(-1);
              }}
              disabled={disabled}
            />
          </div>
          <div
            id={listboxId}
            role="listbox"
            onMouseDown={(e) => e.preventDefault()}
            className="overflow-y-auto max-h-52 p-1"
          >
            {!canSearch && (
              <div className="py-6 text-center text-meta text-muted-foreground">
                Type to search.
              </div>
            )}
            {canSearch && !options && !errorMessage && (
              <div
                role="status"
                aria-label="Loading options"
                className="flex items-center justify-center p-4"
              >
                <Loader2
                  className="h-4 w-4 animate-spin text-muted-foreground"
                  aria-hidden
                />
              </div>
            )}
            {canSearch && errorMessage && (
              <div
                role="alert"
                className="px-3 py-4 text-center text-meta text-danger"
              >
                {errorMessage}
              </div>
            )}
            {canSearch && options?.length === 0 && (
              <div className="py-6 text-center text-meta text-muted-foreground">
                No items found.
              </div>
            )}
            {canSearch &&
              options?.map((option, idx) => {
                const isSelected =
                  !isEmptyValue && valueKey === String(option.value);
                const isActive = idx === effectiveActiveIndex;
                return (
                  <button
                    key={String(option.value)}
                    id={optionId(idx)}
                    role="option"
                    aria-selected={isSelected}
                    tabIndex={-1}
                    type="button"
                    className={cn(
                      "relative flex w-full cursor-default select-none items-center rounded-sm py-1.5 pl-8 pr-2 text-ui outline-none hover:bg-surface-sunken",
                      isSelected && "bg-surface-sunken/60 font-medium",
                      isActive && "bg-surface-sunken text-foreground"
                    )}
                    onMouseEnter={() => setActiveIndex(idx)}
                    onClick={() => selectOption(option)}
                  >
                    <span className="absolute left-2 flex h-3.5 w-3.5 items-center justify-center">
                      {isSelected && <Check className="h-4 w-4" aria-hidden />}
                    </span>
                    <span className="truncate">{option.label}</span>
                  </button>
                );
              })}
          </div>
        </div>
      )}
    </div>
  );
}
