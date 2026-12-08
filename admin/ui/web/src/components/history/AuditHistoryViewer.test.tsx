import { describe, expect, it } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { AuditHistoryViewer, parseChangeStats } from "./AuditHistoryViewer";

describe("AuditHistoryViewer (R11)", () => {
  it("matches create/update aliases in action filters and shows Clear filters whenever any filter is active", () => {
    render(
      <AuditHistoryViewer
        entries={[
          {
            id: 1,
            action: "create",
            user_name: "Ada",
            timestamp: "2026-11-29T10:00:00Z",
            change_stats: JSON.stringify({ title: "Hello" }),
          },
          {
            id: 2,
            action: "update",
            user_name: "Grace",
            timestamp: "2026-11-29T11:00:00Z",
            change_stats: JSON.stringify({ status: { old: "draft", new: "live" } }),
          },
        ]}
      />
    );

    fireEvent.click(screen.getByRole("button", { name: "Created" }));
    expect(screen.getByText("Ada")).toBeInTheDocument();
    expect(screen.queryByText("Grace")).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Updated" }));
    expect(screen.getByText("Grace")).toBeInTheDocument();
    expect(screen.queryByText("Ada")).not.toBeInTheDocument();

    // Selecting Deleted yields empty results and MUST still show Clear filters
    fireEvent.click(screen.getByRole("button", { name: "Deleted" }));
    expect(screen.getByText(/No matching history entries/i)).toBeInTheDocument();
    const clearButtons = screen.getAllByRole("button", { name: /Clear filters/i });
    expect(clearButtons.length).toBeGreaterThan(0);

    fireEvent.click(clearButtons[0]);
    expect(screen.getByText("Ada")).toBeInTheDocument();
    expect(screen.getByText("Grace")).toBeInTheDocument();
  });

  it("renders object diffs as JSON, empty values as EmptyValue, and allows expanding long values", () => {
    const longText = "A".repeat(160);
    const parsed = parseChangeStats(
      JSON.stringify({
        config: { old: { enabled: false }, new: { enabled: true } },
        notes: { old: null, new: longText },
      })
    );
    expect(parsed[0]).toEqual({
      field: "config",
      oldValue: '{"enabled":false}',
      newValue: '{"enabled":true}',
    });
    expect(parsed[1].oldValue).toBeUndefined();

    const { container } = render(
      <AuditHistoryViewer
        entries={[
          {
            id: 1,
            action: "update",
            user_name: "Ada",
            timestamp: "2026-11-29T10:00:00Z",
            change_stats: JSON.stringify({
              config: { old: { enabled: false }, new: { enabled: true } },
              notes: { old: null, new: longText },
            }),
          },
        ]}
      />
    );

    expect(screen.getByText('{"enabled":false}')).toBeInTheDocument();
    expect(screen.getByText('{"enabled":true}')).toBeInTheDocument();
    expect(screen.queryByText("[object Object]")).not.toBeInTheDocument();
    expect(screen.queryByText("null")).not.toBeInTheDocument();
    expect(screen.getByText("—")).toBeInTheDocument();

    // Expandable long value control
    const expandBtn = screen.getByRole("button", { name: /Show full/i });
    expect(expandBtn).toHaveAttribute("aria-expanded", "false");
    fireEvent.click(expandBtn);
    expect(expandBtn).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByText(longText)).toBeInTheDocument();

    // Design spec: no rounded-xl, backdrop-blur, or shadow on cards
    expect(container.innerHTML).not.toMatch(/rounded-xl|backdrop-blur|shadow-sm|shadow-md/);
  });
});
