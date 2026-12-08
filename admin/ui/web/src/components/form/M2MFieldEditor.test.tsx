import { StrictMode } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { adminAPI } from "../../api/client";
import { M2MFieldEditor } from "./M2MFieldEditor";

describe("M2MFieldEditor", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it("resolves chip labels under React StrictMode without getting stuck as #id", async () => {
    let resolveObj!: (val: Record<string, unknown>) => void;
    const getObjectSpy = vi.spyOn(adminAPI, "getObject").mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveObj = resolve;
        })
    );

    render(
      <StrictMode>
        <M2MFieldEditor
          label="Tags"
          relatedModel="tags"
          value={[7]}
          onChange={vi.fn()}
        />
      </StrictMode>
    );

    expect(screen.getByText("#7")).toBeInTheDocument();
    expect(getObjectSpy).toHaveBeenCalledWith("tags", 7);

    await act(async () => {
      resolveObj({ id: 7, name: "Featured Tag" });
    });

    expect(await screen.findByText("Featured Tag")).toBeInTheDocument();
  });

  it("resolves chip labels when parent re-renders before getObject completes", async () => {
    let resolveObj!: (val: Record<string, unknown>) => void;
    vi.spyOn(adminAPI, "getObject").mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveObj = resolve;
        })
    );

    const onChange = vi.fn();
    const { rerender } = render(
      <M2MFieldEditor
        label="Tags"
        relatedModel="tags"
        value={[7]}
        onChange={onChange}
      />
    );

    // Parent re-renders with a newly allocated value array before getObject resolves
    rerender(
      <M2MFieldEditor
        label="Tags"
        relatedModel="tags"
        value={[7]}
        onChange={onChange}
      />
    );

    await act(async () => {
      resolveObj({ id: 7, name: "Resolved After Rerender" });
    });

    expect(await screen.findByText("Resolved After Rerender")).toBeInTheDocument();
  });

  it("scopes cached labels by relatedModel so switching models with the same ID does not leak labels", async () => {
    let resolveCategory!: (val: Record<string, unknown>) => void;
    vi.spyOn(adminAPI, "getObject").mockImplementation((model: string, id: string | number) => {
      if (model === "tags") return Promise.resolve({ id, name: "Tag Seven" });
      return new Promise((resolve) => {
        resolveCategory = resolve;
      });
    });

    const { rerender } = render(
      <M2MFieldEditor
        label="Items"
        relatedModel="tags"
        value={[7]}
        onChange={vi.fn()}
      />
    );

    expect(await screen.findByText("Tag Seven")).toBeInTheDocument();

    rerender(
      <M2MFieldEditor
        label="Items"
        relatedModel="categories"
        value={[7]}
        onChange={vi.fn()}
      />
    );

    // While categories:7 is still loading, tags:7's label must not leak
    expect(screen.queryByText("Tag Seven")).not.toBeInTheDocument();
    expect(screen.getByText("#7")).toBeInTheDocument();

    await act(async () => {
      resolveCategory({ id: 7, name: "Category Seven" });
    });

    expect(await screen.findByText("Category Seven")).toBeInTheDocument();
  });

  it("deduplicates selected items regardless of string vs number ID type", async () => {
    vi.spyOn(adminAPI, "getObject").mockResolvedValue({ id: 7, name: "Featured" });
    vi.spyOn(adminAPI, "autocomplete").mockResolvedValue({
      results: [{ value: "7", label: "Featured" }],
    });

    const onChange = vi.fn();
    render(
      <M2MFieldEditor
        label="Tags"
        relatedModel="tags"
        value={[7]}
        onChange={onChange}
      />
    );

    expect(await screen.findByText("Featured")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("combobox"));
    const option = await screen.findByRole("option", { name: "Featured" });
    fireEvent.click(option);

    await waitFor(() => {
      expect(onChange).not.toHaveBeenCalled();
    });
  });

  it("retries a chip label lookup that failed once the selection changes", async () => {
    const getObjectSpy = vi
      .spyOn(adminAPI, "getObject")
      .mockRejectedValueOnce(new Error("network"))
      .mockImplementation(async (_model: string, id: string | number) => ({
        id,
        name: `Tag ${id}`,
      }));

    const { rerender } = render(
      <M2MFieldEditor label="Tags" relatedModel="tags" value={[7]} onChange={vi.fn()} />
    );
    await waitFor(() => expect(getObjectSpy).toHaveBeenCalledTimes(1));
    expect(screen.getByText("#7")).toBeInTheDocument();

    rerender(
      <M2MFieldEditor label="Tags" relatedModel="tags" value={[7, 8]} onChange={vi.fn()} />
    );

    expect(await screen.findByText("Tag 7")).toBeInTheDocument();
    expect(await screen.findByText("Tag 8")).toBeInTheDocument();
  });
});
