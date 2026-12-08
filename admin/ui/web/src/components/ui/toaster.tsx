import { Toaster as SonnerToaster } from "sonner";
import { AlertCircle, AlertTriangle, CheckCircle2, Info } from "lucide-react";
import { useThemeStore } from "@/store/themeStore";

export function Toaster() {
  const resolvedTheme = useThemeStore((state) => state.resolvedTheme);

  return (
    <SonnerToaster
      theme={resolvedTheme}
      position="bottom-right"
      closeButton
      icons={{
        success: (
          <span className="mt-0.5 inline-flex shrink-0 items-center text-success">
            <CheckCircle2 className="h-4 w-4" aria-hidden />
            <span className="sr-only">Success: </span>
          </span>
        ),
        error: (
          <span className="mt-0.5 inline-flex shrink-0 items-center text-danger">
            <AlertCircle className="h-4 w-4" aria-hidden />
            <span className="sr-only">Error: </span>
          </span>
        ),
        warning: (
          <span className="mt-0.5 inline-flex shrink-0 items-center text-warning">
            <AlertTriangle className="h-4 w-4" aria-hidden />
            <span className="sr-only">Warning: </span>
          </span>
        ),
        info: (
          <span className="mt-0.5 inline-flex shrink-0 items-center text-info">
            <Info className="h-4 w-4" aria-hidden />
            <span className="sr-only">Info: </span>
          </span>
        ),
      }}
      toastOptions={{
        unstyled: true,
        classNames: {
          toast:
            "group flex w-full items-start gap-2.5 rounded border border-border bg-surface-3 p-3.5 text-ui text-foreground shadow-overlay",
          title: "text-body font-semibold text-foreground",
          description: "text-meta font-normal text-muted-foreground",
          actionButton:
            "rounded-sm bg-primary px-2.5 py-1 text-meta font-medium text-primary-foreground transition-colors duration-fast hover:bg-primary/90",
          cancelButton:
            "rounded-sm border border-border bg-surface-sunken px-2.5 py-1 text-meta font-medium text-foreground transition-colors duration-fast hover:bg-surface-2",
          closeButton:
            "rounded-sm border border-border bg-surface-3 text-muted-foreground transition-colors duration-fast hover:bg-surface-sunken hover:text-foreground",
          error: "border-danger/40 bg-surface-3 text-foreground",
          success: "border-success/40 bg-surface-3 text-foreground",
          warning: "border-warning/40 bg-surface-3 text-foreground",
          info: "border-info/40 bg-surface-3 text-foreground",
        },
      }}
    />
  );
}
