import { useMemo, useState } from "react";
import { Link } from "@tanstack/react-router";
import { Layers, Loader2, Plus } from "lucide-react";
import AdminLayout from "../components/layout/AdminLayout";
import { useConfig, useMetadata } from "../api/hooks/adminHooks";
import { getApiErrorStatus, parseApiError } from "../api/errors";
import { SDUIRoot } from "../components/sdui/DynamicRenderer";
import { Button } from "../components/ui/button";
import { ErrorState } from "../components/ui/error-state";
import { StatTile } from "../components/widgets/stat-tile";
import { RecentActivityPanel } from "../features/dashboard/RecentActivityPanel";
import { ModelsPanel } from "../features/dashboard/ModelsPanel";
import { cn } from "../lib/utils";

type SearchWindow = Window & {
  __gosazOpenSearch?: () => void;
};

function openCommandPalette() {
  (window as SearchWindow).__gosazOpenSearch?.();
}

function getKpiGridClass(tileCount: number): string {
  switch (tileCount) {
    case 2:
      return "grid-cols-2";
    case 3:
      return "grid-cols-2 sm:grid-cols-3";
    case 4:
      return "grid-cols-2 lg:grid-cols-4";
    case 5:
      return "grid-cols-2 sm:grid-cols-3 lg:grid-cols-5";
    default:
      return "grid-cols-2 lg:grid-cols-4";
  }
}

export default function DashboardPage() {
  const {
    data: config,
    isLoading: configLoading,
    error: configError,
    refetch: refetchConfig,
  } = useConfig();
  const {
    data: metadata,
    isLoading: metaLoading,
    error: metaError,
    refetch: refetchMeta,
  } = useMetadata();

  const [modelSearch, setModelSearch] = useState("");

  const models = useMemo(() => metadata?.models ?? [], [metadata?.models]);

  const totalRecords = useMemo(
    () => models.reduce((acc, m) => acc + (m.count || 0), 0),
    [models]
  );

  const topModels = useMemo(
    () =>
      [...models]
        .sort(
          (a, b) =>
            (b.count || 0) - (a.count || 0) ||
            (a.verbose_name_plural || a.name || "").localeCompare(
              b.verbose_name_plural || b.name || ""
            )
        )
        .slice(0, 4),
    [models]
  );

  const todayLabel = useMemo(
    () =>
      new Intl.DateTimeFormat(undefined, {
        weekday: "long",
        month: "long",
        day: "numeric",
      }).format(new Date()),
    []
  );

  if (configLoading || metaLoading) {
    return (
      <AdminLayout>
        <div
          className="flex h-96 flex-col items-center justify-center gap-3"
          role="status"
          aria-label="Loading dashboard"
        >
          <Loader2
            className="h-7 w-7 animate-spin text-primary"
            aria-hidden
          />
          <p className="text-ui text-muted-foreground">
            Loading administrative environment...
          </p>
        </div>
      </AdminLayout>
    );
  }

  if (configError) {
    const parsedError = parseApiError(
      configError,
      "Failed to load admin system configuration. Please check backend service status."
    );
    return (
      <AdminLayout>
        <ErrorState
          status={getApiErrorStatus(configError)}
          requestId={parsedError.requestId}
          title="Configuration Error"
          description={parsedError.message}
          action={
            typeof refetchConfig === "function" ? (
              <Button
                variant="outline"
                size="sm"
                onClick={() => refetchConfig()}
              >
                Retry
              </Button>
            ) : undefined
          }
        />
      </AdminLayout>
    );
  }

  if (metaError && !metadata) {
    const parsedError = parseApiError(
      metaError,
      "Failed to load registered models and metadata. Please check backend service status."
    );
    return (
      <AdminLayout>
        <ErrorState
          status={getApiErrorStatus(metaError)}
          requestId={parsedError.requestId}
          title="Metadata Error"
          description={parsedError.message}
          action={
            typeof refetchMeta === "function" ? (
              <Button
                variant="outline"
                size="sm"
                onClick={() => refetchMeta()}
              >
                Retry
              </Button>
            ) : undefined
          }
        />
      </AdminLayout>
    );
  }

  const pageTitle =
    config?.site_title || config?.title || "Dashboard";
  const dashboardConfig = config?.dashboard;
  const hasCustomDashboard = Boolean(dashboardConfig?.Layout);
  const kpiTileCount = topModels.length + 1;

  return (
    <AdminLayout>
      <div className="mx-auto max-w-page space-y-6 pb-12">
        <header className="flex flex-wrap items-end justify-between gap-4 border-b border-border-subtle pb-5">
          <div className="min-w-0 flex-1 space-y-1">
            <p className="text-micro uppercase tracking-[0.08em] text-subtle-foreground">
              {todayLabel}
            </p>
            <h1 className="font-display text-display font-semibold tracking-tight text-foreground">
              {pageTitle}
            </h1>
            <p className="max-w-2xl text-ui text-muted-foreground">
              {dashboardConfig?.Title && dashboardConfig.Title !== pageTitle && dashboardConfig.Title !== "Dashboard"
                ? dashboardConfig.Title
                : "Overview of registered models, record volume, and recent activity."}
            </p>
          </div>
          <div className="flex shrink-0 items-center gap-2">
            <Button
              type="button"
              variant="default"
              size="sm"
              data-testid="dashboard-create-button"
              className="h-8 gap-1.5 px-3 text-body font-medium"
              onClick={openCommandPalette}
            >
              <Plus className="h-3.5 w-3.5" aria-hidden />
              Create…
            </Button>
          </div>
        </header>

        {/* Promote app-configured executive dashboard widgets above the fold */}
        {hasCustomDashboard && dashboardConfig?.Layout && (
          <section aria-label="Configured dashboard widgets" className="space-y-4">
            <SDUIRoot component={dashboardConfig.Layout} />
          </section>
        )}

        <section aria-label="Key metrics" className="space-y-2.5">
          {hasCustomDashboard && (
            <p className="text-micro uppercase tracking-[0.08em] text-subtle-foreground">
              Model volume
            </p>
          )}
          <div className={cn("grid gap-3", getKpiGridClass(kpiTileCount))}>
            {topModels.map((model) => (
              <Link
                key={model.name}
                to="/$model"
                params={{ model: model.name }}
                className="block rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                <StatTile
                  label={model.verbose_name_plural || model.verbose_name || model.name}
                  value={(model.count ?? 0).toLocaleString()}
                  description={model.count === 1 ? "record" : "records"}
                  className="h-full"
                />
              </Link>
            ))}
            <StatTile
              label="Total records"
              value={totalRecords.toLocaleString()}
              description={`${models.length} ${models.length === 1 ? "model" : "models"}`}
              icon={Layers}
            />
          </div>
        </section>

        <div className="grid grid-cols-1 items-start gap-4 lg:grid-cols-12">
          <div className="min-w-0 lg:col-span-7">
            <RecentActivityPanel />
          </div>
          <div className="min-w-0 lg:col-span-5">
            <ModelsPanel
              models={models}
              config={config}
              search={modelSearch}
              onSearchChange={setModelSearch}
            />
          </div>
        </div>
      </div>
    </AdminLayout>
  );
}
