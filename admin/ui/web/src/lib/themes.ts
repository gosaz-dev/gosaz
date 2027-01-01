export type Theme = "light" | "dark" | "system"

export const info = {
  name: "Gosaz Admin",
  version: "1.0.0",
}

export const primaries = [
  {
    name: "cobalt",
    label: "Cobalt (Default)",
    active: "221 83% 53%",
    cssVars: {
      light: {
        "--primary": "221 83% 53%",
        "--primary-foreground": "0 0% 100%",
        "--ring": "221 83% 53%",
        "--primary-soft": "214 95% 94%",
        "--primary-ink": "224 76% 42%",
      },
      dark: {
        "--primary": "217 91% 62%",
        "--primary-foreground": "222 47% 9%",
        "--ring": "217 91% 62%",
        "--primary-soft": "221 56% 16%",
        "--primary-ink": "213 94% 76%",
      },
    },
  },
  {
    name: "iris",
    label: "Iris (Indigo)",
    active: "243 75% 58%",
    cssVars: {
      light: {
        "--primary": "243 75% 58%",
        "--primary-foreground": "240 100% 99%",
        "--ring": "243 75% 58%",
        "--primary-soft": "243 85% 95%",
        "--primary-ink": "243 68% 45%",
      },
      dark: {
        "--primary": "244 80% 70%",
        "--primary-foreground": "245 50% 12%",
        "--ring": "244 80% 70%",
        "--primary-soft": "244 45% 18%",
        "--primary-ink": "244 90% 80%",
      },
    },
  },
  {
    name: "ember",
    label: "Ember",
    active: "17 88.3% 40.4%",
    cssVars: {
      light: {
        "--primary": "17 88.3% 40.4%",
        "--primary-foreground": "0 0% 100%",
        "--ring": "17 88.3% 40.4%",
        "--primary-soft": "22 78.6% 94.5%",
        "--primary-ink": "15 79.1% 33.7%",
      },
      dark: {
        "--primary": "19 100% 62%",
        "--primary-foreground": "22 86.2% 5.7%",
        "--ring": "19 100% 62%",
        "--primary-soft": "21 43.3% 14%",
        "--primary-ink": "20 100% 71%",
      },
    },
  },
  {
    name: "violet",
    label: "Violet",
    active: "262.1 83.3% 57.8%",
    cssVars: {
      light: {
        "--primary": "262.1 83.3% 57.8%",
        "--primary-foreground": "210 40% 98%",
        "--ring": "262.1 83.3% 57.8%",
        "--primary-soft": "262 85% 95%",
        "--primary-ink": "262 72% 45%",
      },
      dark: {
        "--primary": "263.4 78% 66%",
        "--primary-foreground": "263 50% 10%",
        "--ring": "263.4 78% 66%",
        "--primary-soft": "263 45% 18%",
        "--primary-ink": "263 88% 80%",
      },
    },
  },
  {
    name: "green",
    label: "Emerald",
    active: "152 69% 31%",
    cssVars: {
      light: {
        "--primary": "152 69% 31%",
        "--primary-foreground": "0 0% 100%",
        "--ring": "152 69% 31%",
        "--primary-soft": "150 55% 94%",
        "--primary-ink": "152 72% 24%",
      },
      dark: {
        "--primary": "152 60% 52%",
        "--primary-foreground": "152 70% 8%",
        "--ring": "152 60% 52%",
        "--primary-soft": "152 45% 14%",
        "--primary-ink": "152 72% 70%",
      },
    },
  },
  {
    name: "red",
    label: "Rose",
    active: "346.8 77.2% 49.8%",
    cssVars: {
      light: {
        "--primary": "346.8 77.2% 49.8%",
        "--primary-foreground": "0 0% 100%",
        "--ring": "346.8 77.2% 49.8%",
        "--primary-soft": "346 85% 95%",
        "--primary-ink": "346 76% 40%",
      },
      dark: {
        "--primary": "346.8 82% 64%",
        "--primary-foreground": "346 60% 10%",
        "--ring": "346.8 82% 64%",
        "--primary-soft": "346 45% 16%",
        "--primary-ink": "346 90% 78%",
      },
    },
  },
]
