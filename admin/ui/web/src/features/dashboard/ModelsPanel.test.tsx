import React from "react";
import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { ModelsPanel } from "./ModelsPanel";

vi.mock("@tanstack/react-router", () => ({
  Link: ({
    to,
    params,
    children,
    ...rest
  }: {
    to: string;
    params?: Record<string, string>;
    children: React.ReactNode;
    [key: string]: unknown;
  }) => {
    const href = params?.model ? to.replace("$model", params.model) : to;
    return (
      <a href={href} {...rest}>
        {children}
      </a>
    );
  },
}));

describe("ModelsPanel (D-10, D-11)", () => {
  it("D-11: groups models using model.group metadata from backend", () => {
    render(
      <ModelsPanel
        models={[
          {
            name: "products",
            verbose_name: "Product",
            verbose_name_plural: "Products",
            count: 10,
            group: "Catalog",
            permissions: { view: true, add: true, change: true, delete: true },
          } as any,
          {
            name: "orders",
            verbose_name: "Order",
            verbose_name_plural: "Orders",
            count: 5,
            group: "Sales",
            permissions: { view: true, add: true, change: true, delete: true },
          } as any,
        ]}
        search=""
        onSearchChange={vi.fn()}
      />
    );

    expect(screen.getByRole("heading", { level: 3, name: "Catalog" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 3, name: "Sales" })).toBeInTheDocument();
  });

  it("D-10: tolerates null/omitted verbose names, counts, and permissions without crashing", () => {
    render(
      <ModelsPanel
        models={[
          {
            name: "legacy_items",
            verbose_name: undefined as any,
            verbose_name_plural: undefined as any,
            count: undefined as any,
            permissions: undefined as any,
          },
        ]}
        search="legacy"
        onSearchChange={vi.fn()}
      />
    );

    expect(screen.getByText("legacy_items")).toBeInTheDocument();
    expect(screen.getByText("0")).toBeInTheDocument();
  });
});
