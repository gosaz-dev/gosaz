import React, { Component, Suspense, useState, type ErrorInfo, type ReactNode } from "react";
import { AlertCircle, ArrowUpRight, ChevronRight, RotateCcw } from "lucide-react";
import { toast } from "sonner";
import { Card, CardHeader, CardTitle, CardContent } from "../ui/card";
import { Button } from "../ui/button";
import { Skeleton } from "../ui/skeleton";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "../ui/tooltip";
import { StatTile } from "../widgets/stat-tile";
import { cn } from "../../lib/utils";
import { widgetRegistry } from "../../lib/widgets";
import { safeRedirectPath, withAdminPrefix } from "../../lib/admin-prefix";
import apiClient from "../../api/client";
import { formatApiErrorMessage } from "../../api/errors";

// recharts is heavy (~113 kB gzipped) and only needed for chart widgets, so the
// SDUI ChartWidget is loaded lazily to keep it out of the initial bundle.
const LazyChartWidget = React.lazy(() =>
  import("./widgets/ChartWidget").then((m) => ({ default: m.ChartWidget }))
);

function LazyChartWidgetWithFallback(
  props: React.ComponentProps<typeof LazyChartWidget>
) {
  return (
    <Suspense fallback={<Skeleton className="h-[280px] w-full" />}>
      <LazyChartWidget {...props} />
    </Suspense>
  );
}

// Static Tailwind lookup tables so every responsive grid/span utility is present
// in the CSS build (D-01). Below `md`, grids collapse to a single column.
const MD_COL_SPAN_CLASSES: Record<number, string> = {
  1: "col-span-full md:col-span-1",
  2: "col-span-full md:col-span-2",
  3: "col-span-full md:col-span-3",
  4: "col-span-full md:col-span-4",
  5: "col-span-full md:col-span-5",
  6: "col-span-full md:col-span-6",
  7: "col-span-full md:col-span-7",
  8: "col-span-full md:col-span-8",
  9: "col-span-full md:col-span-9",
  10: "col-span-full md:col-span-10",
  11: "col-span-full md:col-span-11",
  12: "col-span-full md:col-span-12",
};

const MD_ROW_SPAN_CLASSES: Record<number, string> = {
  1: "md:row-span-1",
  2: "md:row-span-2",
  3: "md:row-span-3",
  4: "md:row-span-4",
  5: "md:row-span-5",
  6: "md:row-span-6",
  7: "md:row-span-7",
  8: "md:row-span-8",
  9: "md:row-span-9",
  10: "md:row-span-10",
  11: "md:row-span-11",
  12: "md:row-span-12",
};

const MD_GRID_COLS_CLASSES: Record<number, string> = {
  1: "grid-cols-1",
  2: "grid-cols-1 md:grid-cols-2",
  3: "grid-cols-1 md:grid-cols-3",
  4: "grid-cols-1 md:grid-cols-4",
  5: "grid-cols-1 md:grid-cols-5",
  6: "grid-cols-1 md:grid-cols-6",
  7: "grid-cols-1 md:grid-cols-7",
  8: "grid-cols-1 md:grid-cols-8",
  9: "grid-cols-1 md:grid-cols-9",
  10: "grid-cols-1 md:grid-cols-10",
  11: "grid-cols-1 md:grid-cols-11",
  12: "grid-cols-1 md:grid-cols-12",
};

const GRID_GAP_CLASSES: Record<number, string> = {
  0: "gap-0",
  1: "gap-1",
  2: "gap-2",
  3: "gap-3",
  4: "gap-4",
  5: "gap-5",
  6: "gap-6",
  8: "gap-8",
  10: "gap-10",
  12: "gap-12",
};

const SAFE_PADDING_MAP: Record<string, string> = {
  none: "p-0",
  sm: "p-2",
  md: "p-4",
  lg: "p-6",
  "p-0": "p-0",
  "p-1": "p-1",
  "p-2": "p-2",
  "p-3": "p-3",
  "p-4": "p-4",
  "p-5": "p-5",
  "p-6": "p-6",
  "p-8": "p-8",
  "p-canvas": "p-canvas",
  "px-2": "px-2",
  "px-4": "px-4",
  "px-6": "px-6",
  "py-2": "py-2",
  "py-4": "py-4",
  "py-6": "py-6",
};

