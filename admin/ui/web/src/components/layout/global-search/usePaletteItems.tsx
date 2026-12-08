import * as React from "react";
import { LogOut, Moon, Plus, Rows2, Rows3, Sun } from "lucide-react";
import { useNavigate } from "@tanstack/react-router";
import type { ModelListMetadata, SearchResultGroup } from "../../../api/types";
import { stripAdminPrefix } from "../../../lib/admin-prefix";
import { useRecentsStore, type RecentItem } from "../../../store/recents";
import { useThemeStore } from "../../../store/themeStore";
import { useDensity } from "../DensityToggle";

export interface JumpDestination {
  key: string;
  label: string;
  hint?: string;
  keywords: string;
  kind: "page" | "model";
  path: string;
  model?: ModelListMetadata;
  pageIcon?: "dashboard" | "activity" | "schema";
}

export interface PaletteRecordItem {
  key: string;
  label: string;
  sub: string;
  url: string;
}

export interface PaletteAction {
  key: string;
  label: string;
  hint?: string;
  keywords: string;
  icon: React.ReactNode;
  run: () => void;
}

interface UsePaletteItemsOptions {
  models: ModelListMetadata[];
  normalizedQuery: string;
  results: SearchResultGroup[];
  showRecords: boolean;
  closePalette: () => void;
  onLogout?: () => void;
}

