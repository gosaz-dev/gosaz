import { useMemo, useState, type Dispatch, type SetStateAction } from "react";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { motion, LayoutGroup } from "framer-motion";
import { Link } from "@tanstack/react-router";
import {
  Activity,
  ChevronDown,
  ChevronRight,
  LayoutDashboard,
  LogOut,
  Network,
  Package,
  Pin,
  PinOff,
  Puzzle,
  Search,
  X,
} from "lucide-react";
import { cn } from "../../lib/utils";
import { ModelIcon } from "../ModelIcon";
import {
  Dialog,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogTitle,
} from "../ui/dialog";
import { SidebarItem } from "./SidebarItem";

export interface SidebarProps {
  siteTitle?: string;
  siteSubtitle?: string;
  models: any[];
  groupByModel: { label: string; models: any[] }[];
  pluginSections: { id: string; label: string; entries: any[] }[];
  extensionSections?: { id: string; label: string; entries: any[] }[];
  pinnedModels: string[];
  togglePinnedModel: (modelName: string) => void;
  expandedSections: Record<string, boolean>;
  setExpandedSections: Dispatch<SetStateAction<Record<string, boolean>>>;
  sidebarOpen: boolean;
  setSidebarOpen: Dispatch<SetStateAction<boolean>>;
  sidebarCollapsed?: boolean;
  onReturnFocus?: () => void;
  pathname: string;
  go?: (to: string, params?: Record<string, string>) => void;
  userName?: string;
  userRole?: string;
  userInitials?: string;
  onLogout: () => void;
  logoutPending: boolean;
  prefersReducedMotion: boolean | null;
}

interface SidebarContentProps extends SidebarProps {
  modelFilter: string;
  setModelFilter: Dispatch<SetStateAction<string>>;
  layoutGroupId: string;
  isDrawer?: boolean;
}

function matchesModelFilter(
  model:
    | { name?: string; verbose_name?: string; verbose_name_plural?: string }
    | null
    | undefined,
  query: string
): boolean {
  if (!query) return true;
  const candidates = [
    model?.name,
    model?.verbose_name,
    model?.verbose_name_plural,
  ];
  return candidates.some(
    (value) => typeof value === "string" && value.toLowerCase().includes(query)
  );
}

