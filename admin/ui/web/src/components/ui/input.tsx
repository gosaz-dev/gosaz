import * as React from "react"

import { cn } from "@/lib/utils"

export interface InputProps
  extends React.InputHTMLAttributes<HTMLInputElement> {}

const Input = React.forwardRef<HTMLInputElement, InputProps>(
  ({ className, type, ...props }, ref) => {
    return (
      <input
        type={type}
className={cn(
    "flex h-9 w-full rounded border border-border-strong bg-surface-2 px-3 py-1 text-ui text-foreground transition-colors file:border-0 file:bg-transparent file:text-sm file:font-medium file:text-foreground placeholder:text-subtle-foreground focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/25 read-only:cursor-default read-only:border-border-subtle read-only:bg-surface-sunken/70 read-only:text-foreground/80 disabled:cursor-not-allowed disabled:border-border-subtle disabled:bg-surface-sunken/60 disabled:opacity-65",
    className
  )}
        ref={ref}
        {...props}
      />
    )
  }
)
Input.displayName = "Input"

export { Input }
