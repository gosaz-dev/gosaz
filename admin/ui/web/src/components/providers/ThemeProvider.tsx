import { useEffect } from "react"
import { useThemeStore } from "@/store/themeStore"
import { primaries } from "@/lib/themes"

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const { theme, resolvedTheme, primary, radius } = useThemeStore()

  // Handle Dark Mode (resolved: "system" follows the OS preference)
  useEffect(() => {
    const root = window.document.documentElement
    root.classList.remove("light", "dark")
    root.classList.add(resolvedTheme)
  }, [resolvedTheme])

  // Handle Primary Color and Radius
  useEffect(() => {
    const root = window.document.documentElement
    const primaryColor = primaries.find((p) => p.name === primary)

    if (primaryColor) {
      const cssVars = resolvedTheme === "dark" ? primaryColor.cssVars.dark : primaryColor.cssVars.light
      Object.entries(cssVars).forEach(([key, value]) => {
        root.style.setProperty(key, value)
      })
    }

    const cappedControlRadius = Math.min(radius, 0.5)
    root.style.setProperty("--radius", `${cappedControlRadius}rem`)
    root.style.setProperty("--radius-sm", `${Math.max(0, Math.min(radius * 0.65, 0.35))}rem`)
    root.style.setProperty("--radius-lg", `${Math.min(radius * 1.35, 0.875)}rem`)
    root.style.setProperty("--radius-control", `${cappedControlRadius}rem`)
  }, [theme, resolvedTheme, primary, radius])

  return <>{children}</>
}
