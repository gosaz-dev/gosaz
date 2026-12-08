import {
  GOSAZ_ADMIN_API_VERSION,
  createScopedExtensionAPI,
} from "./api";
import {
  beginExtensionLoad,
  dismissExtensionBanner,
  endExtensionLoad,
  getExtensionFailuresSnapshot,
  isExtensionBannerDismissed,
  isExtensionsLoadingSnapshot,
  recordExtensionFailure,
  resetExtensionStore,
  subscribeExtensionStore,
  type ExtensionFailure,
} from "./store";
import type { MetadataResponse, ExtensionMetadata } from "../../api/types";

export type { ExtensionFailure };

export const EXTENSION_SETUP_TIMEOUT_MS = 10_000;

function withTimeout<T>(
  promise: Promise<T>,
  ms: number,
  message: string
): Promise<T> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const timeoutPromise = new Promise<never>((_, reject) => {
    timer = setTimeout(() => {
      reject(new Error(message));
    }, ms);
  });
  return Promise.race([promise, timeoutPromise]).finally(() => {
    if (timer !== undefined) {
      clearTimeout(timer);
    }
  });
}

// Extensions that have already finished loading or failed (never re-run on navigation)
const attemptedExtensions = new Set<string>();
// Single in-flight promise per extension name so concurrent loadExtensions calls deduplicate
const inFlightByName = new Map<string, Promise<void>>();

export function subscribeExtensionLoader(listener: () => void): () => void {
  return subscribeExtensionStore(listener);
}

export function isExtensionsLoading(): boolean {
  return isExtensionsLoadingSnapshot();
}

export function getExtensionFailuresSnapshotRef(): readonly ExtensionFailure[] {
  return getExtensionFailuresSnapshot();
}

export function getExtensionFailures(): ExtensionFailure[] {
  return [...getExtensionFailuresSnapshot()];
}

export { isExtensionBannerDismissed, dismissExtensionBanner };

export function clearExtensionFailures(): void {
  attemptedExtensions.clear();
  inFlightByName.clear();
  resetExtensionStore();
}

async function loadSingleExtension(ext: ExtensionMetadata): Promise<void> {
  const name = ext.name;

  // Check version compatibility
  if (ext.version !== GOSAZ_ADMIN_API_VERSION) {
    const err = new Error(
      `Extension "${name}" specifies unsupported API version ${ext.version} (supported version: ${GOSAZ_ADMIN_API_VERSION})`
    );
    console.warn(`[ExtensionLoader] ${err.message}`);
    attemptedExtensions.add(name);
    recordExtensionFailure({
      name,
      version: ext.version,
      reason: "unsupported_version",
      error: err,
    });
    return;
  }

  let mod: unknown;
  try {
    mod = await withTimeout(
      import(/* @vite-ignore */ ext.entry),
      EXTENSION_SETUP_TIMEOUT_MS,
      `Extension "${name}" import did not finish within ${EXTENSION_SETUP_TIMEOUT_MS / 1000}s`
    );
  } catch (err: unknown) {
    const errorObj = err instanceof Error ? err : new Error(String(err));
    console.error(`[ExtensionLoader] Failed to import extension "${name}":`, errorObj);
    attemptedExtensions.add(name);
    recordExtensionFailure({
      name,
      version: ext.version,
      reason: "import_failed",
      error: errorObj,
    });
    return;
  }

  const scopedApi = createScopedExtensionAPI(name);
  try {
    const modRecord = mod as {
      default?: (api: typeof scopedApi) => unknown;
      init?: (api: typeof scopedApi) => unknown;
    } | null;

    const timeoutMessage = `Extension "${name}" setup did not finish within ${EXTENSION_SETUP_TIMEOUT_MS / 1000}s`;
    if (typeof modRecord?.default === "function") {
      await withTimeout(
        Promise.resolve(modRecord.default(scopedApi)),
        EXTENSION_SETUP_TIMEOUT_MS,
        timeoutMessage
      );
      attemptedExtensions.add(name);
    } else if (typeof modRecord?.init === "function") {
      await withTimeout(
        Promise.resolve(modRecord.init(scopedApi)),
        EXTENSION_SETUP_TIMEOUT_MS,
        timeoutMessage
      );
      attemptedExtensions.add(name);
    } else {
      throw new Error(
        `Extension "${name}" loaded from "${ext.entry}" does not provide a default export function`
      );
    }
  } catch (err: unknown) {
    const errorObj = err instanceof Error ? err : new Error(String(err));
    console.error(
      `[ExtensionLoader] Failed to initialize extension "${name}":`,
      errorObj
    );
    attemptedExtensions.add(name);
    recordExtensionFailure({
      name,
      version: ext.version,
      reason: "execution_failed",
      error: errorObj,
    });
  }
}

/**
 * Loads registered admin extensions from metadata.
 * Idempotent: deduplicates concurrent loads and never re-runs already-loaded or failed extensions.
 * Fails safely: records and logs failures, never throws.
 */
export async function loadExtensions(
  meta?:
    | (MetadataResponse & { extensions?: ExtensionMetadata[] })
    | { extensions?: ExtensionMetadata[] }
    | null
): Promise<ExtensionFailure[]> {
  if (!meta || !meta.extensions || !Array.isArray(meta.extensions)) {
    return getExtensionFailures();
  }

  const tasks: Promise<void>[] = [];
  let startedNewWork = false;

  for (const ext of meta.extensions) {
    if (!ext || typeof ext.name !== "string" || ext.name.trim() === "") {
      continue;
    }

    if (attemptedExtensions.has(ext.name)) {
      continue;
    }

    const existing = inFlightByName.get(ext.name);
    if (existing) {
      tasks.push(existing);
      continue;
    }

    startedNewWork = true;
    const task = loadSingleExtension(ext).finally(() => {
      inFlightByName.delete(ext.name);
    });
    inFlightByName.set(ext.name, task);
    tasks.push(task);
  }

  if (tasks.length === 0) {
    return getExtensionFailures();
  }

  if (startedNewWork) {
    beginExtensionLoad();
  }
  try {
    await Promise.all(tasks);
  } finally {
    if (startedNewWork) {
      endExtensionLoad();
    }
  }

  return getExtensionFailures();
}
