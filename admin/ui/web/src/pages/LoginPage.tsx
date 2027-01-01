import { useState } from "react";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { Database, Eye, EyeOff, History, Layers, Loader2, ShieldCheck } from "lucide-react";
import { adminAPI } from "../api/client";
import { formatApiError, parseApiError } from "../api/errors";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { safeRedirectPath, withAdminPrefix } from "../lib/admin-prefix";

const LOGIN_ERROR_ID = "login-error";

export function resolveLoginError(err: unknown): string {
  const errObj = err as {
    response?: {
      status?: number;
      data?: { error?: { message?: string }; detail?: string; message?: string; request_id?: string };
      headers?: Record<string, string>;
    };
  } | null;

  if (!errObj?.response) {
    return "Can't reach the server. Check your connection.";
  }

  const { status } = errObj.response;
  const parsed = parseApiError(err, "");
  if (parsed.message) {
    return formatApiError(parsed);
  }

  let fallback = "Invalid username or password";
  if (status === 400 || status === 401) {
    fallback = "Invalid username or password";
  } else if (status === 429) {
    fallback = "Too many attempts. Try again in a moment.";
  } else if (status === 503) {
    fallback = "Admin login is not configured on the server.";
  } else if (typeof status === "number" && status >= 500 && status <= 599) {
    fallback = "The server could not sign you in. Try again.";
  }
  return formatApiError({ message: fallback, requestId: parsed.requestId });
}

function resolveSiteTitle(): string {
  if (typeof document !== "undefined") {
    const metaTitle = document
      .querySelector('meta[name="gosaz-site-title"]')
      ?.getAttribute("content")
      ?.trim();
    if (metaTitle) return metaTitle;
  }
  return "Gosaz Admin";
}

