import { useState, useEffect } from "react";
import { Link } from "@tanstack/react-router";
import { Package, ChevronDown } from "lucide-react";
import { cn } from "../../lib/utils";
import { isEntryMatch, isMenuEntryActive, normalizeAdminPath } from "./nav-utils";

export interface SidebarItemProps {
  item: any;
  depth?: number;
  compact?: boolean;
  pathname: string;
  onNavigate?: (path: string) => void;
}

export const SidebarItem = ({
  item,
  depth = 0,
  compact = false,
  pathname,
  onNavigate,
}: SidebarItemProps) => {
  const hasChildren = item.children && item.children.length > 0;
  const [expanded, setExpanded] = useState(false);
  const active = isMenuEntryActive(item, pathname);
  const exactMatch = isEntryMatch(item, pathname);
  const normalizedPath = !hasChildren ? normalizeAdminPath(item.path) : undefined;

  // Auto-expand if active child
  useEffect(() => {
    if (hasChildren && active) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- sync expanded state with pathname changes
      setExpanded(true);
    }
  }, [pathname, hasChildren, active]);

  const itemClassName = cn(
    "relative flex h-[30px] w-full select-none items-center gap-2 rounded-sm px-2 text-left text-body text-muted-foreground transition-colors duration-fast hover:bg-surface-sunken hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
    exactMatch &&
      "bg-surface-2 font-medium text-foreground shadow-[inset_0_0_0_1px_hsl(var(--border))] hover:bg-surface-2",
    !exactMatch && active && "font-medium text-foreground",
    compact && "justify-center px-2"
  );

  const itemStyle = {
    paddingLeft:
      depth === 0 || compact ? "0.5rem" : `${depth * 0.75 + 0.5}rem`,
  };

  const innerContent = (
    <>
      {depth === 0 && (
        <Package
          className={cn(
            "h-4 w-4 shrink-0 text-subtle-foreground",
            active && "text-foreground"
          )}
          aria-hidden
        />
      )}
      {compact && depth > 0 ? (
        <span
          aria-hidden
          className="flex h-5 w-5 items-center justify-center rounded-sm border border-border bg-surface-sunken text-micro font-semibold text-muted-foreground"
        >
          {item.label?.charAt(0).toUpperCase()}
        </span>
      ) : (
        <span className="flex-1 truncate">{item.label}</span>
      )}
      {hasChildren && !compact && (
        <ChevronDown
          aria-hidden
          className={cn(
            "h-3.5 w-3.5 shrink-0 text-subtle-foreground transition-transform duration-fast",
            expanded && "rotate-180"
          )}
        />
      )}
    </>
  );

  return (
    <div>
      {!hasChildren && normalizedPath ? (
        <Link
          to={normalizedPath as any}
          onClick={() => onNavigate?.(normalizedPath)}
          aria-current={exactMatch ? "page" : undefined}
          className={itemClassName}
          style={itemStyle}
          title={compact ? item.label : undefined}
        >
          {innerContent}
        </Link>
      ) : (
        <button
          type="button"
          onClick={() => {
            if (hasChildren) {
              setExpanded((prev) => !prev);
            }
          }}
          aria-current={!hasChildren && exactMatch ? "page" : undefined}
          aria-expanded={hasChildren ? expanded : undefined}
          className={itemClassName}
          style={itemStyle}
          title={compact ? item.label : undefined}
        >
          {innerContent}
        </button>
      )}
      {hasChildren && expanded && !compact && (
        <div className="mt-0.5 space-y-0.5">
          {item.children.map((child: any, idx: number) => (
            <SidebarItem
              key={idx}
              item={child}
              depth={depth + 1}
              compact={compact}
              pathname={pathname}
              onNavigate={onNavigate}
            />
          ))}
        </div>
      )}
    </div>
  );
};
