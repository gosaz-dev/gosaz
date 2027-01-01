import type { RefObject } from "react";
import { Keyboard, LogOut, Menu, PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { Breadcrumbs, type BreadcrumbItem } from "./Breadcrumbs";
import { GlobalSearch } from "./GlobalSearch";
import { ThemeToggle } from "./ThemeToggle";
import { DensityToggle } from "./DensityToggle";
import { ThemeCustomizer } from "../../features/theme/ThemeCustomizer";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "../ui/dropdown-menu";
import type { ModelListMetadata } from "../../api/types";

export interface TopBarProps {
  models: ModelListMetadata[];
  userName: string;
  userRole?: string;
  userInitials: string;
  onOpenMobileNav: () => void;
  mobileNavButtonRef?: RefObject<HTMLButtonElement | null>;
  sidebarCollapsed?: boolean;
  onToggleSidebarCollapsed?: () => void;
  onShowHelp: () => void;
  onLogout: () => void;
  logoutPending?: boolean;
  showPluginHeader: boolean;
  pluginLabel?: string;
  entryLabel?: string;
}

export function TopBar({
  models,
  userName,
  userRole,
  userInitials,
  onOpenMobileNav,
  mobileNavButtonRef,
  sidebarCollapsed = false,
  onToggleSidebarCollapsed,
  onShowHelp,
  onLogout,
  logoutPending = false,
  showPluginHeader,
  pluginLabel,
  entryLabel,
}: TopBarProps) {
  const pluginBreadcrumbs: BreadcrumbItem[] | undefined =
    showPluginHeader && pluginLabel
      ? [
          { label: "Home", path: "/" },
          { label: pluginLabel },
          ...(entryLabel && entryLabel.trim().toLowerCase() !== pluginLabel.trim().toLowerCase()
            ? [{ label: entryLabel }]
            : []),
        ]
      : undefined;

  return (
    <header className="sticky top-0 z-20 flex h-[52px] shrink-0 items-center gap-3 border-b border-border bg-surface-2/95 px-3 backdrop-blur-xs sm:px-5">
      <button
        ref={mobileNavButtonRef}
        type="button"
        className="grid h-8 w-8 shrink-0 place-items-center rounded-sm text-muted-foreground transition-colors duration-fast hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring lg:hidden"
        onClick={onOpenMobileNav}
        aria-label="Open navigation"
      >
        <Menu className="h-4 w-4" aria-hidden />
      </button>

      {onToggleSidebarCollapsed && (
        <button
          type="button"
          data-testid="sidebar-collapse-toggle"
          onClick={onToggleSidebarCollapsed}
          aria-label={sidebarCollapsed ? "Expand sidebar" : "Collapse sidebar"}
          aria-pressed={sidebarCollapsed}
          title={sidebarCollapsed ? "Expand sidebar" : "Collapse sidebar"}
          className="hidden h-8 w-8 shrink-0 place-items-center rounded-sm text-muted-foreground transition-colors duration-fast hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring lg:grid"
        >
          {sidebarCollapsed ? (
            <PanelLeftOpen className="h-4 w-4" aria-hidden />
          ) : (
            <PanelLeftClose className="h-4 w-4" aria-hidden />
          )}
        </button>
      )}

      <div className="min-w-0 flex-1">
        <Breadcrumbs models={models} customItems={pluginBreadcrumbs} />
      </div>

      <div className="flex shrink-0 items-center gap-1.5">
        <GlobalSearch
          models={models}
          onLogout={onLogout}
          triggerLabel="Search or jump to…"
        />

        <DensityToggle />
        <ThemeToggle />
        <div className="flex items-center [&>[data-testid='theme-settings-trigger']]:h-8 [&>[data-testid='theme-settings-trigger']]:w-8 [&>[data-testid='theme-settings-trigger']]:rounded-sm">
          <ThemeCustomizer />
        </div>

        <div className="mx-0.5 h-4 w-px bg-border" aria-hidden />

        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <button
              type="button"
              data-testid="user-menu-trigger"
              aria-label="User menu"
              className="flex h-8 items-center gap-2 rounded-sm px-1.5 text-body text-foreground transition-colors duration-fast hover:bg-surface-sunken focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              <span
                aria-hidden
                className="grid h-7 w-7 shrink-0 place-items-center rounded-full bg-primary-soft text-meta font-semibold text-primary-ink"
              >
                {userInitials}
              </span>
              <span className="hidden max-w-[120px] truncate font-medium md:inline">
                {userName}
              </span>
            </button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-52 bg-surface-3 shadow-overlay">
            <DropdownMenuLabel className="font-normal">
              <div className="flex flex-col space-y-0.5">
                <p className="text-body font-medium leading-none text-foreground">
                  {userName}
                </p>
                {userRole && (
                  <p className="text-meta leading-none text-subtle-foreground">
                    {userRole}
                  </p>
                )}
              </div>
            </DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuItem onSelect={onShowHelp} className="cursor-pointer gap-2 text-body">
              <Keyboard className="h-4 w-4 text-subtle-foreground" aria-hidden />
              <span>Keyboard shortcuts</span>
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              onSelect={onLogout}
              disabled={logoutPending}
              className="cursor-pointer gap-2 text-body text-danger focus:text-danger"
            >
              <LogOut className="h-4 w-4" aria-hidden />
              <span>Log out</span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>
  );
}
