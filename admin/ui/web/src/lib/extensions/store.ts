export interface ExtensionFailure {
  name: string;
  version?: number;
  reason: "unsupported_version" | "import_failed" | "execution_failed";
  error: Error;
}

const EMPTY_FAILURES: readonly ExtensionFailure[] = Object.freeze([]);

let failuresSnapshot: readonly ExtensionFailure[] = EMPTY_FAILURES;
let bannerDismissed = false;
let activeExtensionLoads = 0;

const listeners = new Set<() => void>();

function notify(): void {
  listeners.forEach((listener) => listener());
}

export function subscribeExtensionStore(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function getExtensionFailuresSnapshot(): readonly ExtensionFailure[] {
  return failuresSnapshot;
}

export function isExtensionBannerDismissed(): boolean {
  return bannerDismissed;
}

export function dismissExtensionBanner(): void {
  if (bannerDismissed) return;
  bannerDismissed = true;
  notify();
}

export function isExtensionsLoadingSnapshot(): boolean {
  return activeExtensionLoads > 0;
}

export function beginExtensionLoad(): void {
  activeExtensionLoads += 1;
  notify();
}

export function endExtensionLoad(): void {
  activeExtensionLoads = Math.max(0, activeExtensionLoads - 1);
  notify();
}

export function recordExtensionFailure(failure: ExtensionFailure): void {
  failuresSnapshot = Object.freeze([...failuresSnapshot, failure]);
  bannerDismissed = false;
  notify();
}

export function resetExtensionStore(): void {
  failuresSnapshot = EMPTY_FAILURES;
  bannerDismissed = false;
  notify();
}
