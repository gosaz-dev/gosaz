import React from "react";
import { AlertTriangle, FileQuestion, type LucideIcon } from "lucide-react";
import { cn } from "@/lib/utils";

export interface ErrorStateProps
  extends Omit<React.HTMLAttributes<HTMLDivElement>, "title"> {
  title: React.ReactNode;
  description?: React.ReactNode;
  status?: number;
  requestId?: string;
  action?: React.ReactNode;
  headingLevel?: "h1" | "h2";
  icon?: LucideIcon;
}

export const ErrorState = React.forwardRef<HTMLDivElement, ErrorStateProps>(
  (
    {
      title,
      description,
      status,
      requestId,
      action,
      headingLevel = "h1",
      icon,
      className,
      ...props
    },
    ref
  ) => {
    const isNotFound = status === 404;
    const Icon = icon ?? (isNotFound ? FileQuestion : AlertTriangle);
    const Heading = headingLevel;

    return (
      <div
        ref={ref}
        role="alert"
        className={cn(
          "flex min-h-96 flex-col items-center justify-center gap-3 px-canvas py-12 text-center",
          className
        )}
        {...props}
      >
        <div
          className={cn(
            "flex h-10 w-10 items-center justify-center rounded-lg border border-border-subtle",
            isNotFound
              ? "bg-surface-sunken text-muted-foreground"
              : "bg-danger-surface text-danger"
          )}
        >
          <Icon className="h-5 w-5" aria-hidden />
        </div>
        {status !== undefined && (
          <p className="font-mono text-micro uppercase tabular-nums text-subtle-foreground">
            HTTP {status}
          </p>
        )}
        <Heading className="font-display text-title text-foreground">
          {title}
        </Heading>
        {description && (
          <p className="max-w-md text-ui text-muted-foreground">
            {description}
          </p>
        )}
        {requestId && (
          <p className="font-mono text-meta tabular-nums text-subtle-foreground">
            Request ID: {requestId}
          </p>
        )}
        {action && <div className="pt-1">{action}</div>}
      </div>
    );
  }
);
ErrorState.displayName = "ErrorState";
