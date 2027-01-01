import { useState } from "react";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { Moon, Sun, Monitor, Settings, X, RotateCcw } from "lucide-react";
import { useThemeStore, DEFAULT_THEME } from "@/store/themeStore";
import { primaries } from "@/lib/themes";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { cn } from "@/lib/utils";

const RADIUS_OPTIONS = [0, 0.25, 0.375, 0.5, 0.75, 1.0];

export function ThemeCustomizer() {
  const [isOpen, setIsOpen] = useState(false);
  const { theme, setTheme, primary, setPrimary, radius, setRadius, resetTheme } =
    useThemeStore();

  return (
    <Dialog open={isOpen} onOpenChange={setIsOpen}>
      <DialogTrigger asChild>
        <Button
          variant="ghost"
          size="icon"
          data-testid="theme-settings-trigger"
          aria-label="Open theme settings"
          title="Theme settings"
          className="text-muted-foreground hover:text-foreground"
        >
          <Settings className="h-4 w-4" aria-hidden />
        </Button>
      </DialogTrigger>

      <DialogPortal>
        <DialogOverlay className="fixed inset-0 z-50 bg-foreground/35" />
        <DialogPrimitive.Content
          data-testid="theme-settings"
          className="fixed inset-y-0 right-0 z-50 w-80 overflow-y-auto border-l border-border bg-surface-3 p-6 text-foreground shadow-dialog focus:outline-none"
        >
          {/* Header */}
          <div className="mb-6 flex items-center justify-between">
            <DialogTitle className="text-lead text-foreground">
              Theme Settings
            </DialogTitle>
            <DialogDescription className="sr-only">
              Customize theme mode, accent color, and corner radius.
            </DialogDescription>
            <DialogClose asChild>
              <Button
                variant="ghost"
                size="icon"
                aria-label="Close theme settings"
              >
                <X className="h-4 w-4" aria-hidden />
              </Button>
            </DialogClose>
          </div>

          {/* Mode */}
          <div className="mb-6">
            <h3 className="mb-3 text-ui font-medium text-foreground">Mode</h3>
            <div className="grid grid-cols-3 gap-2">
              <Button
                variant={theme === "light" ? "default" : "outline"}
                onClick={() => setTheme("light")}
                className="justify-start"
                aria-pressed={theme === "light"}
              >
                <Sun className="mr-2 h-4 w-4" aria-hidden /> Light
              </Button>
              <Button
                variant={theme === "dark" ? "default" : "outline"}
                onClick={() => setTheme("dark")}
                className="justify-start"
                aria-pressed={theme === "dark"}
              >
                <Moon className="mr-2 h-4 w-4" aria-hidden /> Dark
              </Button>
              <Button
                variant={theme === "system" ? "default" : "outline"}
                onClick={() => setTheme("system")}
                className="justify-start"
                aria-pressed={theme === "system"}
              >
                <Monitor className="mr-2 h-4 w-4" aria-hidden /> Auto
              </Button>
            </div>
          </div>

          {/* Colors */}
          <div className="mb-6">
            <h3 className="mb-3 text-ui font-medium text-foreground">Color</h3>
            <div className="grid grid-cols-2 gap-2">
              {primaries.map((p) => (
                <Button
                  key={p.name}
                  variant="outline"
                  className={cn(
                    "justify-start px-2",
                    primary === p.name && "border-primary ring-1 ring-primary"
                  )}
                  onClick={() => setPrimary(p.name)}
                  aria-pressed={primary === p.name}
                >
                  <span
                    aria-hidden
                    className="mr-2 h-4 w-4 shrink-0 rounded-full"
                    style={{ backgroundColor: `hsl(${p.active})` }}
                  />
                  <span className="text-meta">{p.label}</span>
                </Button>
              ))}
            </div>
          </div>

          {/* Radius */}
          <div className="mb-6">
            <h3 className="mb-3 text-ui font-medium text-foreground">
              Corner radius
            </h3>
            <div
              className="grid grid-cols-6 gap-2"
              role="group"
              aria-label="Corner radius"
            >
              {RADIUS_OPTIONS.map((r) => (
                <Button
                  key={r}
                  variant="outline"
                  size="sm"
                  data-testid={`radius-${r}`}
                  className={cn(
                    "font-mono tabular-nums",
                    radius === r && "border-primary ring-1 ring-primary"
                  )}
                  onClick={() => setRadius(r)}
                  aria-pressed={radius === r}
                  title={`${r}rem`}
                >
                  {r}
                </Button>
              ))}
            </div>
            <p className="mt-2 text-meta text-muted-foreground">
              Radius in rem units. Current:{" "}
              <span className="font-mono tabular-nums">{radius}rem</span>.
            </p>
          </div>

          <Button
            variant="ghost"
            className="w-full gap-2 text-muted-foreground hover:text-foreground"
            onClick={() => resetTheme()}
            title="Reset to defaults"
          >
            <RotateCcw className="h-4 w-4" aria-hidden />
            Reset to defaults ({DEFAULT_THEME.theme}, {DEFAULT_THEME.primary},{" "}
            {DEFAULT_THEME.radius}rem)
          </Button>
        </DialogPrimitive.Content>
      </DialogPortal>
    </Dialog>
  );
}
