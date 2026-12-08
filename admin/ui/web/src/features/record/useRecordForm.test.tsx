import * as React from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { act, fireEvent, render, renderHook, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useRecordForm } from "./useRecordForm";
import { InlinePersistError } from "./useInlineRelations";
import type { Metadata } from "../../api/types";

const createMutateAsyncMock = vi.hoisted(() => vi.fn());
const updateMutateAsyncMock = vi.hoisted(() => vi.fn());
const toastMock = vi.hoisted(() => vi.fn());

vi.mock("../../api/hooks/adminHooks", () => ({
  useCreateObject: () => ({ mutateAsync: createMutateAsyncMock, isPending: false }),
  useUpdateObject: () => ({ mutateAsync: updateMutateAsyncMock, isPending: false }),
}));

vi.mock("../../hooks/use-toast", () => ({
  useToast: () => ({ toast: toastMock }),
}));

const testMetadata: Metadata = {
  name: "products",
  verbose_name: "Product",
  verbose_name_plural: "Products",
  fields: [
    { name: "id", label: "ID", type: "Int64", widget: "number", required: true, read_only: true },
    { name: "name", label: "Name", type: "String", widget: "text", required: true, read_only: false },
    { name: "notes", label: "Notes", type: "Text", widget: "textarea", required: false, read_only: false },
    { name: "payload", label: "Payload", type: "JSON", widget: "json", required: false, read_only: false },
    { name: "qty", label: "Quantity", type: "Int64", widget: "number", required: false, read_only: false },
  ],
  permissions: { add: true, change: true, delete: true, view: true },
  actions: [],
  filters: [],
  list_display: ["id", "name"],
  pagination: { page_size: 20, max_page_size: 100 },
};

