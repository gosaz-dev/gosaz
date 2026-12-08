import React, { Component, type ErrorInfo, type ReactNode } from "react";
import { AlertCircle, RotateCcw } from "lucide-react";
import { Button } from "../../components/ui/button";

export interface ExtensionBoundaryProps {
  children?: ReactNode;
  fallback?: ReactNode | ((error: Error, reset: () => void) => ReactNode);
  extensionName?: string;
  componentName?: string;
  /** When this key changes (e.g., record id or route path), the boundary resets automatically. */
  resetKey?: unknown;
}

interface ExtensionBoundaryState {
  hasError: boolean;
  error: Error | null;
}

export class ExtensionBoundary extends Component<
  ExtensionBoundaryProps,
  ExtensionBoundaryState
> {
  constructor(props: ExtensionBoundaryProps) {
    super(props);
    this.state = { hasError: false, error: null };
  }

  static getDerivedStateFromError(error: Error): ExtensionBoundaryState {
    return { hasError: true, error };
  }

  componentDidCatch(error: Error, errorInfo: ErrorInfo) {
    console.error(
      `[ExtensionBoundary] Error in extension component${
        this.props.extensionName ? ` (${this.props.extensionName})` : ""
      }:`,
      error,
      errorInfo
    );
  }

  componentDidUpdate(prevProps: ExtensionBoundaryProps) {
    if (
      this.state.hasError &&
      !Object.is(prevProps.resetKey, this.props.resetKey)
    ) {
      this.setState({ hasError: false, error: null });
    }
  }

  handleReset = () => {
    this.setState({ hasError: false, error: null });
  };

  render() {
    if (this.state.hasError) {
      if (typeof this.props.fallback === "function") {
        return this.props.fallback(
          this.state.error || new Error("Unknown error"),
          this.handleReset
        );
      }
      if (this.props.fallback) {
        return this.props.fallback;
      }
      return (
        <div
          role="alert"
          data-testid="extension-error-fallback"
          className="flex flex-wrap items-start justify-between gap-3 rounded-lg border border-danger/30 bg-danger-surface p-4 text-body text-foreground"
        >
          <div className="min-w-0 flex-1">
            <div className="flex items-center gap-2 font-semibold text-danger">
              <AlertCircle className="h-4 w-4 shrink-0" aria-hidden />
              <span>
                Extension Component Error
                {this.props.extensionName
                  ? ` (${this.props.extensionName})`
                  : ""}
              </span>
            </div>
            <p className="mt-1 break-words text-meta text-muted-foreground">
              {this.state.error?.message ||
                "An error occurred while rendering this extension component."}
            </p>
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={this.handleReset}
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

export function withExtensionBoundary<P extends object>(
  Component: React.ComponentType<P>,
  options?: {
    extensionName?: string;
    componentName?: string;
    fallback?: ReactNode | ((error: Error, reset: () => void) => ReactNode);
  }
): React.FC<P> {
  const Wrapped: React.FC<P> = (props: P) => {
    const propsRecord = props as Record<string, unknown>;
    const resetKey =
      propsRecord?.resetKey ??
      propsRecord?.recordId ??
      propsRecord?.id ??
      undefined;

    return (
      <ExtensionBoundary {...options} resetKey={resetKey}>
        <Component {...props} />
      </ExtensionBoundary>
    );
  };
  const innerName =
    (typeof Component === "function" ||
      (typeof Component === "object" && Component !== null)) &&
    ("displayName" in Component || "name" in Component)
      ? Component.displayName || Component.name
      : undefined;
  Wrapped.displayName = `ExtensionBoundary(${innerName || "Component"})`;
  return Wrapped;
}
