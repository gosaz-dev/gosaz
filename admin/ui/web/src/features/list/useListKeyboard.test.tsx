import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";
import { useListKeyboard } from "./useListKeyboard";

interface Row {
  id: number;
  name: string;
}

const ROWS: Row[] = [
  { id: 10, name: "First" },
  { id: 20, name: "Second" },
  { id: 30, name: "Third" },
];

function Harness({
  initialOpenId = null,
  initialSelected = [],
  onOpen = vi.fn(),
  onCloseInspector = vi.fn(),
  onToggleSelect = vi.fn(),
  onClearSelection = vi.fn(),
  onFocusSearch = vi.fn(),
}: {
  initialOpenId?: string | null;
  initialSelected?: (string | number)[];
  onOpen?: (id: string | number, idx: number) => void;
  onCloseInspector?: () => void;
  onToggleSelect?: (id: string | number) => void;
  onClearSelection?: () => void;
  onFocusSearch?: () => void;
}) {
  const [focusedIndex, setFocusedIndex] = useState(-1);
  useListKeyboard({
    rows: ROWS,
    openId: initialOpenId,
    selectedIds: initialSelected,
    focusedIndex,
    setFocusedIndex,
    onOpen,
    onCloseInspector,
    onToggleSelect,
    onClearSelection,
    onFocusSearch,
  });
  return (
    <div>
      <input data-testid="text-input" />
      <textarea data-testid="textarea-input" />
      <output data-testid="focused-index">{focusedIndex}</output>
      <table>
        <tbody>
          {ROWS.map((row, idx) => (
            <tr
              key={row.id}
              data-record-id={String(row.id)}
              tabIndex={idx === Math.max(focusedIndex, 0) ? 0 : -1}
            >
              <td>{row.name}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

describe("useListKeyboard", () => {
  it("moves keyboard focus to the highlighted row so Enter acts on it", () => {
    const { container } = render(<Harness />);
    const row = (id: number) =>
      container.querySelector<HTMLElement>(`tr[data-record-id="${id}"]`);
    row(10)?.focus();

    fireEvent.keyDown(document.activeElement ?? document.body, { key: "j" });
    expect(document.activeElement).toBe(row(10));

    fireEvent.keyDown(document.activeElement ?? document.body, { key: "j" });
    expect(document.activeElement).toBe(row(20));

    fireEvent.keyDown(document.activeElement ?? document.body, { key: "j" });
    expect(document.activeElement).toBe(row(30));

    fireEvent.keyDown(document.activeElement ?? document.body, { key: "k" });
    expect(document.activeElement).toBe(row(20));
  });

  it("ignores list shortcuts while a modal dialog is open, whatever the event target", () => {
    const onOpen = vi.fn();
    const onFocusSearch = vi.fn();
    const onCloseInspector = vi.fn();
    render(
      <>
        <Harness
          initialOpenId="10"
          onOpen={onOpen}
          onFocusSearch={onFocusSearch}
          onCloseInspector={onCloseInspector}
        />
        <div role="dialog" aria-label="Command palette" />
      </>
    );
    for (const key of ["j", "k", "x", "/", "Enter", "Escape"]) {
      fireEvent.keyDown(document.body, { key });
    }
    expect(screen.getByTestId("focused-index")).toHaveTextContent("-1");
    expect(onOpen).not.toHaveBeenCalled();
    expect(onFocusSearch).not.toHaveBeenCalled();
    expect(onCloseInspector).not.toHaveBeenCalled();
  });

  it("does not pull focus out of a dialog or search box when moving rows", () => {
    render(<Harness />);
    const input = screen.getByTestId("text-input");
    input.focus();
    fireEvent.keyDown(input, { key: "j" });
    expect(document.activeElement).toBe(input);
  });

  it("moves row focus with j and k within bounds", () => {
    render(<Harness />);
    expect(screen.getByTestId("focused-index")).toHaveTextContent("-1");

    fireEvent.keyDown(document.body, { key: "j" });
    expect(screen.getByTestId("focused-index")).toHaveTextContent("0");

    fireEvent.keyDown(document.body, { key: "j" });
    expect(screen.getByTestId("focused-index")).toHaveTextContent("1");

    fireEvent.keyDown(document.body, { key: "j" });
    expect(screen.getByTestId("focused-index")).toHaveTextContent("2");

    fireEvent.keyDown(document.body, { key: "j" });
    expect(screen.getByTestId("focused-index")).toHaveTextContent("2");

    fireEvent.keyDown(document.body, { key: "k" });
    expect(screen.getByTestId("focused-index")).toHaveTextContent("1");

    fireEvent.keyDown(document.body, { key: "k" });
    expect(screen.getByTestId("focused-index")).toHaveTextContent("0");

    fireEvent.keyDown(document.body, { key: "k" });
    expect(screen.getByTestId("focused-index")).toHaveTextContent("0");
  });

  it("toggles selection with x and opens inspector with Enter on focused row", () => {
    const onToggleSelect = vi.fn();
    const onOpen = vi.fn();
    render(<Harness onToggleSelect={onToggleSelect} onOpen={onOpen} />);

    fireEvent.keyDown(document.body, { key: "j" });
    fireEvent.keyDown(document.body, { key: "j" });
    fireEvent.keyDown(document.body, { key: "x" });
    expect(onToggleSelect).toHaveBeenCalledWith(20);

    fireEvent.keyDown(document.body, { key: "Enter" });
    expect(onOpen).toHaveBeenCalledWith(20, 1);
  });

  it("closes inspector first on Esc, otherwise clears selection", () => {
    const onCloseInspector = vi.fn();
    const onClearSelection = vi.fn();
    const { rerender } = render(
      <Harness
        initialOpenId="10"
        initialSelected={[10, 20]}
        onCloseInspector={onCloseInspector}
        onClearSelection={onClearSelection}
      />
    );

    fireEvent.keyDown(document.body, { key: "Escape" });
    expect(onCloseInspector).toHaveBeenCalledOnce();
    expect(onClearSelection).not.toHaveBeenCalled();

    rerender(
      <Harness
        initialOpenId={null}
        initialSelected={[10, 20]}
        onCloseInspector={onCloseInspector}
        onClearSelection={onClearSelection}
      />
    );

    fireEvent.keyDown(document.body, { key: "Escape" });
    expect(onClearSelection).toHaveBeenCalledOnce();
  });

  it("focuses search on / and ignores j/k/x/Enter// when target is an input or textarea", () => {
    const onFocusSearch = vi.fn();
    const onToggleSelect = vi.fn();
    const onOpen = vi.fn();
    render(
      <Harness
        onFocusSearch={onFocusSearch}
        onToggleSelect={onToggleSelect}
        onOpen={onOpen}
      />
    );

    const input = screen.getByTestId("text-input");
    const textarea = screen.getByTestId("textarea-input");

    fireEvent.keyDown(input, { key: "j" });
    fireEvent.keyDown(input, { key: "x" });
    fireEvent.keyDown(input, { key: "Enter" });
    fireEvent.keyDown(input, { key: "/" });
    fireEvent.keyDown(textarea, { key: "j" });
    fireEvent.keyDown(textarea, { key: "/" });

    expect(screen.getByTestId("focused-index")).toHaveTextContent("-1");
    expect(onToggleSelect).not.toHaveBeenCalled();
    expect(onOpen).not.toHaveBeenCalled();
    expect(onFocusSearch).not.toHaveBeenCalled();

    fireEvent.keyDown(document.body, { key: "/" });
    expect(onFocusSearch).toHaveBeenCalledOnce();
  });

  it("scrolls the newly focused row into view with block: 'nearest' on j and k", () => {
    const scrollSpies = new Map(ROWS.map((r) => [r.id, vi.fn()]));
    function TableHarness() {
      const [focusedIndex, setFocusedIndex] = useState(-1);
      useListKeyboard({
        rows: ROWS,
        openId: null,
        selectedIds: [],
        focusedIndex,
        setFocusedIndex,
        onOpen: vi.fn(),
        onCloseInspector: vi.fn(),
        onToggleSelect: vi.fn(),
        onClearSelection: vi.fn(),
        onFocusSearch: vi.fn(),
      });
      return (
        <table>
          <tbody>
            {ROWS.map((row) => (
              <tr
                key={row.id}
                data-record-id={String(row.id)}
                ref={(el) => {
                  if (el) {
                    el.scrollIntoView = scrollSpies.get(row.id)!;
                  }
                }}
              >
                <td>{row.name}</td>
              </tr>
            ))}
          </tbody>
        </table>
      );
    }

    render(<TableHarness />);

    fireEvent.keyDown(document.body, { key: "j" });
    expect(scrollSpies.get(10)).toHaveBeenCalledWith({ block: "nearest" });

    fireEvent.keyDown(document.body, { key: "j" });
    expect(scrollSpies.get(20)).toHaveBeenCalledWith({ block: "nearest" });

    fireEvent.keyDown(document.body, { key: "k" });
    expect(scrollSpies.get(10)).toHaveBeenCalledTimes(2);
    expect(scrollSpies.get(10)).toHaveBeenLastCalledWith({ block: "nearest" });
  });
});
