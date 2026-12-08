import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { ListFilterPanel } from "./ListFilterPanel";
import { DebouncedFilterInput } from "./DebouncedFilterInput";
import { FILTER_DEBOUNCE_MS } from "../../features/list/useListState";
import type { FilterMetadata } from "../../api/types";

function renderFilters(filters: FilterMetadata[]) {
  const resetPage = vi.fn();
  function Harness() {
    const [activeFilters, setActiveFilters] = useState<Record<string, any>>({});
    return <>
      <ListFilterPanel filters={filters} activeFilters={activeFilters}
        setActiveFilters={setActiveFilters} resetPage={resetPage} />
      <output data-testid="active-filters">{JSON.stringify(activeFilters)}</output>
    </>;
  }
  render(<Harness />);
  return resetPage;
}

describe("ListFilterPanel", () => {
  it("offers All, Yes, and No for Boolean filters", () => {
    renderFilters([{ name: "active", type: "boolean", label: "Active" }]);
    fireEvent.keyDown(screen.getByTestId("filter-active"), { key: "ArrowDown" });
    expect(screen.getByRole("option", { name: "All" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Yes" })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("option", { name: "No" }));
    expect(screen.getByTestId("active-filters")).toHaveTextContent('"active":"false"');
  });

  it.each(["date_range", "date", "datetime"])("sets lower and upper date bounds for %s", (type) => {
    renderFilters([{ name: "created_at", type, label: "Created" }]);
    expect(screen.getByLabelText("Created From")).toHaveAttribute("type", "date");
    expect(screen.getByLabelText("Created To")).toHaveAttribute("type", "date");
    fireEvent.change(screen.getByLabelText("Created From"), { target: { value: "2026-01-01" } });
    fireEvent.change(screen.getByLabelText("Created To"), { target: { value: "2026-01-31" } });
    expect(screen.getByTestId("active-filters")).toHaveTextContent('"created_at__gte":"2026-01-01"');
    expect(screen.getByTestId("active-filters")).toHaveTextContent('"created_at__lte":"2026-01-31"');
    fireEvent.change(screen.getByLabelText("Created From"), { target: { value: "" } });
    expect(screen.getByTestId("active-filters")).not.toHaveTextContent("created_at__gte");
    expect(screen.getByTestId("active-filters")).toHaveTextContent('"created_at__lte":"2026-01-31"');
  });

  it("offers numeric minimum and maximum inputs", () => {
    renderFilters([{ name: "price", type: "number", label: "Price" }]);
    const minInput = screen.getByLabelText("Price minimum");
    const maxInput = screen.getByLabelText("Price maximum");
    fireEvent.change(minInput, { target: { value: "10" } });
    fireEvent.blur(minInput);
    fireEvent.change(maxInput, { target: { value: "50" } });
    fireEvent.blur(maxInput);
    expect(screen.getByTestId("active-filters")).toHaveTextContent('"price__gte":"10"');
    expect(screen.getByTestId("active-filters")).toHaveTextContent('"price__lte":"50"');
  });

  it("shows an active choice whose value is 0 instead of All", () => {
    render(
      <ListFilterPanel
        filters={[{ name: "priority", type: "choice", label: "Priority", choices: [
          { value: 0, label: "Low" }, { value: 1, label: "High" },
        ] }]}
        activeFilters={{ priority: 0 }}
        setActiveFilters={vi.fn()}
        resetPage={vi.fn()}
      />
    );
    expect(screen.getByTestId("filter-priority")).toHaveTextContent("Low");
  });

  it("offers configured choices without inventing matching counts", () => {
    renderFilters([{ name: "status", type: "choice", label: "Status", choices: [
      { value: "open", label: "Open" }, { value: "closed", label: "Closed" },
    ] }]);
    fireEvent.keyDown(screen.getByTestId("filter-status"), { key: "ArrowDown" });
    expect(screen.getByRole("option", { name: "Open" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Closed" })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("option", { name: "Open" }));
    expect(screen.getByTestId("active-filters")).toHaveTextContent('"status":"open"');
  });

  it("deletes filter keys instead of storing empty strings when filters are cleared", () => {
    renderFilters([
      {
        name: "status",
        type: "choice",
        label: "Status",
        choices: [{ value: "open", label: "Open" }],
      },
      { name: "active", type: "Bool", label: "Active" },
      { name: "price", type: "Float64", label: "Price" },
      { name: "sku", type: "String", label: "SKU" },
    ]);

    // Choice -> select then reset to All
    fireEvent.keyDown(screen.getByTestId("filter-status"), { key: "ArrowDown" });
    fireEvent.click(screen.getByRole("option", { name: "Open" }));
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({ status: "open" });
    fireEvent.keyDown(screen.getByTestId("filter-status"), { key: "ArrowDown" });
    fireEvent.click(screen.getByRole("option", { name: "All" }));
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({});

    // Boolean (PascalCase "Bool") -> select then reset to All
    fireEvent.keyDown(screen.getByTestId("filter-active"), { key: "ArrowDown" });
    fireEvent.click(screen.getByRole("option", { name: "Yes" }));
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({ active: "true" });
    fireEvent.keyDown(screen.getByTestId("filter-active"), { key: "ArrowDown" });
    fireEvent.click(screen.getByRole("option", { name: "All" }));
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({});

    // Number (PascalCase "Float64") -> set min/max then clear
    const minInput = screen.getByLabelText("Price minimum");
    const maxInput = screen.getByLabelText("Price maximum");
    fireEvent.change(minInput, { target: { value: "10" } });
    fireEvent.blur(minInput);
    fireEvent.change(maxInput, { target: { value: "50" } });
    fireEvent.blur(maxInput);
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({
      price__gte: "10",
      price__lte: "50",
    });
    fireEvent.change(minInput, { target: { value: "" } });
    fireEvent.blur(minInput);
    fireEvent.change(maxInput, { target: { value: "" } });
    fireEvent.blur(maxInput);
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({});

    // Text (PascalCase "String") -> type then clear
    const skuInput = screen.getByTestId("filter-sku");
    fireEvent.change(skuInput, { target: { value: "ABC" } });
    fireEvent.blur(skuInput);
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({ sku: "ABC" });
    fireEvent.change(skuInput, { target: { value: "" } });
    fireEvent.blur(skuInput);
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({});
  });

  it("recognizes PascalCase date/datetime/integer/boolean filter types", () => {
    renderFilters([
      { name: "created_at", type: "Time", label: "Created" },
      { name: "born_on", type: "Date", label: "Born" },
      { name: "stock", type: "Int64", label: "Stock" },
      { name: "published", type: "Bool", label: "Published" },
    ]);

    expect(screen.getByLabelText("Created From")).toHaveAttribute("type", "date");
    expect(screen.getByLabelText("Born From")).toHaveAttribute("type", "date");
    expect(screen.getByLabelText("Stock minimum")).toHaveAttribute("type", "number");
    expect(screen.getByTestId("filter-published")).toBeInTheDocument();
  });

  it("uses fieldset/legend with no dangling label htmlFor and stacks date ranges vertically below sm", () => {
    renderFilters([
      { name: "created_at", type: "date_range", label: "Created" },
      { name: "updated_at", type: "date_range", label: "Updated" },
      { name: "price", type: "number", label: "Price" },
    ]);

    // Every <label htmlFor> must point to an existing element id
    const labels = document.querySelectorAll("label[for]");
    for (const label of labels) {
      const forId = label.getAttribute("for");
      expect(document.getElementById(forId!)).not.toBeNull();
    }

    // Multiple date filters have distinct accessible names including the field label
    expect(screen.getByLabelText("Created From")).toHaveAttribute("type", "date");
    expect(screen.getByLabelText("Created To")).toHaveAttribute("type", "date");
    expect(screen.getByLabelText("Updated From")).toHaveAttribute("type", "date");
    expect(screen.getByLabelText("Updated To")).toHaveAttribute("type", "date");

    // Date range inputs stack vertically below sm
    const dateRow = screen.getByLabelText("Created From").closest("div")?.parentElement;
    expect(dateRow?.className).toContain("flex-col");
    expect(dateRow?.className).toContain("sm:flex-row");
  });
});

describe("DebouncedFilterInput debouncing", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("debounces typing '1000' and commits once after FILTER_DEBOUNCE_MS", () => {
    vi.useFakeTimers();
    const onCommit = vi.fn();
    render(
      <DebouncedFilterInput
        id="filter-price-min"
        data-testid="filter-price-min"
        type="number"
        inputMode="decimal"
        placeholder="Min"
        value=""
        onCommit={onCommit}
      />
    );

    const input = screen.getByTestId("filter-price-min");
    for (const partial of ["1", "10", "100", "1000"]) {
      fireEvent.change(input, { target: { value: partial } });
      act(() => {
        vi.advanceTimersByTime(100);
      });
    }

    expect(onCommit).not.toHaveBeenCalled();

    act(() => {
      vi.advanceTimersByTime(FILTER_DEBOUNCE_MS - 100);
    });

    expect(onCommit).toHaveBeenCalledTimes(1);
    expect(onCommit).toHaveBeenCalledWith("1000");

    // Blurring an unchanged value does not re-commit
    fireEvent.blur(input);
    expect(onCommit).toHaveBeenCalledTimes(1);
  });

  it("commits immediately on blur without double-committing after the delay", () => {
    vi.useFakeTimers();
    const onCommit = vi.fn();
    render(
      <DebouncedFilterInput
        id="filter-price-min"
        data-testid="filter-price-min"
        type="number"
        inputMode="decimal"
        value=""
        onCommit={onCommit}
      />
    );

    const input = screen.getByTestId("filter-price-min");
    fireEvent.change(input, { target: { value: "250" } });
    expect(onCommit).not.toHaveBeenCalled();

    fireEvent.blur(input);
    expect(onCommit).toHaveBeenCalledTimes(1);
    expect(onCommit).toHaveBeenCalledWith("250");

    act(() => {
      vi.advanceTimersByTime(FILTER_DEBOUNCE_MS);
    });
    expect(onCommit).toHaveBeenCalledTimes(1);
  });

  it("commits immediately on Enter without re-committing on blur or timer", () => {
    vi.useFakeTimers();
    const onCommit = vi.fn();
    render(
      <DebouncedFilterInput
        id="filter-price-max"
        data-testid="filter-price-max"
        type="number"
        inputMode="decimal"
        value=""
        onCommit={onCommit}
      />
    );

    const input = screen.getByTestId("filter-price-max");
    fireEvent.change(input, { target: { value: "500" } });
    expect(onCommit).not.toHaveBeenCalled();

    fireEvent.keyDown(input, { key: "Enter" });
    expect(onCommit).toHaveBeenCalledTimes(1);
    expect(onCommit).toHaveBeenCalledWith("500");

    fireEvent.blur(input);
    act(() => {
      vi.advanceTimersByTime(FILTER_DEBOUNCE_MS);
    });
    expect(onCommit).toHaveBeenCalledTimes(1);
  });

  it("resets the draft and cancels pending commits when external value is cleared", () => {
    vi.useFakeTimers();
    const onCommit = vi.fn();
    const { rerender } = render(
      <DebouncedFilterInput
        id="filter-price-min"
        data-testid="filter-price-min"
        type="number"
        inputMode="decimal"
        value="100"
        onCommit={onCommit}
      />
    );

    const input = screen.getByTestId("filter-price-min") as HTMLInputElement;
    expect(input.value).toBe("100");

    fireEvent.change(input, { target: { value: "1000" } });
    expect(input.value).toBe("1000");

    rerender(
      <DebouncedFilterInput
        id="filter-price-min"
        data-testid="filter-price-min"
        type="number"
        inputMode="decimal"
        value=""
        onCommit={onCommit}
      />
    );

    expect(input.value).toBe("");

    act(() => {
      vi.advanceTimersByTime(FILTER_DEBOUNCE_MS);
    });
    expect(onCommit).not.toHaveBeenCalled();
  });

  it("clears pending debounce timer on unmount", () => {
    vi.useFakeTimers();
    const onCommit = vi.fn();
    const { unmount } = render(
      <DebouncedFilterInput
        id="filter-price-min"
        data-testid="filter-price-min"
        type="number"
        inputMode="decimal"
        value=""
        onCommit={onCommit}
      />
    );

    fireEvent.change(screen.getByTestId("filter-price-min"), {
      target: { value: "42" },
    });
    unmount();

    act(() => {
      vi.advanceTimersByTime(FILTER_DEBOUNCE_MS);
    });
    expect(onCommit).not.toHaveBeenCalled();
  });

  it("debounces both min and max inputs in ListFilterPanel and resets them on Reset filters", () => {
    vi.useFakeTimers();
    const resetPage = renderFilters([
      { name: "price", type: "number", label: "Price" },
    ]);

    const minInput = screen.getByLabelText("Price minimum") as HTMLInputElement;
    const maxInput = screen.getByLabelText("Price maximum") as HTMLInputElement;

    for (const partial of ["1", "10", "100", "1000"]) {
      fireEvent.change(minInput, { target: { value: partial } });
    }
    fireEvent.change(maxInput, { target: { value: "2000" } });

    expect(screen.getByTestId("active-filters")).toHaveTextContent("{}");
    expect(resetPage).not.toHaveBeenCalled();

    act(() => {
      vi.advanceTimersByTime(FILTER_DEBOUNCE_MS);
    });

    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({
      price__gte: "1000",
      price__lte: "2000",
    });
    expect(resetPage).toHaveBeenCalledTimes(2);

    fireEvent.click(screen.getByTestId("reset-filters"));
    expect(minInput.value).toBe("");
    expect(maxInput.value).toBe("");
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({});
  });

  it("debounces free-text filter input in ListFilterPanel and resets it on Reset filters", () => {
    vi.useFakeTimers();
    const resetPage = renderFilters([
      { name: "sku", type: "String", label: "SKU" },
    ]);

    const skuInput = screen.getByTestId("filter-sku") as HTMLInputElement;

    for (const partial of ["A", "AB", "ABC"]) {
      fireEvent.change(skuInput, { target: { value: partial } });
      act(() => {
        vi.advanceTimersByTime(100);
      });
    }

    expect(screen.getByTestId("active-filters")).toHaveTextContent("{}");
    expect(resetPage).not.toHaveBeenCalled();

    act(() => {
      vi.advanceTimersByTime(FILTER_DEBOUNCE_MS - 100);
    });

    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({
      sku: "ABC",
    });
    expect(resetPage).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByTestId("reset-filters"));
    expect(skuInput.value).toBe("");
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({});
  });
});
