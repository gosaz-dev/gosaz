import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { RecordHeader } from "./RecordHeader";
import { RecordDetailValue } from "./RecordDetailValue";
import { adminAPI } from "../../api/client";
import type { Metadata } from "../../api/types";

vi.mock("@tanstack/react-router", () => ({
  Link: ({ children, to, params }: any) => (
    <a href={`${to}:${JSON.stringify(params)}`}>{children}</a>
  ),
}));

const meta: Metadata = {
  name: "products",
  verbose_name: "Product",
  verbose_name_plural: "Products",
  fields: [],
  permissions: { add: true, change: true, delete: true, view: true },
  actions: [
    { name: "publish", label: "Publish" },
    { name: "export_pdf", label: "Export PDF", permissions: ["view"] },
    { name: "purge", label: "Purge", dangerous: true, permissions: ["delete"] },
  ],
  filters: [],
  list_display: ["id"],
  pagination: { page_size: 20, max_page_size: 100 },
};

describe("RecordHeader (R7 & R8)", () => {
  it("R8: copyId only reports success when navigator.clipboard.writeText resolves", async () => {
    // Missing clipboard API -> must NOT report copied
    Object.defineProperty(navigator, "clipboard", {
      value: undefined,
      configurable: true,
    });
    const { container, rerender } = render(
      <RecordHeader
        metadata={meta}
        mode="edit"
        objectId="42"
        title="Jacket"
        readOnly={false}
        statusInfo={null}
        actions={meta.actions}
        actionPending={false}
        onBack={vi.fn()}
        onExecuteAction={vi.fn()}
        onRequestDelete={vi.fn()}
      />
    );
    fireEvent.click(screen.getByRole("button", { name: "Copy record ID" }));
    expect(container.querySelector(".text-success")).toBeNull();

    // Rejecting writeText -> must NOT report copied
    const rejectMock = vi.fn().mockRejectedValueOnce(new Error("denied"));
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText: rejectMock },
      configurable: true,
    });
    fireEvent.click(screen.getByRole("button", { name: "Copy record ID" }));
    await waitFor(() => expect(rejectMock).toHaveBeenCalledWith("42"));
    expect(container.querySelector(".text-success")).toBeNull();

    // Resolving writeText -> reports copied
    const resolveMock = vi.fn().mockResolvedValueOnce(undefined);
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText: resolveMock },
      configurable: true,
    });
    rerender(
      <RecordHeader
        metadata={meta}
        mode="edit"
        objectId="42"
        title="Jacket"
        readOnly={false}
        statusInfo={null}
        actions={meta.actions}
        actionPending={false}
        onBack={vi.fn()}
        onExecuteAction={vi.fn()}
        onRequestDelete={vi.fn()}
      />
    );
    fireEvent.click(screen.getByRole("button", { name: "Copy record ID" }));
    await waitFor(() => {
      expect(container.querySelector(".text-success")).not.toBeNull();
    });
  });

  it("R7: hides mutating actions when permissions.change is false and hides delete without permissions.delete", () => {
    const readOnlyMeta: Metadata = {
      ...meta,
      permissions: { add: false, change: false, delete: false, view: true },
    };
    const { rerender } = render(
      <RecordHeader
        metadata={readOnlyMeta}
        mode="detail"
        objectId="42"
        title="Jacket"
        readOnly={true}
        statusInfo={null}
        actions={[{ name: "publish", label: "Publish" }]}
        actionPending={false}
        onBack={vi.fn()}
        onExecuteAction={vi.fn()}
        onRequestDelete={vi.fn()}
      />
    );
    // No permitted actions -> Actions menu trigger is hidden
    expect(screen.queryByTestId("record-actions-trigger")).not.toBeInTheDocument();
    expect(screen.queryByTestId("delete-record")).not.toBeInTheDocument();

    // View-only action IS still visible
    rerender(
      <RecordHeader
        metadata={readOnlyMeta}
        mode="detail"
        objectId="42"
        title="Jacket"
        readOnly={true}
        statusInfo={null}
        actions={meta.actions}
        actionPending={false}
        onBack={vi.fn()}
        onExecuteAction={vi.fn()}
        onRequestDelete={vi.fn()}
      />
    );
    expect(screen.getByTestId("record-actions-trigger")).toBeInTheDocument();
  });

  it("R8: shows pending state on Delete button while deleting", () => {
    render(
      <RecordHeader
        metadata={meta}
        mode="edit"
        objectId="42"
        title="Jacket"
        readOnly={false}
        statusInfo={null}
        actions={meta.actions}
        actionPending={false}
        deletePending={true}
        onBack={vi.fn()}
        onExecuteAction={vi.fn()}
        onRequestDelete={vi.fn()}
      />
    );
    const deleteBtn = screen.getByTestId("delete-record");
    expect(deleteBtn).toBeDisabled();
    expect(deleteBtn).toHaveTextContent(/Deleting/i);
  });
});

