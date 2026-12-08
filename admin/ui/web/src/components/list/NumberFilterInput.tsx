import { useCallback, useEffect, useRef, useState } from "react";
import type React from "react";
import { FILTER_DEBOUNCE_MS } from "../../features/list/useListState";
import { Input } from "../ui/input";

export interface NumberFilterInputProps {
  id: string;
  "data-testid"?: string;
  placeholder?: string;
  className?: string;
  value: string;
  onCommit: (value: string) => void;
}

export function NumberFilterInput({
  id,
  "data-testid": testId,
  placeholder,
  className,
  value,
  onCommit,
}: NumberFilterInputProps) {
  const [draft, setDraft] = useState(value);
  const [prevValue, setPrevValue] = useState(value);

  if (prevValue !== value) {
    setPrevValue(value);
    setDraft(value);
  }

  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const lastCommittedRef = useRef(value);
  const onCommitRef = useRef(onCommit);

  useEffect(() => {
    onCommitRef.current = onCommit;
  }, [onCommit]);

  const cancelTimer = useCallback(() => {
    if (timerRef.current !== null) {
      clearTimeout(timerRef.current);
      timerRef.current = null;
    }
  }, []);

  useEffect(() => {
    cancelTimer();
    lastCommittedRef.current = value;
  }, [value, cancelTimer]);

  useEffect(() => cancelTimer, [cancelTimer]);

  const commit = useCallback(
    (nextValue: string) => {
      cancelTimer();
      if (nextValue === lastCommittedRef.current) return;
      lastCommittedRef.current = nextValue;
      onCommitRef.current(nextValue);
    },
    [cancelTimer]
  );

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const nextValue = e.target.value;
    setDraft(nextValue);
    cancelTimer();
    if (nextValue === lastCommittedRef.current) return;
    timerRef.current = setTimeout(() => {
      timerRef.current = null;
      if (nextValue === lastCommittedRef.current) return;
      lastCommittedRef.current = nextValue;
      onCommitRef.current(nextValue);
    }, FILTER_DEBOUNCE_MS);
  };

  const handleBlur = () => {
    commit(draft);
  };

  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter") {
      commit(draft);
    }
  };

  return (
    <Input
      id={id}
      data-testid={testId}
      type="number"
      inputMode="decimal"
      placeholder={placeholder}
      className={className}
      value={draft}
      onChange={handleChange}
      onBlur={handleBlur}
      onKeyDown={handleKeyDown}
    />
  );
}