function SidebarContent({
  siteTitle = "Gosaz Admin",
  siteSubtitle,
  models,
  groupByModel,
  pluginSections,
  extensionSections = [],
  pinnedModels,
  togglePinnedModel,
  expandedSections,
  setExpandedSections,
  setSidebarOpen,
  pathname,
  userName = "Admin",
  userRole,
  userInitials = "A",
  onLogout,
  logoutPending,
  prefersReducedMotion,
  modelFilter,
  setModelFilter,
  layoutGroupId,
  isDrawer = false,
}: SidebarContentProps) {
  const normalizedFilter = modelFilter.trim().toLowerCase();

  const modelByName = useMemo(
    () => new Map(models.map((model: any) => [model.name, model])),
    [models]
  );

  const resolvedPinnedModels = useMemo(
    () =>
      pinnedModels
        .map((modelName) => modelByName.get(modelName))
        .filter(Boolean),
    [pinnedModels, modelByName]
  );

  const filteredPinnedModels = useMemo(
    () =>
      normalizedFilter
        ? resolvedPinnedModels.filter((model) =>
            matchesModelFilter(model, normalizedFilter)
          )
        : resolvedPinnedModels,
    [resolvedPinnedModels, normalizedFilter]
  );

  const filteredGroups = useMemo(() => {
    if (!normalizedFilter) return groupByModel;
    return groupByModel
      .map((group) => ({
        ...group,
        models: group.models.filter((model) =>
          matchesModelFilter(model, normalizedFilter)
        ),
      }))
      .filter((group) => group.models.length > 0);
  }, [groupByModel, normalizedFilter]);

  const hasFilterMismatch =
    normalizedFilter.length > 0 &&
    filteredGroups.length === 0 &&
    filteredPinnedModels.length === 0;

  const isDashboardActive = pathname === "/";
  const isActivityActive =
    pathname === "/activity" || pathname.startsWith("/activity/");
  const isSchemaActive =
    pathname === "/registry" || pathname.startsWith("/registry/");

  const indicatorTransition = prefersReducedMotion
    ? { duration: 0 }
    : { type: "spring" as const, stiffness: 520, damping: 38 };

  const navItemClass = (active: boolean) =>
    cn(
      "relative flex h-[30px] w-full items-center gap-2.5 rounded-sm px-2 text-left text-body text-muted-foreground transition-colors duration-fast hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
      active &&
        "bg-surface-2 font-medium text-foreground shadow-[inset_0_0_0_1px_hsl(var(--border))] hover:bg-surface-2"
    );

  const renderActiveBar = () => (
    <motion.span
      aria-hidden
      layoutId={`${layoutGroupId}-indicator`}
      className="absolute -left-2 bottom-[7px] top-[7px] w-[3px] rounded-r-sm bg-primary"
      transition={indicatorTransition}
    />
  );

  const closeDrawer = () => setSidebarOpen(false);

  return (
    <>
      {/* Brand header */}
      <div className="flex shrink-0 items-center gap-2.5 px-3.5 pb-2.5 pt-3.5">
        <div
          aria-hidden
          className="grid h-7 w-7 shrink-0 place-items-center rounded-sm bg-foreground"
        >
          <svg viewBox="0 0 112 102" className="h-4 w-4">
            <path
              className="fill-background"
              d="M0 102V56a56 56 0 0 1 112 0v46H84V56a28 28 0 0 0-56 0v46Z"
            />
            <path className="fill-primary" d="M41 102V62a15 15 0 0 1 30 0v40Z" />
          </svg>
        </div>
        <div className="min-w-0 flex-1">
          <span
            data-testid="sidebar-brand-title"
            className="block truncate font-display text-ui font-bold leading-tight tracking-tight text-foreground"
          >
            {siteTitle}
          </span>
          {siteSubtitle && (
            <div className="mt-0.5 flex items-center gap-1.5 font-mono text-micro text-subtle-foreground">
              <span
                aria-hidden
                className="inline-block h-1.5 w-1.5 shrink-0 rounded-full bg-success"
              />
              <span className="truncate">{siteSubtitle}</span>
            </div>
          )}
        </div>
        {isDrawer && (
          <button
            type="button"
            className="grid h-7 w-7 shrink-0 place-items-center rounded-sm text-muted-foreground hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring lg:hidden"
            onClick={closeDrawer}
            aria-label="Close navigation"
          >
            <X className="h-4 w-4" aria-hidden />
          </button>
        )}
      </div>

      {/* Scrollable navigation */}
      <nav
        aria-label="Primary"
        className="flex-1 overflow-y-auto px-2 pb-6 pt-1"
      >
        <LayoutGroup id={layoutGroupId}>
          {/* Core workbench links */}
          <div className="space-y-0.5">
            <Link
              to="/"
              data-testid="nav-dashboard"
              aria-current={isDashboardActive ? "page" : undefined}
              onClick={closeDrawer}
              className={navItemClass(isDashboardActive)}
            >
              {isDashboardActive && renderActiveBar()}
              <LayoutDashboard
                className={cn(
                  "h-4 w-4 shrink-0",
                  isDashboardActive ? "text-foreground" : "text-subtle-foreground"
                )}
                aria-hidden
              />
              <span className="truncate">Dashboard</span>
            </Link>

            <Link
              to="/activity"
              data-testid="nav-activity"
              aria-current={isActivityActive ? "page" : undefined}
              onClick={closeDrawer}
              className={navItemClass(isActivityActive)}
            >
              {isActivityActive && renderActiveBar()}
              <Activity
                className={cn(
                  "h-4 w-4 shrink-0",
                  isActivityActive ? "text-foreground" : "text-subtle-foreground"
                )}
                aria-hidden
              />
              <span className="truncate">Activity</span>
            </Link>

            <Link
              to="/registry"
              data-testid="nav-schema"
              aria-current={isSchemaActive ? "page" : undefined}
              onClick={closeDrawer}
              className={navItemClass(isSchemaActive)}
            >
              {isSchemaActive && renderActiveBar()}
              <Network
                className={cn(
                  "h-4 w-4 shrink-0",
                  isSchemaActive ? "text-foreground" : "text-subtle-foreground"
                )}
                aria-hidden
              />
              <span className="truncate">Schema</span>
            </Link>
          </div>

          {/* Extensions & Plugins elevated above large model catalogs for quick operator access */}
          {extensionSections.length > 0 && (
            <div className="mt-3.5 space-y-0.5 border-t border-border/60 pt-3">
              <div className="flex items-center justify-between px-2 pb-1">
                <span className="text-micro uppercase tracking-[0.08em] text-subtle-foreground">
                  Extensions
                </span>
              </div>
              {extensionSections.map((section) => {
                const isExpanded = expandedSections[section.id] ?? true;
                return (
                  <div key={section.id} className="space-y-0.5">
                    <button
                      type="button"
                      onClick={() =>
                        setExpandedSections((prev) => ({
                          ...prev,
                          [section.id]: !isExpanded,
                        }))
                      }
                      aria-expanded={isExpanded}
                      className="flex h-[30px] w-full items-center gap-2 rounded-sm px-2 text-left text-body font-medium text-muted-foreground transition-colors duration-fast hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    >
                      <Puzzle
                        className="h-4 w-4 shrink-0 text-primary"
                        aria-hidden
                      />
                      <span className="flex-1 truncate">{section.label}</span>
                      <ChevronDown
                        aria-hidden
                        className={cn(
                          "h-3.5 w-3.5 shrink-0 text-subtle-foreground transition-transform duration-fast",
                          isExpanded && "rotate-180"
                        )}
                      />
                    </button>
                    {isExpanded && (
                      <div className="space-y-0.5">
                        {section.entries.map((entry: any, idx: number) => (
                          <SidebarItem
                            key={`${section.id}-${idx}`}
                            item={entry}
                            depth={1}
                            pathname={pathname}
                            onNavigate={closeDrawer}
                          />
                        ))}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          )}

          {pluginSections.length > 0 && (
            <div className="mt-3.5 space-y-0.5 border-t border-border/60 pt-3">
              <div className="flex items-center justify-between px-2 pb-1">
                <span className="text-micro uppercase tracking-[0.08em] text-subtle-foreground">
                  Workspaces
                </span>
              </div>
              {pluginSections.map((section) => {
                const singleEntry =
                  section.entries?.length === 1 && !section.entries[0]?.children?.length
                    ? section.entries[0]
                    : null;
                if (singleEntry && singleEntry.path) {
                  return (
                    <SidebarItem
                      key={section.id}
                      item={{ ...singleEntry, label: section.label }}
                      depth={0}
                      pathname={pathname}
                      onNavigate={closeDrawer}
                    />
                  );
                }
                const isExpanded = expandedSections[section.id] ?? false;
                return (
                  <div key={section.id} className="space-y-0.5">
                    <button
                      type="button"
                      onClick={() =>
                        setExpandedSections((prev) => ({
                          ...prev,
                          [section.id]: !isExpanded,
                        }))
                      }
                      aria-expanded={isExpanded}
                      className="flex h-[30px] w-full items-center gap-2 rounded-sm px-2 text-left text-body font-medium text-muted-foreground transition-colors duration-fast hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    >
                      <Package
                        className="h-4 w-4 shrink-0 text-subtle-foreground"
                        aria-hidden
                      />
                      <span className="flex-1 truncate">{section.label}</span>
                      <ChevronDown
                        aria-hidden
                        className={cn(
                          "h-3.5 w-3.5 shrink-0 text-subtle-foreground transition-transform duration-fast",
                          isExpanded && "rotate-180"
                        )}
                      />
                    </button>
                    {isExpanded && (
                      <div className="space-y-0.5">
                        {section.entries.map((entry: any, idx: number) => (
                          <SidebarItem
                            key={`${section.id}-${idx}`}
                            item={entry}
                            depth={1}
                            pathname={pathname}
                            onNavigate={closeDrawer}
                          />
                        ))}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          )}

          {/* Model filter & group collapse toggle */}
          <div className="mt-3.5 border-t border-border/60 px-0.5 pt-3">
            {filteredGroups.length > 1 && normalizedFilter.length === 0 && (
              <div className="mb-1.5 flex items-center justify-between px-1.5">
                <span className="text-micro uppercase tracking-[0.08em] text-subtle-foreground">
                  Models
                </span>
                <button
                  type="button"
                  data-testid="sidebar-toggle-all-groups"
                  onClick={() => {
                    const anyExpanded = filteredGroups.some(
                      (g) => (expandedSections[`group:${g.label}`] ?? true)
                    );
                    setExpandedSections((prev) => {
                      const next = { ...prev };
                      filteredGroups.forEach((g) => {
                        if (g.label) next[`group:${g.label}`] = !anyExpanded;
                      });
                      return next;
                    });
                  }}
                  className="rounded-sm px-1.5 py-0.5 text-micro font-medium text-subtle-foreground transition-colors hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  {filteredGroups.some(
                    (g) => (expandedSections[`group:${g.label}`] ?? true)
                  )
                    ? "Collapse all"
                    : "Expand all"}
                </button>
              </div>
            )}
            <div className="relative flex items-center">
              <Search
                className="pointer-events-none absolute left-2.5 h-3.5 w-3.5 text-subtle-foreground"
                aria-hidden
              />
              <input
                type="text"
                value={modelFilter}
                onChange={(event) => setModelFilter(event.target.value)}
                placeholder="Filter models…"
                aria-label="Filter models"
                className="h-8 w-full rounded-sm border border-border bg-surface-2 pl-8 pr-7 text-body text-foreground placeholder:text-subtle-foreground transition-colors duration-fast focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/25"
              />
              {modelFilter.length > 0 && (
                <button
                  type="button"
                  onClick={() => setModelFilter("")}
                  aria-label="Clear model filter"
                  className="absolute right-1 grid h-6 w-6 place-items-center rounded-sm text-subtle-foreground transition-colors duration-fast hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  <X className="h-3.5 w-3.5" aria-hidden />
                </button>
              )}
            </div>
          </div>

          {/* Pinned models group */}
          {filteredPinnedModels.length > 0 && (
            <div className="mt-3.5 space-y-0.5" data-testid="sidebar-pinned-group">
              <div className="flex items-center justify-between px-2 pb-1.5">
                <span className="text-micro uppercase tracking-[0.08em] text-subtle-foreground">
                  Pinned
                </span>
              </div>
              {filteredPinnedModels.map((model: any) => {
                const active =
                  pathname === `/${model.name}` ||
                  pathname.startsWith(`/${model.name}/`);
                return (
                  <div
                    key={`pinned-${model.name}`}
                    className="group relative flex items-center"
                  >
                    <Link
                      to="/$model"
                      params={{ model: model.name }}
                      data-testid={`nav-pinned-${model.name}`}
                      onClick={closeDrawer}
                      aria-current={active ? "page" : undefined}
                      className={navItemClass(active)}
                    >
                      <ModelIcon
                        name={model.icon}
                        className={cn(
                          "h-4 w-4 shrink-0",
                          active ? "text-foreground" : "text-subtle-foreground"
                        )}
                      />
                      <span className="flex-1 truncate">
                        {model.verbose_name_plural}
                      </span>
                      {typeof model.count === "number" && (
                        <span className="ml-auto shrink-0 font-mono text-meta tabular-nums text-subtle-foreground transition-opacity duration-fast group-hover:opacity-0 group-focus-within:opacity-0">
                          {model.count.toLocaleString()}
                        </span>
                      )}
                    </Link>
                    <button
                      type="button"
                      aria-label={`Unpin ${model.verbose_name_plural}`}
                      aria-pressed={true}
                      onClick={(event) => {
                        event.stopPropagation();
                        togglePinnedModel(model.name);
                      }}
                      className="absolute right-1.5 top-1/2 grid h-6 w-6 -translate-y-1/2 place-items-center rounded-sm text-primary-ink opacity-0 transition-opacity duration-fast hover:bg-primary-soft focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring group-hover:opacity-100 group-focus-within:opacity-100"
                    >
                      <PinOff className="h-3.5 w-3.5" aria-hidden />
                    </button>
                  </div>
                );
              })}
            </div>
          )}

          {/* Grouped models */}
          {groupByModel.length === 0 ? (
            <p className="mt-4 px-2 text-meta text-subtle-foreground">
              No models registered.
            </p>
          ) : hasFilterMismatch ? (
            <p className="mt-4 px-2 text-meta text-subtle-foreground">
              No models match
            </p>
          ) : (
            filteredGroups.map((group, groupIndex) => {
              const hasLabel = group.label !== "";
              const sectionKey = `group:${group.label}`;
              const isSectionExpanded = expandedSections[sectionKey] ?? true;
              const isExpanded =
                normalizedFilter.length > 0 ? true : isSectionExpanded;
              const groupSlug = group.label
                .toLowerCase()
                .replace(/[^a-z0-9]+/g, "-")
                .replace(/^-|-$/g, "");

              return (
                <div
                  key={group.label || "models"}
                  className={cn(
                    "space-y-0.5",
                    groupIndex === 0
                      ? "mt-3.5"
                      : "mt-4 border-t border-border/60 pt-3"
                  )}
                >
                  {hasLabel && (
                    <button
                      type="button"
                      data-testid={`sidebar-group-${groupSlug}`}
                      aria-expanded={isExpanded}
                      onClick={() =>
                        setExpandedSections((prev) => ({
                          ...prev,
                          [sectionKey]: !isSectionExpanded,
                        }))
                      }
                      className="flex w-full items-center gap-1.5 rounded-sm px-2 pb-1.5 pt-0.5 text-left text-subtle-foreground transition-colors duration-fast hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    >
                      <ChevronRight
                        aria-hidden
                        className={cn(
                          "h-3 w-3 shrink-0 transition-transform duration-fast",
                          isExpanded && "rotate-90"
                        )}
                      />
                      <span className="flex-1 truncate text-micro uppercase tracking-[0.08em]">
                        {group.label}
                      </span>
                      <span className="shrink-0 font-mono text-meta tabular-nums text-subtle-foreground">
                        {group.models.length}
                      </span>
                    </button>
                  )}
                  {isExpanded &&
                    group.models.map((model: any) => {
                      const active =
                        pathname === `/${model.name}` ||
                        pathname.startsWith(`/${model.name}/`);
                      const pinned = pinnedModels.includes(model.name);
                      return (
                        <div
                          key={model.name}
                          className="group relative flex items-center"
                        >
                          <Link
                            to="/$model"
                            params={{ model: model.name }}
                            data-testid={`nav-${model.name}`}
                            onClick={closeDrawer}
                            aria-current={active ? "page" : undefined}
                            className={navItemClass(active)}
                          >
                            {active &&
                              !isDashboardActive &&
                              !isActivityActive &&
                              !isSchemaActive &&
                              renderActiveBar()}
                            <ModelIcon
                              name={model.icon}
                              className={cn(
                                "h-4 w-4 shrink-0",
                                active
                                  ? "text-foreground"
                                  : "text-subtle-foreground"
                              )}
                            />
                            <span className="flex-1 truncate">
                              {model.verbose_name_plural}
                            </span>
                            {typeof model.count === "number" && (
                              <span className="ml-auto shrink-0 font-mono text-meta tabular-nums text-subtle-foreground transition-opacity duration-fast group-hover:opacity-0 group-focus-within:opacity-0">
                                {model.count.toLocaleString()}
                              </span>
                            )}
                          </Link>
                          <button
                            type="button"
                            aria-label={
                              pinned
                                ? `Unpin ${model.verbose_name_plural}`
                                : `Pin ${model.verbose_name_plural}`
                            }
                            aria-pressed={pinned}
                            onClick={(event) => {
                              event.stopPropagation();
                              togglePinnedModel(model.name);
                            }}
                            className={cn(
                              "absolute right-1.5 top-1/2 grid h-6 w-6 -translate-y-1/2 place-items-center rounded-sm opacity-0 transition-opacity duration-fast focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring group-hover:opacity-100 group-focus-within:opacity-100",
                              pinned
                                ? "text-primary-ink hover:bg-primary-soft"
                                : "text-subtle-foreground hover:bg-surface-sunken hover:text-foreground"
                            )}
                          >
                            <Pin
                              className="h-3.5 w-3.5"
                              fill={pinned ? "currentColor" : "none"}
                              aria-hidden
                            />
                          </button>
                        </div>
                      );
                    })}
                </div>
              );
            })
          )}
        </LayoutGroup>
      </nav>

      {/* Footer */}
      <div className="relative flex shrink-0 items-center gap-2.5 border-t border-border bg-surface-nav p-2.5 before:pointer-events-none before:absolute before:inset-x-0 before:-top-5 before:h-5 before:bg-gradient-to-t before:from-surface-nav before:to-transparent">
        <div
          aria-hidden
          className="grid h-7 w-7 shrink-0 place-items-center rounded-full bg-primary-soft text-meta font-semibold text-primary-ink"
        >
          {userInitials}
        </div>
        <div className="min-w-0 flex-1 leading-tight">
          <span className="block truncate text-body font-medium text-foreground">
            {userName}
          </span>
          {userRole && (
            <span
              data-testid="sidebar-user-role"
              className="block truncate text-meta text-subtle-foreground"
            >
              {userRole}
            </span>
          )}
        </div>
        <button
          type="button"
          data-testid="logout-button"
          onClick={onLogout}
          disabled={logoutPending}
          aria-label="Log out"
          title="Log out"
          className="grid h-8 w-8 shrink-0 place-items-center rounded-sm text-muted-foreground transition-colors duration-fast hover:bg-surface-sunken hover:text-danger focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50"
        >
          <LogOut className="h-4 w-4" aria-hidden />
        </button>
      </div>
    </>
  );
}

export function Sidebar(props: SidebarProps) {
  const [modelFilter, setModelFilter] = useState("");
  const { sidebarOpen, setSidebarOpen, sidebarCollapsed = false, onReturnFocus } = props;

  return (
    <>
      {/* Persistent desktop sidebar: display:none below lg or when collapsed on desktop */}
      {!sidebarCollapsed && (
        <aside
          aria-label="Admin navigation"
          className="hidden lg:sticky lg:top-0 lg:flex lg:h-screen lg:w-[248px] lg:self-start flex-col border-r border-border bg-nav"
        >
          <SidebarContent
            {...props}
            modelFilter={modelFilter}
            setModelFilter={setModelFilter}
            layoutGroupId="admin-nav"
          />
        </aside>
      )}

      {/* Mobile off-canvas drawer via Radix Dialog (portal, focus trap, Escape, focus return, scroll lock) */}
      <Dialog open={sidebarOpen} onOpenChange={setSidebarOpen}>
        <DialogPortal>
          <DialogOverlay className="fixed inset-0 z-40 bg-foreground/35 backdrop-blur-xs lg:hidden" />
          <DialogPrimitive.Content
            onCloseAutoFocus={(event) => {
              if (onReturnFocus) {
                event.preventDefault();
                onReturnFocus();
              }
            }}
            className="fixed inset-y-0 left-0 z-50 flex h-screen w-[min(280px,86vw)] flex-col border-r border-border bg-nav shadow-dialog focus:outline-none lg:hidden"
          >
            <DialogTitle className="sr-only">Admin navigation</DialogTitle>
            <DialogDescription className="sr-only">
              Primary admin navigation drawer.
            </DialogDescription>
            <aside
              aria-label="Admin navigation"
              className="flex h-full w-full flex-col"
            >
              <SidebarContent
                {...props}
                modelFilter={modelFilter}
                setModelFilter={setModelFilter}
                layoutGroupId="admin-nav-drawer"
                isDrawer
              />
            </aside>
          </DialogPrimitive.Content>
        </DialogPortal>
      </Dialog>
    </>
  );
}
