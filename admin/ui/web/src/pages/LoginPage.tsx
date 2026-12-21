import { useState } from "react";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { Eye, EyeOff, Loader2 } from "lucide-react";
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
    <div className="grid min-h-screen grid-cols-1 bg-surface-1 md:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]">
      {/* Left form column */}
      <main className="mx-auto flex w-full max-w-[420px] flex-col justify-center gap-6 px-6 py-10">
        <div className="flex items-center gap-2.5">
          <div
            aria-hidden
            className="grid h-8 w-8 shrink-0 place-items-center rounded-sm bg-foreground"
          >
            <svg
              viewBox="0 0 24 24"
              className="h-4 w-4 fill-none stroke-primary"
              strokeWidth="2.2"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <path d="M5 20V6l7-3 7 3v14M5 11h14M9 20v-5h6v5" />
            </svg>
          </div>
          <div className="min-w-0 leading-tight">
            <span className="block truncate font-display text-ui font-bold text-foreground">
              {siteTitle}
            </span>
            <span className="block font-mono text-meta text-subtle-foreground">
              admin
            </span>
          </div>
        </div>

        <div className="space-y-1.5">
          <h1 className="font-display text-display text-foreground">Sign in</h1>
          <p className="text-body text-muted-foreground">
            Use your staff account to access the admin console.
          </p>
        </div>

        <form onSubmit={handleLogin} className="grid gap-4">
          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="username"
              className="text-body font-medium text-foreground"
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
              required
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="password"
              className="text-body font-medium text-foreground"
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
                className="pr-10"
                required
              />
              <button
                type="button"
                aria-label={showPassword ? "Hide password" : "Show password"}
                aria-pressed={showPassword}
                onClick={() => setShowPassword((v) => !v)}
                className="absolute right-2 top-1/2 -translate-y-1/2 rounded-sm p-1 text-subtle-foreground transition-colors duration-fast hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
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
            className="h-10 w-full"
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
      </main>

      {/* Quiet right brand panel */}
      <aside
        aria-label="Admin overview"
        className="relative hidden items-end overflow-hidden border-l border-border bg-nav p-10 md:flex"
      >
        <svg
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 h-full w-full text-border-strong"
        >
          <defs>
            <pattern
              id="login-grid-dots"
              width="28"
              height="28"
              patternUnits="userSpaceOnUse"
            >
              <circle cx="14" cy="14" r="1" fill="currentColor" />
            </pattern>
            <pattern
              id="login-grid-accent"
              width="112"
              height="112"
              patternUnits="userSpaceOnUse"
            >
              <rect
                x="53"
                y="53"
                width="6"
                height="6"
                rx="1"
                className="fill-primary/25"
              />
            </pattern>
          </defs>
          <rect width="100%" height="100%" fill="url(#login-grid-dots)" />
          <rect width="100%" height="100%" fill="url(#login-grid-accent)" />
        </svg>

        <blockquote className="relative m-0 max-w-[42ch] font-display text-lead font-medium leading-snug text-foreground">
          Every model you register shows up here with list, search, filters,
          forms and history.
          <span className="mt-2.5 block font-mono text-meta font-normal text-subtle-foreground">
            gosaz admin
          </span>
        </blockquote>
      </aside>
    </div>
  );
}