describe("RecordDetailValue (R10)", () => {
  it("renders mono tabular numbers, EmptyValue for empty/zero-time, formatted dates, FK link with label, JSON pre block, and preserved-linebreak text", async () => {
    const getObjectSpy = vi
      .spyOn(adminAPI, "getObject")
      .mockResolvedValue({ id: 5, name: "Acme Corp" });
    try {
      const { container } = render(
        <div>
          <RecordDetailValue
            field={{ name: "amount", label: "Amount", type: "Int64", widget: "number", required: false, read_only: false }}
            value={1250}
          />
          <RecordDetailValue
            field={{ name: "dob", label: "DOB", type: "Date", widget: "date", required: false, read_only: false }}
            value="0001-01-01T00:00:00Z"
          />
          <RecordDetailValue
            field={{ name: "created_date", label: "Date", type: "Date", widget: "date", required: false, read_only: false }}
            value="2026-09-19T00:00:00Z"
          />
          <RecordDetailValue
            field={{ name: "customer_id", label: "Customer", type: "foreign_key", widget: "autocomplete", required: false, read_only: false, related_model: "customers" }}
            value={5}
          />
          <RecordDetailValue
            field={{ name: "meta", label: "Meta", type: "JSON", widget: "json", required: false, read_only: false }}
            value={{ a: 1 }}
          />
          <RecordDetailValue
            field={{ name: "notes", label: "Notes", type: "Text", widget: "textarea", required: false, read_only: false }}
            value={"Line 1\nLine 2"}
          />
        </div>
      );

      expect(screen.getByText("1250")).toHaveClass("font-mono", "tabular-nums");
      expect(screen.getByText("—")).toBeInTheDocument();
      expect(screen.getByText(/Sep 19, 2026/)).toBeInTheDocument();
      expect(await screen.findByRole("link", { name: /Acme Corp/ })).toBeInTheDocument();
      const pre = container.querySelector("pre");
      expect(pre).not.toBeNull();
      expect(pre).toHaveTextContent('"a": 1');
      expect(pre).toHaveClass("max-h-64");
      const notesEl = screen.getByText(/Line 1/);
      expect(notesEl).toHaveClass("whitespace-pre-wrap");
    } finally {
      getObjectSpy.mockRestore();
    }
  });

  it("renders empty and non-empty JSON strings via formatJsonDraft while keeping non-JSON empty strings as EmptyValue", () => {
    const jsonField = {
      name: "payload",
      label: "Payload",
      type: "JSON",
      widget: "json",
      required: false,
      read_only: false,
    };
    const textField = {
      name: "title",
      label: "Title",
      type: "String",
      widget: "text",
      required: false,
      read_only: false,
    };

    const { container: emptyJsonContainer } = render(
      <RecordDetailValue field={jsonField} value="" />
    );
    expect(emptyJsonContainer.querySelector("pre")?.textContent).toBe('""');

    const { container: stringJsonContainer } = render(
      <RecordDetailValue field={jsonField} value="hello" />
    );
    expect(stringJsonContainer.querySelector("pre")?.textContent).toBe('"hello"');

    const { container: nullJsonContainer } = render(
      <RecordDetailValue field={jsonField} value={null} />
    );
    expect(nullJsonContainer.querySelector("pre")).toBeNull();
    expect(nullJsonContainer.textContent).toBe("—");

    const { container: undefJsonContainer } = render(
      <RecordDetailValue field={jsonField} value={undefined} />
    );
    expect(undefJsonContainer.querySelector("pre")).toBeNull();
    expect(undefJsonContainer.textContent).toBe("—");

    const { container: emptyTextContainer } = render(
      <RecordDetailValue field={textField} value="" />
    );
    expect(emptyTextContainer.textContent).toBe("—");
  });
});
