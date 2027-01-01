import React, {
  useMemo,
  useState,
  useEffect,
  useCallback,
  useRef,
  useSyncExternalStore,
} from "react";
import { useReducedMotion } from "framer-motion";
import { useNavigate, useLocation } from "@tanstack/react-router";
import { useModels, useConfig, useLogout } from "../../api/hooks/adminHooks";
import {
  useShortcutHelp,
  ShortcutHelpDialog,
} from "../../hooks/useKeyboardShortcuts";
import { isMenuEntryActive, findActiveMenuEntry } from "./nav-utils";
import { Sidebar } from "./Sidebar";
import { TopBar } from "./TopBar";
import { ExtensionErrorBanner } from "../../lib/extensions/ExtensionErrorBanner";
import {
  getPageRegistryVersion,
  getRegisteredPages,
  subscribePageRegistry,
} from "../../lib/extensions/api";
import { loadExtensions } from "../../lib/extensions/loader";
import { usePinsStore } from "../../store/pins";
import { useRecentsStore } from "../../store/recents";
import { safeRedirectPath } from "../../lib/admin-prefix";

function formatGroupLabel(value: string): string {
  return value
    .replace(/[_-]+/g, " ")
    .replace(/\b\w/g, (char) => char.toUpperCase());
}

export function groupAdminModels(
  models: any[],
  configData?: any
): { label: string; models: any[] }[] {
  const configGroups =
    configData?.model_groups ??
    configData?.modelGroups ??
    configData?.model_groups_by_app ??
    null;
  const modelGroupMap = new Map<string, string>();

  if (Array.isArray(configGroups)) {
    configGroups.forEach((group: any) => {
      const label = group.label || group.name || group.app || "Other";
      const groupModels: string[] =
        group.models || group.model_names || group.modelNames || [];
      groupModels.forEach((modelName: string) => {
        modelGroupMap.set(modelName, label);
      });
    });
  } else if (configGroups && typeof configGroups === "object") {
    Object.entries(configGroups).forEach(([label, groupModels]) => {
      if (Array.isArray(groupModels)) {
        groupModels.forEach((modelName: string) => {
          modelGroupMap.set(modelName, label);
        });
      }
    });
  }

  const grouped = new Map<string, any[]>();
  models.forEach((model: any) => {
    const configLabel = modelGroupMap.get(model.name);
    const derivedGroup = (() => {
      if (model.name.includes(".")) {
        return model.name.split(".")[0];
      }
      if (model.name.includes("__")) {
        return model.name.split("__")[0];
      }
      return ""; // no group
    })();
    const rawGroup = configLabel || model.group || derivedGroup;
    const label = rawGroup ? formatGroupLabel(rawGroup) : "";
    const existing = grouped.get(label) || [];
    existing.push(model);
    grouped.set(label, existing);
  });

  if (grouped.has("") && grouped.size > 1) {
    const ungrouped = grouped.get("") || [];
    grouped.delete("");
    const other = grouped.get("Other") || [];
    grouped.set("Other", [...other, ...ungrouped]);
  }

  return Array.from(grouped.entries())
    .map(([label, groupModels]) => ({
      label,
      models: groupModels.sort((a: any, b: any) =>
        (a.verbose_name_plural || a.name || "").localeCompare(
          b.verbose_name_plural || b.name || ""
        )
      ),
    }))
    .sort((a, b) => {
      if (a.label === "Other" && b.label !== "Other") return 1;
      if (a.label !== "Other" && b.label === "Other") return -1;
      return a.label.localeCompare(b.label);
    });
}

export function deriveUserRole(
  user?: { is_superuser?: boolean; is_staff?: boolean } | null
): string | undefined {
  if (user?.is_superuser) return "Superuser";
  if (user?.is_staff) return "Staff";
  return undefined;
}

// Matches Tailwind's `lg` breakpoint, where the sidebar stops being a drawer.
const DESKTOP_SIDEBAR_QUERY = "(min-width: 1024px)";
const SIDEBAR_COLLAPSED_STORAGE_KEY = "gosaz.admin.sidebar.collapsed";

