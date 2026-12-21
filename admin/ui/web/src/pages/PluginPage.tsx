import { Link, useParams } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import AdminLayout from "../components/layout/AdminLayout";
import { SDUIRoot } from "../components/sdui/DynamicRenderer";
import { Button } from "../components/ui/button";
import { ErrorState } from "../components/ui/error-state";
import apiClient from "../api/client";
import {
  getApiErrorStatus,
  isRetryableError,
  parseApiError,
} from "../api/errors";
import { pathSegment } from "../lib/urlPath";

export default function PluginPage() {
  const { pluginId, pageId } = useParams({ strict: false }) as {
    pluginId?: string;
    pageId?: string;
  };

  const {
    data: pageComponent,
    isLoading,
    error,
    refetch,
  } = useQuery({
    queryKey: ["admin", "plugins", pluginId, "pages", pageId],
    queryFn: () =>
      apiClient.get(
        `/plugins/${pathSegment(pluginId ?? "")}/pages/${pathSegment(pageId ?? "")}`
      ),
    enabled: Boolean(pluginId && pageId),
  });

  if (isLoading) {
    return (
      <AdminLayout>
        <div
          className="flex min-h-96 items-center justify-center"
          role="status"
          aria-label="Loading plugin page"
        >
          <Loader2 className="h-8 w-8 animate-spin text-primary" aria-hidden />
        </div>
      </AdminLayout>
    );
  }

  if (error || !pageComponent) {
    const status = getApiErrorStatus(error);
    const backToDashboard = (
      <Button asChild variant="outline">
        <Link to="/">Back to dashboard</Link>
      </Button>
    );

    if (status === 404 || (!error && !pageComponent)) {
      const parsed404 = parseApiError(
        error,
        "The requested plugin page could not be found."
      );
      return (
        <AdminLayout>
          <ErrorState
            status={404}
            title="Plugin page not found"
            description={parsed404.message}
            action={backToDashboard}
          />
        </AdminLayout>
      );
    }

    if (status === 403) {
      const parsed403 = parseApiError(
        error,
        "You don't have permission to view this plugin page."
      );
      return (
        <AdminLayout>
          <ErrorState
            status={403}
            title="Permission denied"
            description={parsed403.message}
            action={backToDashboard}
          />
        </AdminLayout>
      );
    }

    const parsed = parseApiError(error, "Failed to load plugin page.");
    return (
      <AdminLayout>
        <ErrorState
          status={status}
          requestId={parsed.requestId}
          title="Could not load plugin page"
          description={parsed.message}
          action={
            isRetryableError(error) ? (
              <div className="flex flex-wrap items-center justify-center gap-2">
                <Button variant="outline" onClick={() => refetch()}>
                  Retry
                </Button>
                {backToDashboard}
              </div>
            ) : (
              backToDashboard
            )
          }
        />
      </AdminLayout>
    );
  }

  return (
    <AdminLayout>
      <SDUIRoot component={pageComponent} headingLevel="h1" />
    </AdminLayout>
  );
}
