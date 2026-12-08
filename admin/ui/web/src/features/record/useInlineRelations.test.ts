import * as React from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { act, renderHook, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { InlinePersistError, useInlineRelations } from "./useInlineRelations";
import { adminKeys } from "../../api/hooks/adminHooks";
import type { Metadata } from "../../api/types";

const listObjectsMock = vi.hoisted(() => vi.fn());
const getModelMetadataMock = vi.hoisted(() => vi.fn());
const createObjectMock = vi.hoisted(() => vi.fn());
const updateObjectMock = vi.hoisted(() => vi.fn());
const deleteObjectMock = vi.hoisted(() => vi.fn());

vi.mock("../../api/client", () => ({
  adminAPI: {
    listObjects: (...args: any[]) => listObjectsMock(...args),
    getModelMetadata: (...args: any[]) => getModelMetadataMock(...args),
    createObject: (...args: any[]) => createObjectMock(...args),
    updateObject: (...args: any[]) => updateObjectMock(...args),
    deleteObject: (...args: any[]) => deleteObjectMock(...args),
  },
}));

const orderMetadata: Metadata = {
  name: "orders",
  verbose_name: "Order",
  verbose_name_plural: "Orders",
  fields: [{ name: "id", label: "ID", type: "int64", widget: "number", required: true, read_only: true }],
  relations: [
    {
      name: "items",
      label: "Items",
      type: "OneToMany",
      related_model: "order_items",
      related_field: "order_id",
      inline: { related_model: "order_items", related_field: "order_id" },
    },
  ],
  permissions: { add: true, change: true, delete: true, view: true },
  actions: [],
  filters: [],
  list_display: ["id"],
  pagination: { page_size: 20, max_page_size: 100 },
};

describe("useInlineRelations", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    getModelMetadataMock.mockResolvedValue({
      name: "order_items",
      verbose_name: "Order Item",
      verbose_name_plural: "Order Items",
      fields: [{ name: "sku", label: "SKU", type: "string", widget: "text", required: true, read_only: false }],
      permissions: { add: true, change: true, delete: true, view: true },
      actions: [],
      filters: [],
      list_display: ["sku"],
      pagination: { page_size: 20, max_page_size: 100 },
    });
    updateObjectMock.mockResolvedValue({});
    createObjectMock.mockResolvedValue({});
    deleteObjectMock.mockResolvedValue(undefined);
  });

  it("resets inlineOriginalRef across objectId navigation and invalidates relatedModel queries on persist", async () => {
    listObjectsMock.mockImplementation((_model: string, params: Record<string, any>) => {
      if (params.order_id === "1") {
        return Promise.resolve({ results: [{ id: 101, sku: "ITEM-1", order_id: "1" }] });
      }
      if (params.order_id === "2") {
        return Promise.resolve({ results: [{ id: 202, sku: "ITEM-2", order_id: "2" }] });
      }
      return Promise.resolve({ results: [] });
    });

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");
    const wrapper = ({ children }: { children: React.ReactNode }) =>
      React.createElement(QueryClientProvider, { client: queryClient }, children);

    const { result, rerender } = renderHook(
      ({ objectId }: { objectId: string }) =>
        useInlineRelations({
          modelName: "orders",
          metadata: orderMetadata,
          objectId,
          isExisting: true,
          readOnly: false,
        }),
      { initialProps: { objectId: "1" }, wrapper }
    );

    await waitFor(() => {
      expect(result.current.inlineData.items).toEqual([
        { id: 101, sku: "ITEM-1", order_id: "1" },
      ]);
    });

    rerender({ objectId: "2" });

    await waitFor(() => {
      expect(result.current.inlineData.items).toEqual([
        { id: 202, sku: "ITEM-2", order_id: "2" },
      ]);
    });
    expect(result.current.inlineOriginalData.items).toEqual([
      { id: 202, sku: "ITEM-2", order_id: "2" },
    ]);

    act(() => {
      result.current.updateInlineRow("items", 0, "sku", "ITEM-2-UPDATED");
    });

    await act(async () => {
      await result.current.persistInlineRelations("2");
    });

    expect(updateObjectMock).toHaveBeenCalledTimes(1);
    expect(updateObjectMock).toHaveBeenCalledWith("order_items", 202, {
      sku: "ITEM-2-UPDATED",
      order_id: "2",
    });
    expect(invalidateSpy).toHaveBeenCalledWith({
      queryKey: adminKeys.model("order_items"),
    });
  });

  it("R6(a): requests page_size 100 and reports total count when truncated", async () => {
    listObjectsMock.mockResolvedValueOnce({
      count: 145,
      page: 1,
      page_size: 100,
      total_pages: 2,
      results: [{ id: 1, sku: "A", order_id: "1" }],
    });

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    const wrapper = ({ children }: { children: React.ReactNode }) =>
      React.createElement(QueryClientProvider, { client: queryClient }, children);

    const { result } = renderHook(
      () =>
        useInlineRelations({
          modelName: "orders",
          metadata: orderMetadata,
          objectId: "1",
          isExisting: true,
          readOnly: false,
        }),
      { wrapper }
    );

    await waitFor(() => {
      expect(result.current.inlineData.items).toHaveLength(1);
    });
    expect(listObjectsMock).toHaveBeenCalledWith("order_items", {
      order_id: "1",
      page_size: 100,
    });
    expect(result.current.inlineTotalCounts.items).toBe(145);
  });

  it("R5(c): only PATCHes changed rows, strips read_only fields, keeps created IDs on partial failure, and records inline row errors", async () => {
    getModelMetadataMock.mockResolvedValue({
      name: "order_items",
      verbose_name: "Order Item",
      verbose_name_plural: "Order Items",
      fields: [
        { name: "id", label: "ID", type: "Int64", widget: "number", required: true, read_only: true },
        { name: "sku", label: "SKU", type: "String", widget: "text", required: true, read_only: false },
        { name: "created_at", label: "Created At", type: "DateTime", widget: "datetime", required: false, read_only: true },
      ],
      permissions: { add: true, change: true, delete: true, view: true },
      actions: [],
      filters: [],
      list_display: ["sku"],
      pagination: { page_size: 20, max_page_size: 100 },
    });

    listObjectsMock.mockResolvedValueOnce({
      count: 2,
      results: [
        { id: 10, sku: "UNCHANGED", created_at: "2026-01-01T00:00:00Z", order_id: "1" },
        { id: 11, sku: "OLD", created_at: "2026-01-01T00:00:00Z", order_id: "1" },
      ],
    });

    createObjectMock
      .mockResolvedValueOnce({ id: 501, sku: "NEW-OK", order_id: "1" })
      .mockRejectedValueOnce({
        response: {
          status: 400,
          data: {
            error: {
              code: "validation_error",
              message: "Invalid item",
              details: { sku: ["SKU already exists"] },
            },
          },
        },
      });

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    const wrapper = ({ children }: { children: React.ReactNode }) =>
      React.createElement(QueryClientProvider, { client: queryClient }, children);

    const { result } = renderHook(
      () =>
        useInlineRelations({
          modelName: "orders",
          metadata: orderMetadata,
          objectId: "1",
          isExisting: true,
          readOnly: false,
        }),
      { wrapper }
    );

    await waitFor(() => {
      expect(result.current.inlineData.items).toHaveLength(2);
      expect(result.current.inlineMetadataQueries[0]?.data).toBeDefined();
    });

    act(() => {
      // Edit row 1 only (leave row 0 untouched)
      result.current.updateInlineRow("items", 1, "sku", "EDITED");
      // Add two new rows: first succeeds, second fails 400
      result.current.addInlineRow("items");
      result.current.addInlineRow("items");
    });
    act(() => {
      result.current.updateInlineRow("items", 2, "sku", "NEW-OK");
      result.current.updateInlineRow("items", 3, "sku", "NEW-BAD");
    });

    let caughtError: unknown;
    await act(async () => {
      try {
        await result.current.persistInlineRelations("1");
      } catch (err) {
        caughtError = err;
      }
    });

    expect(caughtError).toBeInstanceOf(InlinePersistError);
    // Unchanged row 10 must NOT be PATCHed; row 11 PATCH must omit read_only created_at
    expect(updateObjectMock).toHaveBeenCalledTimes(1);
    expect(updateObjectMock).toHaveBeenCalledWith("order_items", 11, {
      sku: "EDITED",
      order_id: "1",
    });
    // Row 2 succeeded before row 3 failed -> keeps its created id 501
    expect(result.current.inlineData.items[2]?.id).toBe(501);
    // Row 3 error is stored on that inline row
    const badRowKey = result.current.inlineRowKeys.items[3];
    expect(result.current.inlineRowErrors.items?.[badRowKey]?.fieldErrors?.sku).toEqual([
      "SKU already exists",
    ]);
    // InlinePersistError carries fresh inlineData & inlineRowKeys snapshots alongside rowErrors
    const persistErr = caughtError as InlinePersistError;
    expect(persistErr.inlineData.items?.[2]?.id).toBe(501);
    expect(persistErr.inlineRowKeys.items?.[3]).toBe(badRowKey);
    expect(persistErr.rowErrors.items?.[badRowKey]?.fieldErrors?.sku).toEqual([
      "SKU already exists",
    ]);
  });
});