export default function LoginPage() {
  const navigate = useNavigate();
  const search = useSearch({ strict: false }) as { redirect?: unknown } | undefined;
  const siteTitle = resolveSiteTitle();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const rawRedirect =
    typeof search?.redirect === "string"
      ? search.redirect
      : typeof window !== "undefined"
        ? new URLSearchParams(window.location.search).get("redirect")
        : null;

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError("");

    try {
      const response = await adminAPI.login({ username, password });
      localStorage.setItem("admin_token", response.token);
      const target = safeRedirectPath(rawRedirect);
      if (target.includes("?") || target.includes("#")) {
        navigate({ href: withAdminPrefix(target) } as any);
      } else {
        navigate({ to: target } as any);
      }
    } catch (err: unknown) {
      setError(resolveLoginError(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="grid min-h-screen grid-cols-1 bg-surface-1 md:grid-cols-[minmax(0,1fr)_minmax(0,1.08fr)]">
      {/* Left form column */}
      <main className="mx-auto flex w-full max-w-[440px] flex-col justify-center px-6 py-10">
        <div className="rounded-lg border border-border bg-surface-2 p-7 sm:p-8">
          <div className="mb-6 flex items-center gap-3">
            <div
              aria-hidden
              className="grid h-9 w-9 shrink-0 place-items-center rounded-md bg-foreground"
            >
              <svg viewBox="0 0 112 102" className="h-5 w-5">
                <path
                  className="fill-background"
                  d="M0 102V56a56 56 0 0 1 112 0v46H84V56a28 28 0 0 0-56 0v46Z"
                />
                <path className="fill-primary" d="M41 102V62a15 15 0 0 1 30 0v40Z" />
              </svg>
            </div>
            <div className="min-w-0 leading-tight">
              <span className="block truncate font-display text-ui font-bold text-foreground">
                {siteTitle}
              </span>
              <span className="block font-mono text-meta text-subtle-foreground">
                admin console
              </span>
            </div>
          </div>

          <div className="mb-6 space-y-1.5">
            <h1 className="font-display text-display font-semibold tracking-tight text-foreground">
              Sign in
            </h1>
            <p className="text-body text-muted-foreground">
              Use your staff account to access the admin console.
            </p>
          </div>

          <form onSubmit={handleLogin} className="grid gap-4">
            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="username"
                className="text-meta font-medium text-foreground"
              >
                Username
              </label>
              <Input
                id="username"
                data-testid="username-input"
                type="text"
                placeholder="admin"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                autoComplete="username"
                aria-describedby={error ? LOGIN_ERROR_ID : undefined}
                aria-invalid={error ? true : undefined}
                className="h-10"
                required
              />
            </div>

            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="password"
                className="text-meta font-medium text-foreground"
              >
                Password
              </label>
              <div className="relative">
                <Input
                  id="password"
                  data-testid="password-input"
                  type={showPassword ? "text" : "password"}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  autoComplete="current-password"
                  aria-describedby={error ? LOGIN_ERROR_ID : undefined}
                  aria-invalid={error ? true : undefined}
                  className="h-10 pr-10"
                  required
                />
                <button
                  type="button"
                  aria-label={showPassword ? "Hide password" : "Show password"}
                  aria-pressed={showPassword}
                  onClick={() => setShowPassword((v) => !v)}
                  className="absolute right-2 top-1/2 -translate-y-1/2 rounded-sm p-1.5 text-subtle-foreground transition-colors duration-fast hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  {showPassword ? (
                    <EyeOff className="h-4 w-4" aria-hidden />
                  ) : (
                    <Eye className="h-4 w-4" aria-hidden />
                  )}
                </button>
              </div>
            </div>

            {error && (
              <div
                id={LOGIN_ERROR_ID}
                role="alert"
                aria-live="assertive"
                className="rounded border border-danger/30 bg-danger-surface px-3 py-2 text-body font-medium text-danger"
              >
                {error}
              </div>
            )}

            <Button
              type="submit"
              data-testid="login-button"
              className="mt-1 h-10 w-full"
              disabled={loading}
            >
              {loading ? (
                <>
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" aria-hidden />
                  Signing in...
                </>
              ) : (
                "Sign in"
              )}
            </Button>
          </form>
        </div>
      </main>

      {/* Right Swiss architectural overview panel */}
      <aside
        aria-label="Admin overview"
        className="relative hidden flex-col justify-between overflow-hidden border-l border-border bg-nav p-10 lg:p-14 md:flex"
      >
        <svg
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 h-full w-full text-border/80"
        >
          <defs>
            <pattern
              id="login-grid-lines"
              width="40"
              height="40"
              patternUnits="userSpaceOnUse"
            >
              <path
                d="M 40 0 L 0 0 0 40"
                fill="none"
                stroke="currentColor"
                strokeWidth="0.75"
              />
            </pattern>
          </defs>
          <rect width="100%" height="100%" fill="url(#login-grid-lines)" />
        </svg>

        <div className="relative flex items-center justify-between">
          <span className="inline-flex items-center gap-2 rounded-sm border border-border bg-surface-2 px-2.5 py-1 font-mono text-micro uppercase tracking-wider text-muted-foreground">
            <span className="h-1.5 w-1.5 rounded-full bg-primary" aria-hidden />
            Schema-First Operations Console
          </span>
          <span className="font-mono text-meta text-subtle-foreground">
            gosaz
          </span>
        </div>

        <div className="relative my-auto max-w-lg space-y-6 py-8">
          <div className="space-y-3">
            <p className="font-display text-display font-semibold leading-tight tracking-tight text-foreground">
              Data operations built directly from your Go schema.
            </p>
            <p className="text-ui leading-relaxed text-muted-foreground">
              Every model you register shows up here with list views, saved filters,
              transactional actions, inline relations, and full audit history.
            </p>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div className="rounded-md border border-border bg-surface-2 p-3.5">
              <Database className="mb-2 h-4 w-4 text-primary" aria-hidden />
              <p className="text-body font-semibold text-foreground">Typed Models</p>
              <p className="mt-0.5 text-meta text-muted-foreground">
                Instant CRUD, filters, and relation inspectors.
              </p>
            </div>
            <div className="rounded-md border border-border bg-surface-2 p-3.5">
              <ShieldCheck className="mb-2 h-4 w-4 text-primary" aria-hidden />
              <p className="text-body font-semibold text-foreground">Guarded Actions</p>
              <p className="mt-0.5 text-meta text-muted-foreground">
                Permission-checked bulk workflows and confirmations.
              </p>
            </div>
            <div className="rounded-md border border-border bg-surface-2 p-3.5">
              <History className="mb-2 h-4 w-4 text-primary" aria-hidden />
              <p className="text-body font-semibold text-foreground">Audit Trail</p>
              <p className="mt-0.5 text-meta text-muted-foreground">
                Per-record diff logs and unified activity stream.
              </p>
            </div>
            <div className="rounded-md border border-border bg-surface-2 p-3.5">
              <Layers className="mb-2 h-4 w-4 text-primary" aria-hidden />
              <p className="text-body font-semibold text-foreground">Live Extensions</p>
              <p className="mt-0.5 text-meta text-muted-foreground">
                Server-driven analytics and custom operator workspaces.
              </p>
            </div>
          </div>
        </div>

        <footer className="relative flex items-center justify-between border-t border-border/80 pt-4 font-mono text-meta text-subtle-foreground">
          <span>gosaz admin</span>
          <span>keyboard-first · cmd+k</span>
        </footer>
      </aside>
    </div>
  );
}
