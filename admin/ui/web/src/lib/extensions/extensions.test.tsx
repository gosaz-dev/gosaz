import React from "react";
import { describe, expect, it, vi, beforeEach, afterEach } from "vitest";
import { fireEvent, render, screen, act } from "@testing-library/react";
import {
  GosazAdmin,
  getRegisteredPages,
  clearRegisteredPages,
  getFieldEditor,
  clearRegisteredFieldEditors,
  getActionForm,
  clearRegisteredActionForms,
} from "./api";
import {
  EXTENSION_SETUP_TIMEOUT_MS,
  loadExtensions,
  getExtensionFailures,
  clearExtensionFailures,
} from "./loader";
import { ExtensionBoundary } from "./ExtensionBoundary";
import { ExtensionErrorBanner } from "./ExtensionErrorBanner";
import { widgetRegistry } from "../widgets";
import ExtensionPageRoute from "../../pages/ExtensionPageRoute";

// Mock router hooks for testing ExtensionPageRoute
const mockLocation = vi.hoisted(() => ({ pathname: "/ext/demo-ext/overview" }));
const mockParams = vi.hoisted(() => ({ _splat: "demo-ext/overview" }));

vi.mock("@tanstack/react-router", () => ({
  useLocation: () => mockLocation,
  useParams: () => mockParams,
  useNavigate: () => vi.fn(),
  Link: ({ children, to }: any) => <a href={to}>{children}</a>,
  createFileRoute: () => (config: any) => config,
}));

vi.mock("../../api/hooks/adminHooks", () => ({
  useModels: () => ({ data: { models: [] }, isLoading: false }),
  useConfig: () => ({ data: { plugins: [] }, isLoading: false }),
  useLogout: () => ({ mutate: vi.fn(), isPending: false }),
}));

