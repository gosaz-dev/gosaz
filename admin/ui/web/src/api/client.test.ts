import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AxiosError } from "axios";
import { AdminAPIClient } from "./client";

describe("AdminAPIClient URL path encoding", () => {
  let client: AdminAPIClient;

  beforeEach(() => {
    client = new AdminAPIClient("/admin/api");
  });

  it("encodes path segments in getObject", async () => {
    const getSpy = vi
      .spyOn(
        (
          client as unknown as {
            client: { get: (...args: unknown[]) => Promise<unknown> };
          }
        ).client,
        "get"
      )
      .mockResolvedValue({ data: { id: "a/../b" } });

    await client.getObject("products", "a/../b");

    expect(getSpy).toHaveBeenCalledWith("/products/a%2F..%2Fb");
  });

  it("encodes model and action segments across client methods", async () => {
    const axiosClient = (
      client as unknown as {
        client: {
          get: (...args: unknown[]) => Promise<unknown>;
          post: (...args: unknown[]) => Promise<unknown>;
          delete: (...args: unknown[]) => Promise<unknown>;
        };
      }
    ).client;

    const getSpy = vi.spyOn(axiosClient, "get").mockResolvedValue({ data: {} });
    const postSpy = vi.spyOn(axiosClient, "post").mockResolvedValue({ data: {} });
    const deleteSpy = vi
      .spyOn(axiosClient, "delete")
      .mockResolvedValue({ status: 204, data: "" });

    await client.getModelMetadata("a/b");
    expect(getSpy).toHaveBeenCalledWith("/meta/a%2Fb");

    await client.executeAction("products", "../danger", { ids: [1] });
    expect(postSpy).toHaveBeenCalledWith("/products/action/..%2Fdanger", {
      ids: [1],
    });

    await client.deleteSavedView("products", "v/1");
    expect(deleteSpy).toHaveBeenCalledWith("/saved-views/products/v%2F1");

    expect(client.getExportURL("a/b", "csv")).toBe(
      "/admin/api/a%2Fb/export?format=csv"
    );
    expect(client.getObjectURL("products", "a/../b")).toBe(
      "/admin/api/products/a%2F..%2Fb"
    );
  });

  it("rejects empty or dot-only segments", async () => {
    await expect(client.getObject("products", "..")).rejects.toThrowError(
      "invalid path segment"
    );
    await expect(client.getModelMetadata(".")).rejects.toThrowError(
      "invalid path segment"
    );
    await expect(client.listObjects("")).rejects.toThrowError(
      "invalid path segment"
    );
  });
});