const SAFE_MARGIN_MAP: Record<string, string> = {
  none: "m-0",
  sm: "m-2",
  md: "m-4",
  lg: "m-6",
  "m-0": "m-0",
  "m-2": "m-2",
  "m-4": "m-4",
  "m-6": "m-6",
  "mx-auto": "mx-auto",
  "my-2": "my-2",
  "my-4": "my-4",
  "my-6": "my-6",
  "mt-2": "mt-2",
  "mt-4": "mt-4",
  "mt-6": "mt-6",
  "mb-2": "mb-2",
  "mb-4": "mb-4",
  "mb-6": "mb-6",
};

const SAFE_ALIGN_MAP: Record<string, string> = {
  start: "items-start",
  center: "items-center",
  end: "items-end",
  stretch: "items-stretch",
};

const SAFE_JUSTIFY_MAP: Record<string, string> = {
  start: "justify-start",
  center: "justify-center",
  end: "justify-end",
  between: "justify-between",
};

function clampSpan(value: number): number {
  return Math.min(12, Math.max(1, Math.round(value)));
}

export interface LayoutConfig {
  col_span?: number;
  row_span?: number;
  align?: string;
  justify?: string;
  padding?: string;
  margin?: string;
  class_name?: string;
}

export interface ComponentData {
  type: string;
  id?: string;
  props?: Record<string, any>;
  children?: ComponentData[];
  layout?: LayoutConfig;
}

interface SDUINodeErrorBoundaryProps {
  nodeType: string;
  children: ReactNode;
}

interface SDUINodeErrorBoundaryState {
  hasError: boolean;
  error: Error | null;
}

class SDUINodeErrorBoundary extends Component<
  SDUINodeErrorBoundaryProps,
  SDUINodeErrorBoundaryState
> {
  constructor(props: SDUINodeErrorBoundaryProps) {
    super(props);
    this.state = { hasError: false, error: null };
  }

  static getDerivedStateFromError(error: Error): SDUINodeErrorBoundaryState {
    return { hasError: true, error };
  }

  componentDidCatch(error: Error, errorInfo: ErrorInfo) {
    console.error(`[SDUI] Error rendering "${this.props.nodeType}":`, error, errorInfo);
  }

  handleRetry = () => {
    this.setState({ hasError: false, error: null });
  };

  render() {
    if (this.state.hasError) {
      return (
        <div
          role="alert"
          data-testid="sdui-node-error"
          className="flex flex-wrap items-start justify-between gap-3 rounded-lg border border-danger/30 bg-danger-surface px-4 py-3 text-body text-foreground"
        >
          <div className="flex min-w-0 items-start gap-2.5">
            <AlertCircle
              className="mt-0.5 h-4 w-4 shrink-0 text-danger"
              aria-hidden
            />
            <div className="min-w-0 space-y-0.5">
              <p className="font-semibold text-foreground">
                Widget failed to render ({this.props.nodeType})
              </p>
              <p className="break-words text-meta text-muted-foreground">
                {this.state.error?.message || "Unexpected rendering error."}
              </p>
            </div>
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={this.handleRetry}
            className="shrink-0"
          >
            <RotateCcw className="mr-1.5 h-3.5 w-3.5" aria-hidden />
            Retry
          </Button>
        </div>
      );
    }

    return this.props.children;
  }
}

// Registry Context
const ComponentRegistryContext = React.createContext<
  Record<string, React.ComponentType<any>>
>({});

const HeadingLevelContext = React.createContext<"h1" | "h2">("h2");

export const useComponentRegistry = () =>
  React.useContext(ComponentRegistryContext);

