import type React from "react";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { SearchableSelect } from "./searchable-select";

const getObjectMock = vi.hoisted(() => vi.fn());
const autocompleteMock = vi.hoisted(() => vi.fn());

vi.mock("../../api/client", () => ({
  adminAPI: {
    getObject: (...args: any[]) => getObjectMock(...args),
    autocomplete: (...args: any[]) => autocompleteMock(...args),
  },
}));

describe("SearchableSelect", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("updates the shown label when value changes externally and resets to placeholder when cleared", async () => {
    getObjectMock
      .mockResolvedValueOnce({ id: 1, name: "Alpha" })
      .mockResolvedValueOnce({ id: 2, name: "Beta" });

    const { rerender } = render(
      <SearchableSelect
        model="categories"
        value={1}
        onChange={vi.fn()}
        placeholder="Select category..."
      />
    );

    const combobox = screen.getByRole("combobox");
    await waitFor(() => {
      expect(combobox).toHaveTextContent("Alpha");
    });

    rerender(
      <SearchableSelect
        model="categories"
        value={2}
        onChange={vi.fn()}
        placeholder="Select category..."
      />
    );

    await waitFor(() => {
      expect(combobox).toHaveTextContent("Beta");
    });

    rerender(
      <SearchableSelect
        model="categories"
        value={null}
        onChange={vi.fn()}
        placeholder="Select category..."
      />
    );

    expect(combobox).toHaveTextContent("Select category...");
  });

  it("treats a zero foreign key as unset and does not fetch a label", () => {
    render(
      <SearchableSelect
        model="coupons"
        value={0}
        onChange={vi.fn()}
        placeholder="Select coupon..."
      />
    );

    expect(screen.getByRole("combobox")).toHaveTextContent("Select coupon...");
    expect(getObjectMock).not.toHaveBeenCalled();
  });

  it("ignores out-of-order autocomplete responses", async () => {
    vi.useFakeTimers();

    let resolveFirst!: (val: any) => void;
    let resolveSecond!: (val: any) => void;
    autocompleteMock
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveFirst = resolve;
          })
      )
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveSecond = resolve;
          })
      );

    render(
      <SearchableSelect
        model="categories"
        value={null}
        onChange={vi.fn()}
        requireSearch
      />
    );

    fireEvent.click(screen.getByRole("combobox"));
    const input = screen.getByPlaceholderText("Search...");

    // First query "a"
    fireEvent.change(input, { target: { value: "a" } });
    await act(async () => {
      vi.advanceTimersByTime(300);
    });
    expect(autocompleteMock).toHaveBeenCalledTimes(1);

    // Second query "ab"
    fireEvent.change(input, { target: { value: "ab" } });
    await act(async () => {
      vi.advanceTimersByTime(300);
    });
    expect(autocompleteMock).toHaveBeenCalledTimes(2);

    // Second resolves first
    await act(async () => {
      resolveSecond({ results: [{ value: 2, label: "Abacus" }] });
      await Promise.resolve();
    });
    expect(screen.getByRole("option", { name: "Abacus" })).toBeInTheDocument();

    // First (stale) resolves later and must be ignored
    await act(async () => {
      resolveFirst({ results: [{ value: 1, label: "Apple" }] });
      await Promise.resolve();
    });
    expect(screen.getByRole("option", { name: "Abacus" })).toBeInTheDocument();
    expect(screen.queryByRole("option", { name: "Apple" })).not.toBeInTheDocument();
  });

  it("shows a role='alert' error row instead of 'No items found' when autocomplete fails", async () => {
    vi.useFakeTimers();
    autocompleteMock.mockRejectedValue(new Error("Service unavailable"));

    render(<SearchableSelect model="categories" value={null} onChange={vi.fn()} />);

    fireEvent.click(screen.getByRole("combobox"));
    await act(async () => {
      vi.advanceTimersByTime(300);
      await Promise.resolve();
    });

    const alert = screen.getByRole("alert");
    expect(alert).toHaveTextContent("Service unavailable");
    expect(screen.queryByText(/No items found/i)).not.toBeInTheDocument();
  });

  it("does not let Enter in the open search box submit the surrounding form", async () => {
    vi.useFakeTimers();
    const onChange = vi.fn();
    const onSubmit = vi.fn((e: React.FormEvent) => e.preventDefault());
    autocompleteMock.mockResolvedValue({ results: [] });

    render(
      <form onSubmit={onSubmit}>
        <SearchableSelect model="categories" value={null} onChange={onChange} />
      </form>
    );

    fireEvent.click(screen.getByRole("combobox"));
    await act(async () => {
      vi.advanceTimersByTime(300);
      await Promise.resolve();
    });

    const input = screen.getByPlaceholderText("Search...");
    fireEvent.change(input, { target: { value: "cat" } });
    // No option is highlighted: Enter must be swallowed, not submit the form.
    const notCancelled = fireEvent.keyDown(input, { key: "Enter" });
    expect(notCancelled).toBe(false);
    expect(onChange).not.toHaveBeenCalled();
  });

  it("exposes combobox ARIA attributes and supports ArrowDown, ArrowUp, Enter, and Escape", async () => {
    vi.useFakeTimers();
    const onChange = vi.fn();
    autocompleteMock.mockResolvedValue({
      results: [
        { value: 10, label: "Books" },
        { value: 20, label: "Music" },
        { value: 30, label: "Games" },
      ],
    });

    render(<SearchableSelect model="categories" value={null} onChange={onChange} />);

    const combobox = screen.getByRole("combobox");
    expect(combobox).toHaveAttribute("aria-expanded", "false");
    const controlsId = combobox.getAttribute("aria-controls");
    expect(controlsId).toBeTruthy();

    fireEvent.click(combobox);
    expect(combobox).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByRole("listbox")).toHaveAttribute("id", controlsId);

    await act(async () => {
      vi.advanceTimersByTime(300);
      await Promise.resolve();
    });

    const input = screen.getByPlaceholderText("Search...");
    expect(input).toHaveAttribute("role", "combobox");
    expect(input).toHaveAttribute("aria-expanded", "true");
    expect(input).toHaveAttribute("aria-controls", controlsId);
    expect(screen.getAllByRole("combobox")).toHaveLength(1);

    const options = screen.getAllByRole("option");
    expect(options).toHaveLength(3);

    // ArrowDown -> option 0 ("Books")
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", options[0].id);

    // ArrowDown -> option 1 ("Music")
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", options[1].id);

    // ArrowUp -> back to option 0 ("Books")
    fireEvent.keyDown(input, { key: "ArrowUp" });
    expect(input).toHaveAttribute("aria-activedescendant", options[0].id);

    // Enter selects option 0 and closes
    fireEvent.keyDown(input, { key: "Enter" });
    expect(onChange).toHaveBeenCalledWith(10);
    expect(combobox).toHaveAttribute("aria-expanded", "false");
    expect(combobox).toHaveTextContent("Books");

    // Re-open and press Escape closes without calling onChange again
    fireEvent.click(combobox);
    expect(combobox).toHaveAttribute("aria-expanded", "true");
    fireEvent.keyDown(screen.getByPlaceholderText("Search..."), { key: "Escape" });
    expect(combobox).toHaveAttribute("aria-expanded", "false");
    expect(onChange).toHaveBeenCalledTimes(1);
  });

  it("keeps options out of the Tab order, handles Escape/Arrows inside container, and closes on blur outside", async () => {
    vi.useFakeTimers();
    autocompleteMock.mockResolvedValue({
      results: [
        { value: 10, label: "Books" },
        { value: 20, label: "Music" },
      ],
    });

    render(
      <div>
        <SearchableSelect model="categories" value={null} onChange={vi.fn()} />
        <button type="button">Outside button</button>
      </div>
    );

    const trigger = screen.getByRole("combobox");
    fireEvent.click(trigger);

    await act(async () => {
      vi.advanceTimersByTime(300);
      await Promise.resolve();
    });

    const input = screen.getByPlaceholderText("Search...");
    const options = screen.getAllByRole("option");
    expect(options).toHaveLength(2);
    for (const opt of options) {
      expect(opt).toHaveAttribute("tabindex", "-1");
    }

    // Even if focus lands on an option, ArrowDown and Escape still work via container handler
    options[0].focus();
    fireEvent.keyDown(options[0], { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", options[0].id);

    fireEvent.keyDown(options[0], { key: "Escape" });
    expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
    expect(trigger).toHaveFocus();

    // Re-open and blur outside container -> closes dropdown
    fireEvent.click(trigger);
    expect(screen.getByRole("listbox")).toBeInTheDocument();
    const reopenedInput = screen.getByPlaceholderText("Search...");
    const outsideButton = screen.getByRole("button", { name: "Outside button" });
    fireEvent.blur(reopenedInput, { relatedTarget: outsideButton });
    expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });

  it("renders a clear button when clearable and value is set, clearing to null", async () => {
    getObjectMock.mockResolvedValue({ id: 5, name: "Hardware" });
    const onChange = vi.fn();

    render(
      <SearchableSelect
        model="categories"
        value={5}
        onChange={onChange}
        clearable
        placeholder="Select category..."
      />
    );

    await waitFor(() => {
      expect(screen.getByRole("combobox")).toHaveTextContent("Hardware");
    });

    const clearBtn = screen.getByRole("button", { name: "Clear selection" });
    fireEvent.click(clearBtn);
    expect(onChange).toHaveBeenCalledWith(null);
  });
});