function makeWrapper() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return ({ children }: { children: React.ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
}

describe("useRecordForm (R4 & R5)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("R4: preserves unsaved user input across background objectData refetches and offers reload", () => {
    const wrapper = makeWrapper();
    const initialObj = { id: 1, name: "Jacket", notes: "Original" };
    const { result, rerender } = renderHook(
      ({ objectData }) =>
        useRecordForm({
          modelName: "products",
          objectId: "1",
          mode: "edit",
          isExisting: true,
          readOnly: false,
          metadata: testMetadata,
          objectData,
          inlineChangeCount: 0,
          resetInlineData: vi.fn(),
          persistInlineRelations: vi.fn().mockResolvedValue(undefined),
          onNavigateList: vi.fn(),
        }),
      { initialProps: { objectData: initialObj }, wrapper }
    );

    act(() => {
      result.current.handleFieldChange("name", "My Unsaved Edit");
    });
    expect(result.current.watchedValues.name).toBe("My Unsaved Edit");

    // Background refetch returns a new reference with updated server field
    rerender({ objectData: { id: 1, name: "Server Name", notes: "Server Notes" } });

    expect(result.current.watchedValues.name).toBe("My Unsaved Edit");
    expect(result.current.serverUpdateAvailable).toBe(true);

    // Reload adopts the latest server copy
    act(() => {
      result.current.reloadFromServer();
    });
    expect(result.current.watchedValues.name).toBe("Server Name");
    expect(result.current.serverUpdateAvailable).toBe(false);
    expect(result.current.isDirty).toBe(false);
  });

  it("R5(a): switches to edit mode via replace when parent POST succeeds but inline persistence fails", async () => {
    const wrapper = makeWrapper();
    const onNavigateEdit = vi.fn();
    const onNavigateList = vi.fn();
    const onBeforeCreateInlineFailRedirect = vi.fn();
    createMutateAsyncMock.mockResolvedValueOnce({ id: 99, name: "Created" });
    const rowErrors = {
      items: {
        "row-2": {
          fieldErrors: { sku: ["SKU is required"] },
          formErrors: [],
          message: "Validation failed",
        },
      },
    };
    const nextInlineData = {
      items: [
        { id: 501, sku: "OK-1", order_id: 99 },
        { sku: "" },
      ],
    };
    const nextInlineRowKeys = { items: ["row-1", "row-2"] };
    const inlineErr = new InlinePersistError(
      "Inline row failed",
      rowErrors,
      nextInlineData,
      nextInlineRowKeys
    );
    const persistInline = vi.fn().mockRejectedValueOnce(inlineErr);

    const { result } = renderHook(
      () =>
        useRecordForm({
          modelName: "products",
          objectId: "",
          mode: "create",
          isExisting: false,
          readOnly: false,
          metadata: testMetadata,
          objectData: undefined,
          inlineChangeCount: 1,
          resetInlineData: vi.fn(),
          persistInlineRelations: persistInline,
          onNavigateList,
          onNavigateEdit,
          onBeforeCreateInlineFailRedirect,
        }),
      { wrapper }
    );

    act(() => {
      result.current.handleFieldChange("name", "Created");
    });

    await act(async () => {
      await result.current.submitForm();
    });

    expect(createMutateAsyncMock).toHaveBeenCalledTimes(1);
    expect(persistInline).toHaveBeenCalledWith(99);
    expect(onBeforeCreateInlineFailRedirect).toHaveBeenCalledWith(99, {
      inlineData: nextInlineData,
      inlineRowKeys: nextInlineRowKeys,
      inlineRowErrors: rowErrors,
      formErrors: ["Inline row failed"],
    });
    expect(onNavigateEdit).toHaveBeenCalledWith(99);
    expect(onNavigateList).not.toHaveBeenCalled();
    // Inline errors must NOT be mapped onto parent fields
    expect(result.current.mergedFieldErrors.sku).toBeUndefined();
    expect(result.current.displayedFormErrors.length).toBeGreaterThan(0);
  });

  it("does not resend saved parent changes when an edit save is retried after inline items failed", async () => {
    const wrapper = makeWrapper();
    updateMutateAsyncMock.mockResolvedValue({ id: 1, name: "Renamed" });
    const persistInline = vi
      .fn()
      .mockRejectedValueOnce(new InlinePersistError("Inline row failed", {}, {}, {}))
      .mockResolvedValueOnce(undefined);
    const onNavigateList = vi.fn();

    const { result } = renderHook(
      () =>
        useRecordForm({
          modelName: "products",
          objectId: "1",
          mode: "edit",
          isExisting: true,
          readOnly: false,
          metadata: testMetadata,
          objectData: { id: 1, name: "Jacket" },
          inlineChangeCount: 1,
          resetInlineData: vi.fn(),
          persistInlineRelations: persistInline,
          onNavigateList,
        }),
      { wrapper }
    );

    act(() => {
      result.current.handleFieldChange("name", "Renamed");
    });
    await act(async () => {
      await result.current.submitForm();
    });
    expect(updateMutateAsyncMock).toHaveBeenCalledTimes(1);
    expect(onNavigateList).not.toHaveBeenCalled();

    await act(async () => {
      await result.current.submitForm();
    });
    expect(updateMutateAsyncMock).toHaveBeenCalledTimes(1);
    expect(persistInline).toHaveBeenCalledTimes(2);
    expect(onNavigateList).toHaveBeenCalledTimes(1);
  });

  it("warns loudly when a create response has no id and inline items could not be saved", async () => {
    const wrapper = makeWrapper();
    createMutateAsyncMock.mockResolvedValueOnce({ name: "No id" });
    const persistInline = vi.fn().mockResolvedValue(undefined);

    const { result } = renderHook(
      () =>
        useRecordForm({
          modelName: "products",
          objectId: "",
          mode: "create",
          isExisting: false,
          readOnly: false,
          metadata: testMetadata,
          objectData: undefined,
          inlineChangeCount: 2,
          resetInlineData: vi.fn(),
          persistInlineRelations: persistInline,
          onNavigateList: vi.fn(),
        }),
      { wrapper }
    );

    act(() => {
      result.current.handleFieldChange("name", "No id");
    });
    await act(async () => {
      await result.current.submitForm();
    });

    expect(persistInline).not.toHaveBeenCalled();
    expect(toastMock).toHaveBeenCalledWith(
      expect.objectContaining({ variant: "destructive" })
    );
    expect(toastMock).not.toHaveBeenCalledWith(
      expect.objectContaining({ title: "Success" })
    );
  });

  it("R5(b): covers parent save + inline persistence with a single isSubmitting state and prevents double submit", async () => {
    const wrapper = makeWrapper();
    let resolveInline!: () => void;
    const inlinePromise = new Promise<void>((res) => {
      resolveInline = res;
    });
    createMutateAsyncMock.mockResolvedValue({ id: 7, name: "Item" });
    const persistInline = vi.fn().mockReturnValue(inlinePromise);

    const { result } = renderHook(
      () =>
        useRecordForm({
          modelName: "products",
          objectId: "",
          mode: "create",
          isExisting: false,
          readOnly: false,
          metadata: testMetadata,
          objectData: undefined,
          inlineChangeCount: 1,
          resetInlineData: vi.fn(),
          persistInlineRelations: persistInline,
          onNavigateList: vi.fn(),
        }),
      { wrapper }
    );

    act(() => {
      result.current.handleFieldChange("name", "Item");
    });

    let firstSubmit!: Promise<void>;
    act(() => {
      firstSubmit = result.current.submitForm();
    });

    await waitFor(() => {
      expect(persistInline).toHaveBeenCalledWith(7);
      expect(result.current.isSubmitting).toBe(true);
    });

    // Attempting a second submit while inline persistence is still running is ignored
    await act(async () => {
      await result.current.submitForm();
    });
    expect(createMutateAsyncMock).toHaveBeenCalledTimes(1);

    await act(async () => {
      resolveInline();
      await firstSubmit;
    });
    expect(result.current.isSubmitting).toBe(false);
  });

  it("R5(d): shows form-level error banner when save fails without field details and focuses first invalid field on validation error", async () => {
    const wrapper = makeWrapper();
    updateMutateAsyncMock.mockRejectedValueOnce({
      response: {
        status: 409,
        data: { code: "conflict", message: "Order is locked for editing" },
      },
    });

    function Harness() {
      const rf = useRecordForm({
        modelName: "products",
        objectId: "1",
        mode: "edit",
        isExisting: true,
        readOnly: false,
        metadata: testMetadata,
        objectData: { id: 1, name: "Jacket", notes: "" },
        inlineChangeCount: 0,
        resetInlineData: vi.fn(),
        persistInlineRelations: vi.fn().mockResolvedValue(undefined),
        onNavigateList: vi.fn(),
      });
      return (
        <form ref={rf.formRef} onSubmit={rf.submitForm}>
          {rf.displayedFormErrors.length > 0 && (
            <div role="alert" data-testid="banner">
              {rf.displayedFormErrors.join(" | ")}
            </div>
          )}
          <input
            id="name"
            value={rf.watchedValues.name ?? ""}
            onChange={(e) => rf.handleFieldChange("name", e.target.value)}
          />
          <button type="submit">Save</button>
        </form>
      );
    }

    render(<Harness />, { wrapper });
    const input = document.getElementById("name") as HTMLInputElement;
    const scrollSpy = vi.fn();
    input.scrollIntoView = scrollSpy;

    fireEvent.change(input, { target: { value: "Changed" } });
    fireEvent.click(screen.getByRole("button", { name: "Save" }));

    await waitFor(() => {
      expect(screen.getByTestId("banner")).toHaveTextContent(
        "Order is locked for editing"
      );
    });

    // Now test validation error focuses & scrolls first invalid field
    updateMutateAsyncMock.mockRejectedValueOnce({
      response: {
        status: 400,
        data: {
          error: {
            code: "validation_error",
            message: "Validation failed",
            details: { name: ["Name is invalid"] },
          },
        },
      },
    });
    input.blur();
    fireEvent.click(screen.getByRole("button", { name: "Save" }));

    await waitFor(() => {
      expect(document.activeElement).toBe(input);
      expect(scrollSpy).toHaveBeenCalled();
    });
  });

  it("R5(e): clearing a field back to its initial empty value is not dirty in create or edit mode", () => {
    const wrapper = makeWrapper();
    const { result } = renderHook(
      () =>
        useRecordForm({
          modelName: "products",
          objectId: "",
          mode: "create",
          isExisting: false,
          readOnly: false,
          metadata: testMetadata,
          objectData: undefined,
          inlineChangeCount: 0,
          resetInlineData: vi.fn(),
          persistInlineRelations: vi.fn().mockResolvedValue(undefined),
          onNavigateList: vi.fn(),
        }),
      { wrapper }
    );

    act(() => {
      result.current.handleFieldChange("notes", "hello");
    });
    expect(result.current.isDirty).toBe(true);

    act(() => {
      result.current.handleFieldChange("notes", "");
    });
    expect(result.current.isDirty).toBe(false);
    expect(result.current.dirtyCount).toBe(0);
  });
});