export function usePaletteItems({
  models,
  normalizedQuery,
  results,
  showRecords,
  closePalette,
  onLogout,
}: UsePaletteItemsOptions) {
  const navigate = useNavigate();
  const recents = useRecentsStore((state) => state.recents);
  const addRecent = useRecentsStore((state) => state.addRecent);
  const resolvedTheme = useThemeStore((state) => state.resolvedTheme);
  const setTheme = useThemeStore((state) => state.setTheme);
  const [density, toggleDensity] = useDensity();

  const modelLabelByName = React.useMemo(() => {
    const map = new Map<string, string>();
    (models ?? []).forEach((m) => {
      if (m?.name) {
        map.set(m.name, m.verbose_name_plural ?? m.verbose_name ?? m.name);
      }
    });
    return map;
  }, [models]);

  const jumpDestinations = React.useMemo<JumpDestination[]>(() => {
    const modelDestinations: JumpDestination[] = models.map((m) => ({
      key: `model-${m.name}`,
      label: m.verbose_name_plural,
      hint:
        typeof m.count === "number"
          ? `${m.count.toLocaleString()} records`
          : undefined,
      keywords:
        `${m.name} ${m.verbose_name} ${m.verbose_name_plural}`.toLowerCase(),
      kind: "model",
      path: `/${m.name}`,
      model: m,
    }));

    const pageDestinations: JumpDestination[] = [
      {
        key: "page-dashboard",
        label: "Dashboard",
        hint: "Overview",
        keywords: "dashboard overview home",
        kind: "page",
        path: "/",
        pageIcon: "dashboard",
      },
      {
        key: "page-activity",
        label: "Activity",
        hint: "Audit log",
        keywords: "activity audit log history",
        kind: "page",
        path: "/activity",
        pageIcon: "activity",
      },
      {
        key: "page-schema",
        label: "Schema",
        hint: "Model registry",
        keywords: "schema registry metadata models",
        kind: "page",
        path: "/registry",
        pageIcon: "schema",
      },
    ];

    const all = [...modelDestinations, ...pageDestinations];
    if (normalizedQuery === "") {
      return [...modelDestinations.slice(0, 8), ...pageDestinations];
    }
    return all.filter(
      (item) =>
        item.label.toLowerCase().includes(normalizedQuery) ||
        item.keywords.includes(normalizedQuery)
    );
  }, [models, normalizedQuery]);

  const recordItems = React.useMemo<PaletteRecordItem[]>(() => {
    if (!showRecords) return [];
    const items: PaletteRecordItem[] = [];
    for (const group of results) {
      for (const item of group.items) {
        items.push({
          key: `record-${group.model}-${item.id}`,
          label: item.title,
          sub: modelLabelByName.get(group.model) ?? group.model,
          url: item.url,
        });
      }
    }
    return items;
  }, [results, showRecords, modelLabelByName]);

  const handleSelectJump = React.useCallback(
    (dest: JumpDestination) => {
      if (dest.kind === "model" && dest.model) {
        addRecent({
          path: `/${dest.model.name}`,
          label: dest.model.verbose_name_plural,
          subtitle: "Model",
          icon: dest.model.icon,
        });
        navigate({ to: "/$model", params: { model: dest.model.name } });
      } else {
        addRecent({
          path: dest.path,
          label: dest.label,
          subtitle: dest.hint,
        });
        navigate({ to: dest.path } as any);
      }
      closePalette();
    },
    [addRecent, navigate, closePalette]
  );

  const handleSelectRecord = React.useCallback(
    (item: PaletteRecordItem) => {
      const to = stripAdminPrefix(item.url) || "/";
      addRecent({
        path: to,
        label: item.label,
        subtitle: item.sub,
      });
      navigate({ to } as any);
      closePalette();
    },
    [addRecent, navigate, closePalette]
  );

  const handleSelectRecent = React.useCallback(
    (item: RecentItem) => {
      addRecent({
        path: item.path,
        label: item.label,
        subtitle: item.subtitle,
        icon: item.icon,
      });
      navigate({ to: item.path } as any);
      closePalette();
    },
    [addRecent, navigate, closePalette]
  );

  const handleLogoutAction = React.useCallback(() => {
    closePalette();
    if (onLogout) {
      onLogout();
      return;
    }
    try {
      localStorage.removeItem("admin_token");
    } catch {
      // ignore
    }
    navigate({ to: "/login" } as any);
  }, [closePalette, onLogout, navigate]);

  const actionItems = React.useMemo<PaletteAction[]>(() => {
    const isDark = resolvedTheme === "dark";
    const isCompact = density === "compact";

    const createActions: PaletteAction[] = models
      .filter((m) => m.permissions?.add)
      .map((m) => ({
        key: `action-new-${m.name}`,
        label: `New ${m.verbose_name}`,
        hint: "Create",
        keywords:
          `new create add ${m.name} ${m.verbose_name} ${m.verbose_name_plural}`.toLowerCase(),
        icon: (
          <Plus
            className="h-4 w-4 shrink-0 text-subtle-foreground"
            aria-hidden
          />
        ),
        run: () => {
          addRecent({
            path: `/${m.name}/create`,
            label: `New ${m.verbose_name}`,
            subtitle: m.verbose_name_plural,
            icon: m.icon,
          });
          navigate({ to: "/$model/create", params: { model: m.name } });
          closePalette();
        },
      }));

    const commandActions: PaletteAction[] = [
      {
        key: "action-toggle-theme",
        label: isDark ? "Switch to light theme" : "Switch to dark theme",
        hint: "Theme",
        keywords: "toggle theme dark light mode appearance",
        icon: isDark ? (
          <Sun
            className="h-4 w-4 shrink-0 text-subtle-foreground"
            aria-hidden
          />
        ) : (
          <Moon
            className="h-4 w-4 shrink-0 text-subtle-foreground"
            aria-hidden
          />
        ),
        run: () => {
          setTheme(isDark ? "light" : "dark");
          closePalette();
        },
      },
      {
        key: "action-toggle-density",
        label: isCompact
          ? "Switch to comfortable density"
          : "Switch to compact density",
        hint: "Density",
        keywords: "toggle density compact comfortable spacing rows",
        icon: isCompact ? (
          <Rows2
            className="h-4 w-4 shrink-0 text-subtle-foreground"
            aria-hidden
          />
        ) : (
          <Rows3
            className="h-4 w-4 shrink-0 text-subtle-foreground"
            aria-hidden
          />
        ),
        run: () => {
          toggleDensity();
          closePalette();
        },
      },
      {
        key: "action-logout",
        label: "Log out",
        hint: "Session",
        keywords: "log out logout sign out exit",
        icon: (
          <LogOut
            className="h-4 w-4 shrink-0 text-subtle-foreground"
            aria-hidden
          />
        ),
        run: handleLogoutAction,
      },
    ];

    const all = [...createActions, ...commandActions];
    if (normalizedQuery === "") {
      return [...createActions.slice(0, 5), ...commandActions];
    }
    return all.filter(
      (action) =>
        action.label.toLowerCase().includes(normalizedQuery) ||
        action.keywords.includes(normalizedQuery)
    );
  }, [
    models,
    resolvedTheme,
    density,
    normalizedQuery,
    addRecent,
    navigate,
    closePalette,
    setTheme,
    toggleDensity,
    handleLogoutAction,
  ]);

  return {
    recents,
    jumpDestinations,
    recordItems,
    actionItems,
    handleSelectJump,
    handleSelectRecord,
    handleSelectRecent,
  };
}
