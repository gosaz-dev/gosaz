import { useState, useSyncExternalStore } from "react";
import { AlertTriangle, X } from "lucide-react";
import {
  dismissExtensionBanner,
  getExtensionFailuresSnapshotRef,
  isExtensionBannerDismissed,
  subscribeExtensionLoader,
  type ExtensionFailure,
} from "./loader";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "../../components/ui/tooltip";
import { cn } from "../utils";

export interface ExtensionErrorBannerProps {
  failures?: ExtensionFailure[];
  onDismiss?: () => void;
  className?: string;
}

export function ExtensionErrorBanner({
  failures: propFailures,
  onDismiss,
  className,
}: ExtensionErrorBannerProps) {
  const [localDismissed, setLocalDismissed] = useState(false);

  const storeFailures = useSyncExternalStore(
    subscribeExtensionLoader,
    getExtensionFailuresSnapshotRef,
    getExtensionFailuresSnapshotRef
  );
  const storeDismissed = useSyncExternalStore(
    subscribeExtensionLoader,
    isExtensionBannerDismissed,
    isExtensionBannerDismissed
  );

  const isControlled = propFailures !== undefined;
  const failures = isControlled ? propFailures : storeFailures;
  const dismissed = isControlled ? localDismissed : storeDismissed;

  if (dismissed || !failures || failures.length === 0) {
    return null;
  }

  const failedNames = Array.from(new Set(failures.map((f) => f.name)));

  const handleDismiss = () => {
    if (isControlled) {
      setLocalDismissed(true);
    } else {
      dismissExtensionBanner();
    }
    onDismiss?.();
  };

  return (
    <div
      role="alert"
      data-testid="extension-error-banner"
      className={cn(
        "flex items-start justify-between gap-3 rounded-lg border border-warning/30 bg-warning-surface p-4 text-body text-foreground",
        className
      )}
    >
      <div className="flex min-w-0 items-start gap-3">
        <AlertTriangle
          className="mt-0.5 h-5 w-5 shrink-0 text-warning"
          aria-hidden
        />
        <div className="min-w-0 space-y-1">
          <p className="font-semibold text-foreground">
            Some extensions failed to load
          </p>
          <p className="break-words text-meta leading-relaxed text-muted-foreground">
            The following extension{failedNames.length > 1 ? "s" : ""} could not
            be initialized:{" "}
            <span className="font-medium text-foreground">
              {failedNames.join(", ")}
            </span>
            . The rest of the admin interface remains fully functional.
          </p>
        </div>
      </div>
      <TooltipProvider>
        <Tooltip>
          <TooltipTrigger asChild>
            <button
              type="button"
              onClick={handleDismiss}
              className="shrink-0 rounded-sm p-1 text-muted-foreground transition-colors duration-fast hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              aria-label="Dismiss extension error banner"
            >
              <X className="h-4 w-4" aria-hidden />
            </button>
          </TooltipTrigger>
          <TooltipContent>Dismiss</TooltipContent>
        </Tooltip>
      </TooltipProvider>
    </div>
  );
}

export default ExtensionErrorBanner;