export default function AdminLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const hasAuthToken =
    typeof window !== "undefined" && Boolean(localStorage.getItem("admin_token"));
  const { data: modelsData } = useModels({ enabled: hasAuthToken });
  const { data: configData } = useConfig({ enabled: hasAuthToken });
  const navigate = useNavigate();
  const logoutMutation = useLogout({
    onSettled: () => navigate({ to: "/login" }),
  });
  const location = useLocation();
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [sidebarCollapsed, setSidebarCollapsed] = useState<boolean>(() => {
    if (typeof window === "undefined") return false;
    try {
      return localStorage.getItem(SIDEBAR_COLLAPSED_STORAGE_KEY) === "true";
    } catch {
      return false;
    }
  });
  const toggleSidebarCollapsed = useCallback(() => {
    setSidebarCollapsed((prev) => {
      const next = !prev;
      try {
        localStorage.setItem(SIDEBAR_COLLAPSED_STORAGE_KEY, String(next));
      } catch {
        // ignore storage quota errors
      }
      return next;
    });
  }, []);
  const mobileNavButtonRef = useRef<HTMLButtonElement>(null);
  const [expandedSections, setExpandedSections] = useState<
    Record<string, boolean>
  >({});
  const { showHelp, setShowHelp } = useShortcutHelp();
  const prefersReducedMotion = useReducedMotion();

  const pinnedModels = usePinsStore((state) => state.pins);
  const togglePinnedModel = usePinsStore((state) => state.togglePin);

  useEffect(() => {
    const token = localStorage.getItem("admin_token");
    if (!token && location.pathname !== "/login") {
      const searchStr =
        typeof location.searchStr === "string"
          ? location.searchStr
          : typeof window !== "undefined"
            ? window.location.search
            : "";
      const redirect = safeRedirectPath(`${location.pathname}${searchStr}`);
      navigate({
        to: "/login",
        search: { redirect },
        replace: true,
      } as any);
    }
  }, [navigate, location.pathname, location.searchStr]);

  // Close the mobile drawer on navigation.
  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect -- sync sidebar state with pathname changes
    setSidebarOpen(false);
  }, [location.pathname]);

  // The drawer is hidden with CSS at the lg breakpoint, but a Radix dialog
  // left open keeps its scroll lock and focus trap. Close it on widening.
  useEffect(() => {
    if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
      return;
    }
    const mql = window.matchMedia(DESKTOP_SIDEBAR_QUERY);
    const onChange = (e: { matches: boolean }) => {
      if (e.matches) setSidebarOpen(false);
    };
    if (typeof mql.addEventListener === "function") {
      mql.addEventListener("change", onChange);
      return () => mql.removeEventListener("change", onChange);
    }
    mql.addListener(onChange);
    return () => mql.removeListener(onChange);
  }, []);

  const handleReturnMobileNavFocus = useCallback(() => {
    mobileNavButtonRef.current?.focus();
  }, []);

  const go = useCallback(
    (to: string, params?: Record<string, string>) => {
      setSidebarOpen(false);
      navigate(params ? ({ to, params } as any) : ({ to } as any));
    },
    [navigate]
  );

  useEffect(() => {
    if (modelsData?.extensions) {
      loadExtensions(modelsData);
    }
  }, [modelsData]);

  const handleLogout = useCallback(() => {
    logoutMutation.mutate();
  }, [logoutMutation]);

  const models = useMemo(() => modelsData?.models || [], [modelsData?.models]);
  const plugins = useMemo(
    () => configData?.plugins || [],
    [configData?.plugins]
  );

  const siteTitle =
    configData?.title ||
    configData?.site_title ||
    configData?.site_header ||
    "Gosaz Admin";
  const siteSubtitle =
    configData?.subtitle ||
    configData?.environment ||
    configData?.version ||
    undefined;

  const sessionUser = (configData as any)?.user as
    | {
        name?: string;
        username?: string;
        is_superuser?: boolean;
        is_staff?: boolean;
      }
    | undefined;
  const userName = sessionUser?.name || sessionUser?.username || "Admin";
  const userRole = deriveUserRole(sessionUser);
  const userInitials = userName
    .split(/[\s_.-]+/)
    .map((part) => part.charAt(0))
    .join("")
    .slice(0, 2)
    .toUpperCase();

  // Track recent navigations for the command palette.
  useEffect(() => {
    const pathname = location.pathname;
    if (!pathname || pathname === "/login") return;

    const { recents, addRecent } = useRecentsStore.getState();
    if (recents[0]?.path === pathname) return;

    if (pathname === "/") {
      addRecent({ path: "/", label: "Dashboard", subtitle: "Overview" });
      return;
    }
    if (pathname === "/activity") {
      addRecent({ path: "/activity", label: "Activity", subtitle: "Audit log" });
      return;
    }
    if (pathname === "/registry") {
      addRecent({ path: "/registry", label: "Schema", subtitle: "Model registry" });
      return;
    }

    const segments = pathname.split("/").filter(Boolean);
    const matchedModel = models.find((m: any) => m.name === segments[0]);
    if (matchedModel) {
      if (segments.length === 1) {
        addRecent({
          path: pathname,
          label: matchedModel.verbose_name_plural,
          subtitle: "Model",
          icon: matchedModel.icon,
        });
      } else if (segments[1] === "create" || segments[1] === "new") {
        addRecent({
          path: pathname,
          label: `New ${matchedModel.verbose_name}`,
          subtitle: matchedModel.verbose_name_plural,
          icon: matchedModel.icon,
        });
      } else {
        addRecent({
          path: pathname,
          label: `${matchedModel.verbose_name} #${segments[1]}`,
          subtitle: matchedModel.verbose_name_plural,
          icon: matchedModel.icon,
        });
      }
    }
  }, [location.pathname, models]);

  const groupByModel = useMemo(
    () => groupAdminModels(models, configData),
    [configData, models]
  );

  const pluginSections = useMemo(
    () =>
      plugins
        .filter((plugin: any) => plugin.menuEntries?.length)
        .map((plugin: any) => ({
          id: `plugin-${plugin.name}`,
          label: plugin.label || plugin.name,
          entries: plugin.menuEntries,
        })),
    [plugins]
  );

  const pageRegistryVersion = useSyncExternalStore(
    subscribePageRegistry,
    getPageRegistryVersion
  );

  const extensionSections = useMemo(() => {
    void pageRegistryVersion;
    const pages = getRegisteredPages().filter((page) => Boolean(page.nav));
    if (pages.length === 0) return [];

    const grouped = new Map<string, any[]>();
    for (const page of pages) {
      const groupLabel =
        page.nav?.group || formatGroupLabel(page.name) || "Extensions";
      const entries = grouped.get(groupLabel) || [];
      entries.push({
        label: page.nav?.label || page.title,
        path: page.fullPath,
        icon: page.nav?.icon,
        order: page.nav?.order ?? 0,
      });
      grouped.set(groupLabel, entries);
    }

    return Array.from(grouped.entries()).map(([label, entries]) => ({
      id: `ext-${label.toLowerCase().replace(/\s+/g, "-")}`,
      label,
      entries: entries.sort(
        (a, b) => a.order - b.order || a.label.localeCompare(b.label)
      ),
    }));
  }, [pageRegistryVersion]);

  const activePluginSectionId = useMemo(() => {
    const activePlugin = plugins.find((plugin: any) =>
      plugin.menuEntries?.some((entry: any) =>
        isMenuEntryActive(entry, location.pathname)
      )
    );
    return activePlugin ? `plugin-${activePlugin.name}` : null;
  }, [location.pathname, plugins]);

  const activeExtensionSectionId = useMemo(() => {
    if (!location.pathname.startsWith("/ext")) return null;
    for (const section of extensionSections) {
      if (
        section.entries?.some((entry: any) =>
          isMenuEntryActive(entry, location.pathname)
        )
      ) {
        return section.id;
      }
    }
    return null;
  }, [location.pathname, extensionSections]);

  // eslint-disable-next-line react-hooks/preserve-manual-memoization -- module-level functions are stable, React Compiler cannot track them
  const activePluginInfo = useMemo(() => {
    for (const plugin of plugins) {
      const entries = plugin.menuEntries ?? [];
      const activeEntry = findActiveMenuEntry(entries, location.pathname);
      if (activeEntry) {
        return { plugin, entry: activeEntry };
      }
    }
    return { plugin: null, entry: null };
  }, [plugins, location.pathname]);

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect -- sync expanded sections with active section changes
    setExpandedSections((prev) => ({
      ...prev,
      ...(activePluginSectionId ? { [activePluginSectionId]: true } : {}),
      ...(activeExtensionSectionId ? { [activeExtensionSectionId]: true } : {}),
    }));
  }, [activePluginSectionId, activeExtensionSectionId]);

  const showPluginHeader = Boolean(activePluginInfo.plugin);
  const pluginLabel =
    activePluginInfo.plugin?.label || activePluginInfo.plugin?.name;
  const entryLabel = activePluginInfo.entry?.label;

  return (
    <div
      className={
        sidebarCollapsed
          ? "grid min-h-screen grid-cols-1 bg-background"
          : "grid min-h-screen grid-cols-1 bg-background lg:grid-cols-[248px_minmax(0,1fr)]"
      }
    >
      <a
        href="#main-content"
        className="sr-only focus:not-sr-only focus:fixed focus:left-3 focus:top-3 focus:z-50 focus:rounded-md focus:bg-primary focus:px-3 focus:py-2 focus:text-ui focus:font-medium focus:text-primary-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
      >
        Skip to main content
      </a>
      <Sidebar
        siteTitle={siteTitle}
        siteSubtitle={siteSubtitle}
        models={models}
        groupByModel={groupByModel}
        pluginSections={pluginSections}
        extensionSections={extensionSections}
        pinnedModels={pinnedModels}
        togglePinnedModel={togglePinnedModel}
        expandedSections={expandedSections}
        setExpandedSections={setExpandedSections}
        sidebarOpen={sidebarOpen}
        setSidebarOpen={setSidebarOpen}
        sidebarCollapsed={sidebarCollapsed}
        onReturnFocus={handleReturnMobileNavFocus}
        pathname={location.pathname}
        go={go}
        userName={userName}
        userRole={userRole}
        userInitials={userInitials}
        onLogout={handleLogout}
        logoutPending={logoutMutation.isPending}
        prefersReducedMotion={prefersReducedMotion}
      />

      {/* Main content column */}
      <main id="main-content" tabIndex={-1} className="flex min-h-screen min-w-0 flex-col focus:outline-none">
        <TopBar
          models={models}
          userName={userName}
          userRole={userRole}
          userInitials={userInitials}
          onOpenMobileNav={() => setSidebarOpen(true)}
          mobileNavButtonRef={mobileNavButtonRef}
          sidebarCollapsed={sidebarCollapsed}
          onToggleSidebarCollapsed={toggleSidebarCollapsed}
          onShowHelp={() => setShowHelp(true)}
          onLogout={handleLogout}
          logoutPending={logoutMutation.isPending}
          showPluginHeader={showPluginHeader}
          pluginLabel={pluginLabel}
          entryLabel={entryLabel}
        />

        <div className="flex-1 p-4 sm:p-6 lg:px-7 lg:py-6">
          <div className="mx-auto flex w-full max-w-[1360px] flex-col gap-6">
            <ExtensionErrorBanner />
            {children}
          </div>
        </div>

        <ShortcutHelpDialog open={showHelp} onOpenChange={setShowHelp} />
      </main>
    </div>
  );
}
