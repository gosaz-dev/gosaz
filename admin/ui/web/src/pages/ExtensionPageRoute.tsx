import { useSyncExternalStore } from "react";
import { Link, useLocation, useParams } from "@tanstack/react-router";
import { Loader2 } from "lucide-react";
import AdminLayout from "../components/layout/AdminLayout";
import { Button } from "../components/ui/button";
import { ErrorState } from "../components/ui/error-state";
import { useModels } from "../api/hooks/adminHooks";
import {
  getPageRegistryVersion,
  getRegisteredPage,
  subscribePageRegistry,
} from "../lib/extensions/api";
import {
  isExtensionsLoading,
  subscribeExtensionLoader,
} from "../lib/extensions/loader";

export default function ExtensionPageRoute() {
  const location = useLocation();
  const params = useParams({ strict: false }) as Record<string, string | undefined>;

  useSyncExternalStore(subscribePageRegistry, getPageRegistryVersion);
  const extensionsLoading = useSyncExternalStore(
    subscribeExtensionLoader,
    isExtensionsLoading
  );
  const { isLoading: modelsLoading } = useModels();

  const page =
    getRegisteredPage(location.pathname) ||
    (params?._splat ? getRegisteredPage(params._splat) : undefined);

  if (page) {
    const Component = page.component;

    return (
      <AdminLayout>
        <Component />
      </AdminLayout>
    );
  }

  if (modelsLoading || extensionsLoading) {
    return (
      <AdminLayout>
        <div
          className="flex min-h-96 flex-col items-center justify-center gap-3"
          role="status"
          aria-label="Loading extension page"
        >
          <Loader2 className="h-8 w-8 animate-spin text-primary" aria-hidden />
          <p className="text-ui text-muted-foreground">Loading extension…</p>
        </div>
      </AdminLayout>
    );
  }

  return (
    <AdminLayout>
      <ErrorState
        status={404}
        title="Extension Page Not Found"
        description={`No extension page is registered at ${location.pathname}.`}
        action={
          <Button asChild variant="outline">
            <Link to="/">Back to dashboard</Link>
          </Button>
        }
      />
    </AdminLayout>
  );
}