// Dynamic Renderer
export const DynamicRenderer: React.FC<{ component: ComponentData }> = ({
  component,
}) => {
  const registry = useComponentRegistry();
  if (!component || typeof component.type !== "string") {
    return null;
  }

  const Component = Object.hasOwn(registry, component.type)
    ? registry[component.type]
    : undefined;
  const Widget = Component ? undefined : widgetRegistry.get(component.type);

  if (!Component && !Widget) {
    console.warn(`Unknown component type: ${component.type}`);
    return null;
  }

  // Apply only mapped, safe static layout classes (never arbitrary server strings)
  const layoutClasses: string[] = [];

  if (component.layout) {
    if (
      typeof component.layout.col_span === "number" &&
      Number.isFinite(component.layout.col_span)
    ) {
      layoutClasses.push(MD_COL_SPAN_CLASSES[clampSpan(component.layout.col_span)]);
    }
    if (
      typeof component.layout.row_span === "number" &&
      Number.isFinite(component.layout.row_span)
    ) {
      layoutClasses.push(MD_ROW_SPAN_CLASSES[clampSpan(component.layout.row_span)]);
    }
    if (
      typeof component.layout.padding === "string" &&
      Object.hasOwn(SAFE_PADDING_MAP, component.layout.padding)
    ) {
      layoutClasses.push(SAFE_PADDING_MAP[component.layout.padding]);
    }
    if (
      typeof component.layout.margin === "string" &&
      Object.hasOwn(SAFE_MARGIN_MAP, component.layout.margin)
    ) {
      layoutClasses.push(SAFE_MARGIN_MAP[component.layout.margin]);
    }
    if (
      typeof component.layout.align === "string" &&
      Object.hasOwn(SAFE_ALIGN_MAP, component.layout.align)
    ) {
      layoutClasses.push(SAFE_ALIGN_MAP[component.layout.align]);
    }
    if (
      typeof component.layout.justify === "string" &&
      Object.hasOwn(SAFE_JUSTIFY_MAP, component.layout.justify)
    ) {
      layoutClasses.push(SAFE_JUSTIFY_MAP[component.layout.justify]);
    }
  }

  return (
    <div className={cn("min-w-0", layoutClasses)}>
      <SDUINodeErrorBoundary nodeType={component.type}>
        {Component ? (
          <Component {...component.props} id={component.id}>
            {Array.isArray(component.children)
              ? component.children.map((child, index) => (
                  <DynamicRenderer key={child?.id || index} component={child} />
                ))
              : null}
          </Component>
        ) : (
          Widget &&
          React.createElement(Widget, {
            data: component.props?.data,
            config: {
              id: component.id ?? "",
              type: component.type,
              title: component.props?.title ?? component.type,
              params: component.props,
            },
          })
        )}
      </SDUINodeErrorBoundary>
    </div>
  );
};

// --- Basic Components ---

const SDPage: React.FC<any> = ({ title, children }) => {
  const headingLevel = React.useContext(HeadingLevelContext);
  return (
    <div className="space-y-6">
      {title &&
        (headingLevel === "h1" ? (
          <h1 className="font-display text-title text-foreground">{title}</h1>
        ) : (
          <h2 className="font-display text-title text-foreground">{title}</h2>
        ))}
      {children}
    </div>
  );
};

const SDCard: React.FC<any> = ({ title, children }) => (
  <Card className="h-full border-border bg-surface-2">
    {title && (
      <CardHeader className="border-b border-border-subtle px-5 py-3.5">
        <CardTitle className="text-ui font-semibold text-foreground">
          {title}
        </CardTitle>
      </CardHeader>
    )}
    <CardContent className="space-y-2.5 p-5">{children}</CardContent>
  </Card>
);

const SDGrid: React.FC<any> = ({ columns = 1, gap = 4, children }) => {
  const colsNum =
    typeof columns === "number" && Number.isFinite(columns)
      ? clampSpan(columns)
      : 1;
  const gapClass =
    typeof gap === "number" && Object.hasOwn(GRID_GAP_CLASSES, gap)
      ? GRID_GAP_CLASSES[gap]
      : "gap-4";

  return (
    <div className={cn("grid", MD_GRID_COLS_CLASSES[colsNum], gapClass)}>
      {children}
    </div>
  );
};

const SDText: React.FC<any> = ({ content, text }) => (
  <p className="break-words text-body text-muted-foreground">
    {content ?? text}
  </p>
);

type ParsedButtonAction =
  | { kind: "link"; href: string; external: boolean }
  | {
      kind: "api";
      model: string;
      actionName: string;
      ids: (string | number)[];
      params?: Record<string, unknown>;
    }
  | { kind: "unconfigured" };

function parseSafeHref(raw: unknown): { href: string; external: boolean } | null {
  if (typeof raw !== "string") return null;
  const trimmed = raw.trim();
  if (!trimmed) return null;
  if (trimmed.startsWith("/")) {
    const safe = safeRedirectPath(trimmed);
    // safeRedirectPath falls back to "/" for anything unsafe; drop those links.
    if (safe === "/" && trimmed !== "/") return null;
    return { href: withAdminPrefix(safe), external: false };
  }
  try {
    const parsed = new URL(trimmed);
    if (parsed.protocol === "http:" || parsed.protocol === "https:") {
      return { href: parsed.toString(), external: true };
    }
  } catch {
    return null;
  }
  return null;
}