describe("AdminAPIClient 401 auth redirect handling", () => {
  const originalLocation = window.location;
  let originalHeadHtml: string;
  let hrefSetter: ReturnType<typeof vi.fn>;

  function mockLocation(pathname: string, search = "") {
    hrefSetter = vi.fn();
    Object.defineProperty(window, "location", {
      configurable: true,
      value: {
        pathname,
        search,
        get href() {
          return `${pathname}${search}`;
        },
        set href(val: string) {
          hrefSetter(val);
        },
      },
    });
  }

  function setAdminPrefixMeta(prefix: string) {
    document.head.innerHTML = "";
    const meta = document.createElement("meta");
    meta.name = "gosaz-admin-prefix";
    meta.content = prefix;
    document.head.appendChild(meta);
  }

  beforeEach(() => {
    originalHeadHtml = document.head.innerHTML;
    localStorage.clear();
    localStorage.setItem("admin_token", "expired-tok");
  });

  afterEach(() => {
    document.head.innerHTML = originalHeadHtml;
    Object.defineProperty(window, "location", {
      configurable: true,
      value: originalLocation,
    });
    vi.restoreAllMocks();
  });

  it("redirects with return path preserving custom mount prefix and query string on axios 401", async () => {
    setAdminPrefixMeta("/ops/admin");
    mockLocation("/ops/admin/currencies", "?page=1");

    const client = new AdminAPIClient("/ops/admin/api");
    const axiosInstance = (client as any).client;
    const rejectedHandler = axiosInstance.interceptors.response.handlers[0].rejected;

    const err = {
      response: { status: 401 },
      config: { url: "/currencies" },
    } as AxiosError;

    await expect(rejectedHandler(err)).rejects.toBe(err);
    expect(localStorage.getItem("admin_token")).toBeNull();
    expect(hrefSetter).toHaveBeenCalledTimes(1);
    expect(hrefSetter).toHaveBeenCalledWith(
      "/ops/admin/login?redirect=%2Fcurrencies%3Fpage%3D1"
    );
  });

  it("redirects only once when multiple concurrent requests return 401", async () => {
    setAdminPrefixMeta("/ops/admin");
    mockLocation("/ops/admin/currencies", "?page=1");

    const client = new AdminAPIClient("/ops/admin/api");
    const axiosInstance = (client as any).client;
    const rejectedHandler = axiosInstance.interceptors.response.handlers[0].rejected;

    const err1 = { response: { status: 401 }, config: { url: "/config" } } as AxiosError;
    const err2 = { response: { status: 401 }, config: { url: "/meta" } } as AxiosError;

    await expect(rejectedHandler(err1)).rejects.toBe(err1);
    await expect(rejectedHandler(err2)).rejects.toBe(err2);

    expect(hrefSetter).toHaveBeenCalledTimes(1);
  });

  it("does not redirect when 401 comes from /login or when already on login route", async () => {
    setAdminPrefixMeta("/ops/admin");
    mockLocation("/ops/admin/currencies", "?page=1");

    const client = new AdminAPIClient("/ops/admin/api");
    const axiosInstance = (client as any).client;
    const rejectedHandler = axiosInstance.interceptors.response.handlers[0].rejected;

    const loginErr = { response: { status: 401 }, config: { url: "/login" } } as AxiosError;
    await expect(rejectedHandler(loginErr)).rejects.toBe(loginErr);
    expect(hrefSetter).not.toHaveBeenCalled();

    mockLocation("/ops/admin/login", "");
    const otherErr = { response: { status: 401 }, config: { url: "/config" } } as AxiosError;
    await expect(rejectedHandler(otherErr)).rejects.toBe(otherErr);
    expect(hrefSetter).not.toHaveBeenCalled();
  });

  it("does not redirect with a return path when a 401 arrives during logout", async () => {
    setAdminPrefixMeta("/ops/admin");
    mockLocation("/ops/admin/orders/42", "");

    const client = new AdminAPIClient("/ops/admin/api");
    const axiosInstance = (client as any).client;
    const rejectedHandler = axiosInstance.interceptors.response.handlers[0].rejected;
    const logoutErr = { response: { status: 401 }, config: { url: "/logout" } } as AxiosError;
    vi.spyOn(axiosInstance, "post").mockImplementation(async () => {
      // A refetch racing the logout also gets a 401 once the token is gone.
      const refetchErr = { response: { status: 401 }, config: { url: "/meta" } } as AxiosError;
      await expect(rejectedHandler(refetchErr)).rejects.toBe(refetchErr);
      return rejectedHandler(logoutErr);
    });

    await expect(client.logout()).rejects.toBe(logoutErr);
    const lateErr = { response: { status: 401 }, config: { url: "/config" } } as AxiosError;
    await expect(rejectedHandler(lateErr)).rejects.toBe(lateErr);

    expect(hrefSetter).not.toHaveBeenCalled();
    expect(localStorage.getItem("admin_token")).toBeNull();
  });

  it("clears token and redirects with return path when downloadExport receives 401", async () => {
    setAdminPrefixMeta("/ops/admin");
    mockLocation("/ops/admin/currencies", "?page=2");

    vi.spyOn(globalThis, "fetch").mockResolvedValueOnce(
      new Response(JSON.stringify({ error: { message: "Unauthorized" } }), {
        status: 401,
        headers: { "Content-Type": "application/json" },
      })
    );

    const client = new AdminAPIClient("/ops/admin/api");
    await expect(client.downloadExport("currencies", "csv")).rejects.toThrow(
      "Unauthorized"
    );

    expect(localStorage.getItem("admin_token")).toBeNull();
    expect(hrefSetter).toHaveBeenCalledTimes(1);
    expect(hrefSetter).toHaveBeenCalledWith(
      "/ops/admin/login?redirect=%2Fcurrencies%3Fpage%3D2"
    );
  });
});
