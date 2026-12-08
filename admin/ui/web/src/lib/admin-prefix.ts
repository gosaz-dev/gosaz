export const DEFAULT_PREFIX = "/admin";

declare global {
  interface Window {
    __gosazAssetUrl?: (filename: string) => string;
  }
}

/**
 * Normalizes mount prefix:
 * null/undefined -> DEFAULT_PREFIX; "" or "/" -> ""; ensure leading "/", strip trailing "/"
 */
export function normalizePrefix(p: string | null | undefined): string {
  if (p === null || p === undefined) {
    return DEFAULT_PREFIX;
  }
  const trimmed = p.trim();
  if (trimmed === "" || trimmed === "/") {
    return "";
  }
  let normalized = trimmed;
  if (!normalized.startsWith("/")) {
    normalized = "/" + normalized;
  }
  normalized = normalized.replace(/\/+$/, "");
  if (normalized === "") {
    return "";
  }
  return normalized;
}

/**
 * Reads meta[name="gosaz-admin-prefix"]; if the tag exists use its content (even ""),
 * otherwise DEFAULT_PREFIX; always normalizePrefix.
 */
export function getAdminPrefix(
  doc: Document = typeof document !== "undefined" ? document : (undefined as unknown as Document)
): string {
  if (!doc) {
    return DEFAULT_PREFIX;
  }
  const meta = doc.querySelector('meta[name="gosaz-admin-prefix"]');
  if (meta) {
    const content = meta.getAttribute("content");
    return normalizePrefix(content ?? "");
  }
  return DEFAULT_PREFIX;
}

/**
 * If prefix === "" return path; if path === prefix return "/";
 * if path starts with prefix + "/" return path.slice(prefix.length); else return path
 */
export function stripAdminPrefix(path: string, prefix = getAdminPrefix()): string {
  const normPrefix = normalizePrefix(prefix);
  if (normPrefix === "") return path;
  if (path === normPrefix) return "/";
  if (path.startsWith(normPrefix + "/")) return path.slice(normPrefix.length);
  return path;
}

/**
 * Joins prefix + path with exactly one "/"
 */
export function withAdminPrefix(path: string, prefix = getAdminPrefix()): string {
  const p = normalizePrefix(prefix);
  const cleanPath = path.startsWith("/") ? path : `/${path}`;
  if (!p) {
    return cleanPath;
  }
  return `${p}${cleanPath}`;
}

function hasControlChars(value: string): boolean {
  for (let i = 0; i < value.length; i++) {
    const code = value.charCodeAt(i);
    if (code < 0x20 || code === 0x7f) {
      return true;
    }
  }
  return false;
}

/**
 * Validates a post-login return path. Accepts only an admin-relative path that
 * starts with a single "/" (rejecting protocol-relative "//", backslash "/\",
 * absolute URLs, "javascript:", control characters, and the login route itself).
 * Returns "/" for any unsafe or empty input.
 */
export function safeRedirectPath(raw: string | null | undefined): string {
  if (typeof raw !== "string" || !raw.startsWith("/")) {
    return "/";
  }
  if (raw.startsWith("//") || raw.startsWith("/\\")) {
    return "/";
  }
  if (hasControlChars(raw) || raw.split(/[?#]/, 1)[0].includes("\\")) {
    return "/";
  }
  try {
    const parsed = new URL(raw, "http://gosaz.local");
    if (parsed.origin !== "http://gosaz.local") {
      return "/";
    }
    // Dot segments can collapse "/a/..//evil.com" into "//evil.com".
    if (parsed.pathname.startsWith("//") || parsed.pathname.startsWith("/\\")) {
      return "/";
    }
    if (parsed.pathname === "/login" || parsed.pathname.startsWith("/login/")) {
      return "/";
    }
    return `${parsed.pathname}${parsed.search}${parsed.hash}`;
  } catch {
    return "/";
  }
}

/**
 * Builds the full (prefix-aware) login URL with a validated ?redirect= query
 * parameter derived from the current browser pathname and search string.
 */
export function buildLoginRedirectUrl(
  currentPathname: string,
  currentSearch = "",
  prefix = getAdminPrefix()
): string {
  const relativePath = stripAdminPrefix(currentPathname, prefix);
  const safeTarget = safeRedirectPath(`${relativePath}${currentSearch}`);
  const loginPath = withAdminPrefix("/login", prefix);
  return `${loginPath}?redirect=${encodeURIComponent(safeTarget)}`;
}

/**
 * Returns the asset URL for a given filename relative to the admin mount prefix.
 * Used by renderBuiltUrl at runtime.
 */
export function assetUrl(filename: string): string {
  const cleanFilename = filename.startsWith("/") ? filename.slice(1) : filename;
  return withAdminPrefix("/" + cleanFilename);
}

if (typeof window !== "undefined") {
  (window as unknown as { __gosazAssetUrl?: (f: string) => string }).__gosazAssetUrl = assetUrl;
}