function resolveButtonAction(action: unknown, hrefProp: unknown): ParsedButtonAction {
  const fromHref = parseSafeHref(hrefProp);
  if (fromHref) {
    return { kind: "link", ...fromHref };
  }

  if (typeof action === "string") {
    const fromAction = parseSafeHref(action);
    if (fromAction) {
      return { kind: "link", ...fromAction };
    }
    return { kind: "unconfigured" };
  }

  if (action && typeof action === "object") {
    const obj = action as Record<string, unknown>;
    const linkTarget = parseSafeHref(obj.href ?? obj.url ?? obj.to);
    if (linkTarget) {
      return { kind: "link", ...linkTarget };
    }
    if (
      obj.type === "api" &&
      typeof obj.model === "string" &&
      obj.model.trim() !== "" &&
      typeof obj.action === "string" &&
      obj.action.trim() !== ""
    ) {
      return {
        kind: "api",
        model: obj.model.trim(),
        actionName: obj.action.trim(),
        ids: Array.isArray(obj.ids)
          ? obj.ids.filter(
              (id): id is string | number =>
                typeof id === "string" || typeof id === "number"
            )
          : [],
        params:
          obj.params && typeof obj.params === "object"
            ? (obj.params as Record<string, unknown>)
            : undefined,
      };
    }
  }

  return { kind: "unconfigured" };
}

const SDButton: React.FC<any> = ({
  label,
  action,
  href,
  variant = "outline",
}) => {
  const [pending, setPending] = useState(false);
  const resolved = resolveButtonAction(action, href);

  if (resolved.kind === "link") {
    return (
      <Button
        asChild
        variant={variant}
        size="sm"
        className="h-9 w-full justify-between px-3 text-body font-medium"
      >
        <a
          href={resolved.href}
          target={resolved.external ? "_blank" : undefined}
          rel={resolved.external ? "noopener noreferrer" : undefined}
        >
          <span className="truncate">{label}</span>
          {resolved.external ? (
            <ArrowUpRight className="h-3.5 w-3.5 shrink-0 text-subtle-foreground" aria-hidden />
          ) : (
            <ChevronRight className="h-3.5 w-3.5 shrink-0 text-subtle-foreground" aria-hidden />
          )}
        </a>
      </Button>
    );
  }

  if (resolved.kind === "api") {
    const handleApiAction = async () => {
      setPending(true);
      try {
        const res = await apiClient.executeAction(
          resolved.model,
          resolved.actionName,
          { ids: resolved.ids, params: resolved.params }
        );
        toast.success(res?.message || "Action completed");
      } catch (err) {
        toast.error(formatApiErrorMessage(err, "Action failed"));
      } finally {
        setPending(false);
      }
    };

    return (
      <Button
        type="button"
        variant={variant}
        disabled={pending}
        onClick={handleApiAction}
      >
        {label}
      </Button>
    );
  }

  return (
    <TooltipProvider>
      <Tooltip>
        <TooltipTrigger asChild>
          <span className="inline-flex">
            <Button type="button" variant={variant} disabled>
              {label}
            </Button>
          </span>
        </TooltipTrigger>
        <TooltipContent>Action not configured</TooltipContent>
      </Tooltip>
    </TooltipProvider>
  );
};

const SDStats: React.FC<any> = ({ label, value, change }) => {
  let delta: number | undefined;
  let description: string | undefined;

  if (typeof change === "number" && Number.isFinite(change)) {
    delta = change;
  } else if (typeof change === "string" && change.trim() !== "") {
    const trimmed = change.trim();
    const pctMatch = trimmed.match(/^([+-]?\d+(?:\.\d+)?)%$/);
    if (pctMatch) {
      delta = Number(pctMatch[1]);
    } else {
      description = trimmed;
    }
  }

  return (
    <StatTile
      label={typeof label === "string" ? label : ""}
      value={value !== undefined && value !== null ? String(value) : "—"}
      delta={delta}
      description={description}
    />
  );
};

// Default Registry
export const defaultRegistry: Record<string, React.ComponentType<any>> = {
  page: SDPage,
  card: SDCard,
  grid: SDGrid,
  text: SDText,
  button: SDButton,
  stats: SDStats,
  chart: LazyChartWidgetWithFallback,
  container: ({ children }) => <div>{children}</div>,
};

export const SDUIRoot: React.FC<{
  component: ComponentData;
  registry?: Record<string, React.ComponentType<any>>;
  headingLevel?: "h1" | "h2";
}> = ({ component, registry = defaultRegistry, headingLevel = "h2" }) => (
  <HeadingLevelContext.Provider value={headingLevel}>
    <ComponentRegistryContext.Provider value={registry}>
      <DynamicRenderer component={component} />
    </ComponentRegistryContext.Provider>
  </HeadingLevelContext.Provider>
);