describe("Admin UI Extensions", () => {
  beforeEach(() => {
    clearRegisteredPages();
    clearRegisteredFieldEditors();
    clearRegisteredActionForms();
    clearExtensionFailures();
    vi.clearAllMocks();
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  describe("Registration API (window.GosazAdmin)", () => {
    it("api frozen and registerWidget reaches widgetRegistry", () => {
      // 1. GosazAdmin is exposed on window and is frozen
      expect(window.GosazAdmin).toBeDefined();
      expect(window.GosazAdmin).toBe(GosazAdmin);
      expect(Object.isFrozen(window.GosazAdmin)).toBe(true);
      expect(GosazAdmin.version).toBe(1);
      expect(GosazAdmin.react).toBe(React);
      expect(GosazAdmin.ui).toBeDefined();
      expect(GosazAdmin.ui.Button).toBeDefined();
      expect(React.isValidElement(<GosazAdmin.ui.Button>Click</GosazAdmin.ui.Button>)).toBe(true);

      // Modifying frozen object fails (throws in strict mode or is no-op)
      expect(() => {
        (window.GosazAdmin as any).version = 999;
      }).toThrow();

      // 2. registerWidget delegates to widgetRegistry
      const TestWidget = () => <div>Test Widget Content</div>;
      window.GosazAdmin?.registerWidget("custom-analytics", TestWidget);

      const registered = widgetRegistry.get("custom-analytics");
      expect(registered).toBeDefined();

      // Wrapped component renders properly
      const { getByText } = render(React.createElement(registered! as any));
      expect(getByText("Test Widget Content")).toBeInTheDocument();
    });

    it("registers field editors and action forms with registries", () => {
      const CustomFieldEditor = () => <div>Custom Field Editor</div>;
      GosazAdmin.registerFieldEditor(
        { model: "products", field: "category" },
        CustomFieldEditor
      );

      const editor = getFieldEditor("products", "category");
      expect(editor).toBeDefined();
      const { getByText } = render(React.createElement(editor!));
      expect(getByText("Custom Field Editor")).toBeInTheDocument();

      const CustomActionForm = () => <div>Custom Action Form</div>;
      GosazAdmin.registerActionForm("bulk_archive", CustomActionForm);

      const actionForm = getActionForm("bulk_archive");
      expect(actionForm).toBeDefined();
      const renderedForm = render(
        React.createElement(actionForm!, {
          model: "products",
          ids: [],
          pending: false,
          onSubmit: () => {},
        })
      );
      expect(renderedForm.getByText("Custom Action Form")).toBeInTheDocument();
    });
  });

  describe("Extension Loader", () => {
    it("loader calls default(api), records a failing import and an unsupported version as failures without throwing", async () => {
      const consoleWarnSpy = vi.spyOn(console, "warn").mockImplementation(() => {});
      const consoleErrorSpy = vi.spyOn(console, "error").mockImplementation(() => {});

      let apiReceivedByExtension: any = null;
      // We can use an inline module data URL or mocked file
      const initFunction = (api: any) => {
        apiReceivedByExtension = api;
        api.registerWidget("data-url-widget", () => "Data Widget");
      };

      // Create a test data URL module that calls initFunction
      const moduleCode = `
        let callback;
        export function setCallback(cb) { callback = cb; }
        export default function(api) {
          if (globalThis.__testExtensionInit) {
            globalThis.__testExtensionInit(api);
          }
        }
      `;
      (globalThis as any).__testExtensionInit = initFunction;
      const validEntryUrl = `data:text/javascript;base64,${Buffer.from(moduleCode).toString("base64")}`;

      const failures = await loadExtensions({
        models: [],
        plugins: [],
        extensions: [
          // 1. Valid extension with supported version
          {
            name: "valid-extension",
            entry: validEntryUrl,
            version: 1,
          },
          // 2. Unsupported version
          {
            name: "unsupported-ext",
            entry: "/ext/unsupported/index.js",
            version: 99,
          },
          // 3. Failing import
          {
            name: "failing-ext",
            entry: "invalid://protocol/non-existent-module-path.js",
            version: 1,
          },
        ],
      });

      // loader called default(api) with a frozen scoped API matching GosazAdmin contract
      expect(apiReceivedByExtension).toBeDefined();
      expect(Object.isFrozen(apiReceivedByExtension)).toBe(true);
      expect(apiReceivedByExtension.version).toBe(GosazAdmin.version);
      expect(apiReceivedByExtension.react).toBe(React);
      expect(apiReceivedByExtension.ui).toBe(GosazAdmin.ui);
      expect(widgetRegistry.get("data-url-widget")).toBeDefined();

      // Recorded unsupported version as failure without throwing
      const unsupported = failures.find((f) => f.name === "unsupported-ext");
      expect(unsupported).toBeDefined();
      expect(unsupported?.reason).toBe("unsupported_version");
      expect(unsupported?.version).toBe(99);

      // Recorded failing import as failure without throwing
      const failing = failures.find((f) => f.name === "failing-ext");
      expect(failing).toBeDefined();
      expect(failing?.reason).toBe("import_failed");

      // Verify getExtensionFailures() matches
      expect(getExtensionFailures()).toHaveLength(2);

      delete (globalThis as any).__testExtensionInit;
      consoleWarnSpy.mockRestore();
      consoleErrorSpy.mockRestore();
    });

    it("D-03: deduplicates concurrent/repeated loads, never retries failed extensions, and distinguishes execution_failed", async () => {
      const consoleErrorSpy = vi.spyOn(console, "error").mockImplementation(() => {});
      const okModuleCode = `
        export default function(api) {
          globalThis.__extInitCount = (globalThis.__extInitCount || 0) + 1;
          api.registerPage({ path: "stats", title: "Stats" }, () => null);
        }
      `;
      const throwModuleCode = `
        export default function() {
          throw new Error("Boom during init");
        }
      `;
      (globalThis as any).__extInitCount = 0;
      const okUrl = `data:text/javascript;base64,${Buffer.from(okModuleCode).toString("base64")}`;
      const throwUrl = `data:text/javascript;base64,${Buffer.from(throwModuleCode).toString("base64")}`;

      const meta = {
        models: [],
        plugins: [],
        extensions: [
          { name: "ok-ext", entry: okUrl, version: 1 },
          { name: "throw-ext", entry: throwUrl, version: 1 },
          { name: "broken-import-ext", entry: "invalid://missing.js", version: 1 },
        ],
      };

      // Concurrent calls
      await Promise.all([loadExtensions(meta), loadExtensions(meta)]);
      // Subsequent navigation call
      await loadExtensions(meta);

      const initCount = (globalThis as any).__extInitCount;
      expect(initCount).toBe(1);

      // Scoped API attributed the registered page to ok-ext
      const pages = getRegisteredPages();
      expect(pages.some((p) => p.fullPath === "/ext/ok-ext/stats")).toBe(true);

      // Failures recorded once each with accurate reasons
      const failures = getExtensionFailures();
      expect(failures).toHaveLength(2);
      expect(failures.find((f) => f.name === "throw-ext")?.reason).toBe(
        "execution_failed"
      );
      expect(failures.find((f) => f.name === "broken-import-ext")?.reason).toBe(
        "import_failed"
      );

      delete (globalThis as any).__extInitCount;
      consoleErrorSpy.mockRestore();
    });

    it("D-15: validates registration input and records failure instead of throwing", () => {
      const consoleErrorSpy = vi.spyOn(console, "error").mockImplementation(() => {});

      expect(() => {
        GosazAdmin.registerWidget("", (() => null) as any);
        GosazAdmin.registerWidget("bad-widget", null as any);
        GosazAdmin.registerPage({ path: "", title: "Empty" }, (() => null) as any);
        GosazAdmin.registerPage({ path: "ok", title: "Bad" }, "not-a-fn" as any);
        GosazAdmin.registerFieldEditor({ model: "", field: "x" }, (() => null) as any);
        GosazAdmin.registerActionForm("act", undefined as any);
      }).not.toThrow();

      expect(widgetRegistry.get("bad-widget")).toBeUndefined();
      expect(getRegisteredPages()).toHaveLength(0);
      expect(getExtensionFailures().length).toBeGreaterThanOrEqual(1);

      consoleErrorSpy.mockRestore();
    });

    it("times out a hanging extension setup, records execution_failed, and still loads fast extensions", async () => {
      vi.useFakeTimers();
      const consoleErrorSpy = vi.spyOn(console, "error").mockImplementation(() => {});

      try {
        const hangingDefaultCode = `
          export default function() {
            globalThis.__hangingDefaultRuns = (globalThis.__hangingDefaultRuns || 0) + 1;
            return new Promise(() => {});
          }
        `;
        const hangingInitCode = `
          export function init() {
            return new Promise(() => {});
          }
        `;
        const fastCode = `
          export default async function(api) {
            api.registerPage({ path: "fast", title: "Fast" }, () => null);
          }
        `;
        const testGlobal = globalThis as { __hangingDefaultRuns?: number };
        testGlobal.__hangingDefaultRuns = 0;

        const hangingDefaultUrl = `data:text/javascript;base64,${Buffer.from(hangingDefaultCode).toString("base64")}`;
        const hangingInitUrl = `data:text/javascript;base64,${Buffer.from(hangingInitCode).toString("base64")}`;
        const fastUrl = `data:text/javascript;base64,${Buffer.from(fastCode).toString("base64")}`;

        const meta = {
          models: [],
          plugins: [],
          extensions: [
            { name: "hanging-default-ext", entry: hangingDefaultUrl, version: 1 },
            { name: "hanging-init-ext", entry: hangingInitUrl, version: 1 },
            { name: "fast-ext", entry: fastUrl, version: 1 },
          ],
        };

        const loadPromise = loadExtensions(meta);
        await vi.advanceTimersByTimeAsync(EXTENSION_SETUP_TIMEOUT_MS);
        const failures = await loadPromise;

        const defaultFailure = failures.find((f) => f.name === "hanging-default-ext");
        expect(defaultFailure).toBeDefined();
        expect(defaultFailure?.reason).toBe("execution_failed");
        expect(defaultFailure?.error.message).toContain("hanging-default-ext");

        const initFailure = failures.find((f) => f.name === "hanging-init-ext");
        expect(initFailure).toBeDefined();
        expect(initFailure?.reason).toBe("execution_failed");
        expect(initFailure?.error.message).toContain("hanging-init-ext");

        expect(failures.find((f) => f.name === "fast-ext")).toBeUndefined();
        expect(
          getRegisteredPages().some((p) => p.fullPath === "/ext/fast-ext/fast")
        ).toBe(true);

        // Timed-out extensions are marked attempted and never re-run
        await loadExtensions(meta);
        expect(testGlobal.__hangingDefaultRuns).toBe(1);
        expect(getExtensionFailures()).toHaveLength(2);
      } finally {
        delete (globalThis as { __hangingDefaultRuns?: number }).__hangingDefaultRuns;
        consoleErrorSpy.mockRestore();
        vi.useRealTimers();
      }
    });

    it("times out a hanging dynamic import, records import_failed, and resolves loadExtensions", async () => {
      vi.useFakeTimers();
      const consoleErrorSpy = vi.spyOn(console, "error").mockImplementation(() => {});

      try {
        const hangingImportCode = `
          await new Promise(() => {});
          export default function() {}
        `;
        const fastCode = `
          export default function(api) {
            api.registerPage({ path: "after-hang", title: "After Hang" }, () => null);
          }
        `;
        const hangingImportUrl = `data:text/javascript;base64,${Buffer.from(hangingImportCode).toString("base64")}`;
        const fastUrl = `data:text/javascript;base64,${Buffer.from(fastCode).toString("base64")}`;

        const meta = {
          models: [],
          plugins: [],
          extensions: [
            { name: "hanging-import-ext", entry: hangingImportUrl, version: 1 },
            { name: "fast-sibling-ext", entry: fastUrl, version: 1 },
          ],
        };

        const loadPromise = loadExtensions(meta);
        let settled = false;
        void loadPromise.then(() => {
          settled = true;
        });

        await vi.advanceTimersByTimeAsync(EXTENSION_SETUP_TIMEOUT_MS);
        expect(settled).toBe(true);

        const failures = await loadPromise;
        const importFailure = failures.find((f) => f.name === "hanging-import-ext");
        expect(importFailure).toBeDefined();
        expect(importFailure?.reason).toBe("import_failed");
        expect(importFailure?.error.message).toContain("hanging-import-ext");

        expect(failures.find((f) => f.name === "fast-sibling-ext")).toBeUndefined();
        expect(
          getRegisteredPages().some(
            (p) => p.fullPath === "/ext/fast-sibling-ext/after-hang"
          )
        ).toBe(true);

        // Timed-out import is marked attempted and never retried
        await loadExtensions(meta);
        expect(getExtensionFailures()).toHaveLength(1);
      } finally {
        consoleErrorSpy.mockRestore();
        vi.useRealTimers();
      }
    });
  });

  describe("ExtensionBoundary", () => {
    it("boundary renders fallback when a component throws", () => {
      const consoleErrorSpy = vi.spyOn(console, "error").mockImplementation(() => {});

      const ThrowingComponent = () => {
        throw new Error("Simulated extension component explosion");
      };

      render(
        <ExtensionBoundary extensionName="failing-plugin">
          <ThrowingComponent />
        </ExtensionBoundary>
      );

      // Fallback is rendered
      expect(screen.getByRole("alert")).toBeInTheDocument();
      expect(
        screen.getByText(/Extension Component Error \(failing-plugin\)/)
      ).toBeInTheDocument();
      expect(
        screen.getByText("Simulated extension component explosion")
      ).toBeInTheDocument();

      consoleErrorSpy.mockRestore();
    });

    it("renders custom fallback if provided", () => {
      const consoleErrorSpy = vi.spyOn(console, "error").mockImplementation(() => {});

      const ThrowingComponent = () => {
        throw new Error("Custom error");
      };

      render(
        <ExtensionBoundary fallback={<div>Custom Fallback View</div>}>
          <ThrowingComponent />
        </ExtensionBoundary>
      );

      expect(screen.getByText("Custom Fallback View")).toBeInTheDocument();
      consoleErrorSpy.mockRestore();
    });

    it("D-15: supports Retry button and resets automatically when resetKey changes", () => {
      const consoleErrorSpy = vi.spyOn(console, "error").mockImplementation(() => {});
      let shouldThrow = true;

      const FlakyComponent = () => {
        if (shouldThrow) {
          throw new Error("Transient crash");
        }
        return <div>Recovered content</div>;
      };

      const { rerender } = render(
        <ExtensionBoundary extensionName="flaky" resetKey="rec-1">
          <FlakyComponent />
        </ExtensionBoundary>
      );

      expect(screen.getByRole("alert")).toBeInTheDocument();
      shouldThrow = false;

      fireEvent.click(screen.getByRole("button", { name: /retry/i }));
      expect(screen.getByText("Recovered content")).toBeInTheDocument();

      // Trigger another error, then change resetKey to recover
      shouldThrow = true;
      rerender(
        <ExtensionBoundary extensionName="flaky" resetKey="rec-2">
          <FlakyComponent />
        </ExtensionBoundary>
      );
      expect(screen.getByRole("alert")).toBeInTheDocument();

      shouldThrow = false;
      rerender(
        <ExtensionBoundary extensionName="flaky" resetKey="rec-3">
          <FlakyComponent />
        </ExtensionBoundary>
      );
      expect(screen.getByText("Recovered content")).toBeInTheDocument();

      consoleErrorSpy.mockRestore();
    });
  });

  describe("Extension Error Banner", () => {
    it("renders non-blocking banner when failures exist", () => {
      const mockFailures = [
        {
          name: "crm-integration",
          version: 1,
          reason: "import_failed" as const,
          error: new Error("Failed to fetch"),
        },
        {
          name: "legacy-v0-extension",
          version: 0,
          reason: "unsupported_version" as const,
          error: new Error("Version 0 unsupported"),
        },
      ];

      const { rerender } = render(<ExtensionErrorBanner failures={mockFailures} />);

      expect(screen.getByRole("alert")).toBeInTheDocument();
      expect(
        screen.getByText(/crm-integration, legacy-v0-extension/)
      ).toBeInTheDocument();

      // Empty failures renders null
      rerender(<ExtensionErrorBanner failures={[]} />);
      expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    });

    it("D-03: reactively subscribes to loader failures and persists dismissal across remounts", async () => {
      const consoleWarnSpy = vi.spyOn(console, "warn").mockImplementation(() => {});
      const { unmount } = render(<ExtensionErrorBanner />);
      expect(screen.queryByRole("alert")).not.toBeInTheDocument();

      await act(async () => {
        await loadExtensions({
          models: [],
          plugins: [],
          extensions: [{ name: "late-v99", entry: "/x.js", version: 99 }],
        });
      });

      expect(screen.getByRole("alert")).toBeInTheDocument();
      expect(screen.getByText(/late-v99/)).toBeInTheDocument();

      fireEvent.click(
        screen.getByRole("button", { name: /dismiss extension error banner/i })
      );
      expect(screen.queryByRole("alert")).not.toBeInTheDocument();

      // Remounting (like route navigation) keeps banner dismissed
      unmount();
      render(<ExtensionErrorBanner />);
      expect(screen.queryByRole("alert")).not.toBeInTheDocument();

      consoleWarnSpy.mockRestore();
    });
  });

  describe("Page Registration and Routing", () => {
    it("page registered → route renders", () => {
      // 1. Register an extension page
      const ExtensionPage = () => (
        <div data-testid="extension-page-rendered">
          <h1>Demo Extension Overview</h1>
          <p>Welcome to the custom analytics extension.</p>
        </div>
      );

      GosazAdmin.registerPage(
        {
          path: "overview",
          title: "Demo Overview",
          nav: { label: "Analytics Overview", order: 1 },
          extension: "demo-ext",
        },
        ExtensionPage
      );

      // Verify registry has fullPath /ext/demo-ext/overview
      const pages = getRegisteredPages();
      expect(pages).toHaveLength(1);
      expect(pages[0].fullPath).toBe("/ext/demo-ext/overview");
      expect(pages[0].title).toBe("Demo Overview");
      expect(pages[0].nav?.label).toBe("Analytics Overview");

      // 2. Render route under /ext/<name>/<path>
      mockLocation.pathname = "/ext/demo-ext/overview";
      mockParams._splat = "demo-ext/overview";

      render(<ExtensionPageRoute />);

      // The registered component renders within the shell
      expect(screen.getByTestId("extension-page-rendered")).toBeInTheDocument();
      expect(screen.getByText("Demo Extension Overview")).toBeInTheDocument();
      expect(
        screen.getByText("Welcome to the custom analytics extension.")
      ).toBeInTheDocument();
    });

    it("renders page not found for unregistered ext routes", () => {
      mockLocation.pathname = "/ext/unknown-ext/missing";
      mockParams._splat = "unknown-ext/missing";

      render(<ExtensionPageRoute />);

      expect(screen.getByText("Extension Page Not Found")).toBeInTheDocument();
      expect(
        screen.getByText(/No extension page is registered at \/ext\/unknown-ext\/missing/)
      ).toBeInTheDocument();
    });
  });
});
