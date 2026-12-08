import React, { useCallback, useEffect, useRef } from "react";
import * as Router from "@tanstack/react-router";
import { ConfirmationDialog } from "../../components/ui/confirmation-dialog";

interface NavigationBlockerProps {
  dirty: boolean;
  shouldBypassRef: React.MutableRefObject<boolean>;
}

const routerKeys = new Set(Object.keys(Router));
const hasRouterHooks =
  routerKeys.has("useBlocker") &&
  routerKeys.has("useRouter") &&
  typeof (Router as any).useBlocker === "function" &&
  typeof (Router as any).useRouter === "function";

class BlockerErrorBoundary extends React.Component<
  { children: React.ReactNode },
  { hasError: boolean }
> {
  state = { hasError: false };

  static getDerivedStateFromError() {
    return { hasError: true };
  }

  render() {
    if (this.state.hasError) return null;
    return this.props.children;
  }
}

function RouterBlockerInner({
  dirty,
  shouldBypassRef,
}: NavigationBlockerProps) {
  const dirtyRef = useRef(dirty);
  useEffect(() => {
    dirtyRef.current = dirty;
  }, [dirty]);

  // Keep a stable function reference across keystrokes so TanStack Router's
  // useBlocker effect does not tear down and re-register history.block on
  // every render.
  const shouldBlockFn = useCallback(
    () => !shouldBypassRef.current && dirtyRef.current,
    [shouldBypassRef]
  );

  const blocker = Router.useBlocker({
    shouldBlockFn,
    disabled: !dirty,
    enableBeforeUnload: false,
    withResolver: true,
  });

  return (
    <ConfirmationDialog
      open={blocker.status === "blocked"}
      onOpenChange={(open) => {
        if (!open && blocker.status === "blocked") {
          blocker.reset();
        }
      }}
      testId="exit-dialog"
      title="Unsaved Changes"
      description="You have unsaved changes. Are you sure you want to leave? Your changes will be lost."
      confirmLabel="Leave"
      variant="destructive"
      onConfirm={() => {
        if (blocker.status === "blocked") {
          blocker.proceed();
        }
      }}
    />
  );
}

function RouterAvailabilityCheck({
  dirty,
  shouldBypassRef,
}: NavigationBlockerProps) {
  const router = Router.useRouter({ warn: false });
  if (!router?.history) return null;
  return (
    <RouterBlockerInner dirty={dirty} shouldBypassRef={shouldBypassRef} />
  );
}

export function NavigationBlocker({
  dirty,
  shouldBypassRef,
}: NavigationBlockerProps) {
  useEffect(() => {
    if (!dirty) return;
    const handleBeforeUnload = (e: BeforeUnloadEvent) => {
      if (shouldBypassRef.current) return;
      e.preventDefault();
      e.returnValue = "";
    };
    window.addEventListener("beforeunload", handleBeforeUnload);
    return () => window.removeEventListener("beforeunload", handleBeforeUnload);
  }, [dirty, shouldBypassRef]);

  if (!hasRouterHooks) return null;

  return (
    <BlockerErrorBoundary>
      <RouterAvailabilityCheck
        dirty={dirty}
        shouldBypassRef={shouldBypassRef}
      />
    </BlockerErrorBoundary>
  );
}
