import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { ListFilterPanel } from "./ListFilterPanel";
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
    fireEvent.change(screen.getByLabelText("Price minimum"), { target: { value: "10" } });
    fireEvent.change(screen.getByLabelText("Price maximum"), { target: { value: "50" } });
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
    fireEvent.change(screen.getByLabelText("Price minimum"), { target: { value: "10" } });
    fireEvent.change(screen.getByLabelText("Price maximum"), { target: { value: "50" } });
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({
      price__gte: "10",
      price__lte: "50",
    });
    fireEvent.change(screen.getByLabelText("Price minimum"), { target: { value: "" } });
    fireEvent.change(screen.getByLabelText("Price maximum"), { target: { value: "" } });
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({});

    // Text (PascalCase "String") -> type then clear
    fireEvent.change(screen.getByTestId("filter-sku"), { target: { value: "ABC" } });
    expect(JSON.parse(screen.getByTestId("active-filters").textContent!)).toEqual({ sku: "ABC" });
    fireEvent.change(screen.getByTestId("filter-sku"), { target: { value: "" } });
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
