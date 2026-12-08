import * as React from "react";
import { Link, useNavigate, useParams, useLocation } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { cn } from "../../lib/utils";
import type { ModelListMetadata } from "../../api/types";

export interface BreadcrumbItem {
  label: string;
  path?: string;
  icon?: React.ReactNode;
  action?: () => void;
}

export interface BreadcrumbsProps {
  model?: string;
  modelLabel?: string;
  models?: ModelListMetadata[];
  mode?: "list" | "create" | "edit" | "detail";
  customItems?: BreadcrumbItem[];
  className?: string;
}

const NON_FINAL_CRUMB_CLASS =
  "inline-flex min-w-0 max-w-[8rem] sm:max-w-[12rem] items-center gap-1.5 rounded-sm px-1 py-0.5 text-subtle-foreground transition-colors duration-fast hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring";

export function Breadcrumbs({
  model: propModel,
  modelLabel: propModelLabel,
  models,
  mode: propMode,
  customItems,
  className,
}: BreadcrumbsProps) {
  const params = useParams({ strict: false }) as Record<string, string>;
  const location = useLocation();

  const model = propModel || params?.model;
  const matchedModel = model
    ? models?.find((item) => item.name === model)
    : undefined;
  const modelLabel =
    propModelLabel ||
    matchedModel?.verbose_name_plural ||
    (model ? model.charAt(0).toUpperCase() + model.slice(1) : undefined);

  const pathname = location?.pathname || "";

  const derivedMode: "list" | "create" | "edit" | "detail" = (() => {
    if (propMode) return propMode;
    if (pathname.endsWith("/create") || pathname.endsWith("/new")) return "create";
    if (pathname.endsWith("/view")) return "detail";
    if (params?.id) return "edit";
    return "list";
  })();

  const getModeLabel = (m: string) => {
    switch (m) {
      case "create":
        return "Create";
      case "edit":
        return "Edit";
      case "detail":
        return "View";
      default:
        return "";
    }
  };

  const buildBreadcrumbs = (): BreadcrumbItem[] => {
    if (customItems) return customItems;

    const items: BreadcrumbItem[] = [
      {
        label: "Home",
        path: "/",
      },
    ];

    if (model) {
      const isList = derivedMode === "list";
      items.push({
        label: modelLabel || model,
        path: isList ? undefined : `/${model}`,
      });

      if (!isList) {
        items.push({
          label: getModeLabel(derivedMode),
        });
      }
    } else if (pathname === "/registry" || pathname.startsWith("/registry/")) {
      items.push({ label: "Schema" });
    } else if (pathname === "/activity" || pathname.startsWith("/activity/")) {
      items.push({ label: "Activity" });
    } else if (pathname === "/style-guide") {
      items.push({ label: "Design System" });
    } else if (pathname === "/form-playground") {
      items.push({ label: "Form Playground" });
    }

    return items;
  };

  const breadcrumbs = buildBreadcrumbs();

  return (
    <nav
      aria-label="Breadcrumbs"
      className={cn(
        "flex min-w-0 items-center gap-1.5 overflow-hidden whitespace-nowrap text-body text-subtle-foreground",
        className
      )}
    >
      {breadcrumbs.map((item, index) => {
        const isLast = index === breadcrumbs.length - 1;

        return (
          <div
            key={`${item.label}-${index}`}
            className={cn(
              "flex min-w-0 items-center gap-1.5",
              isLast ? "shrink-0" : "shrink"
            )}
          >
            {index > 0 && (
              <ChevronRight
                className="h-3.5 w-3.5 shrink-0 text-subtle-foreground"
                aria-hidden
              />
            )}
            {isLast || (!item.path && !item.action) ? (
              <span
                aria-current={isLast ? "page" : undefined}
                className={cn(
                  "flex min-w-0 items-center gap-1.5 truncate",
                  isLast
                    ? "font-medium text-foreground"
                    : "max-w-[8rem] sm:max-w-[12rem]"
                )}
              >
                {item.icon}
                <span className="truncate">{item.label}</span>
              </span>
            ) : item.action ? (
              <button
                type="button"
                className={NON_FINAL_CRUMB_CLASS}
                onClick={item.action}
              >
                {item.icon}
                <span className="truncate">{item.label}</span>
              </button>
            ) : (
              <Link
                to={item.path as any}
                className={NON_FINAL_CRUMB_CLASS}
              >
                {item.icon}
                <span className="truncate">{item.label}</span>
              </Link>
            )}
          </div>
        );
      })}
    </nav>
  );
}

// Hook for programmatic breadcrumbs
export function useBreadcrumbs() {
  const navigate = useNavigate();

  const setBreadcrumb = (items: BreadcrumbItem[]) => {
    console.log("Breadcrumbs set:", items);
  };

  const navigateTo = (path: string) => {
    navigate({ to: path } as any);
  };

  return {
    setBreadcrumb,
    navigateTo,
  };
}
