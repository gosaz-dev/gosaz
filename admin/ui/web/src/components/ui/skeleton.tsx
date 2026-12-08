import { cn } from "@/lib/utils";

interface SkeletonProps extends React.HTMLAttributes<HTMLDivElement> {
  variant?: "text" | "circular" | "rectangular";
  width?: string | number;
  height?: string | number;
}

const HEIGHT_CLASS_RE = /\b(?:[a-z0-9-]+:)?h-(?:\[[^\]]+\]|[a-z0-9./]+)\b/;

export function Skeleton({
  className,
  variant = "text",
  width,
  height,
  style: propStyle,
  ...props
}: SkeletonProps) {
  const variantClasses = {
    text: "rounded-sm",
    circular: "rounded-full",
    rectangular: "rounded-lg",
  };

  const hasHeightClass = Boolean(className && HEIGHT_CLASS_RE.test(className));
  const defaultHeightClass =
    variant === "text" && height === undefined && !hasHeightClass
      ? "h-4"
      : undefined;

  const computedStyle: React.CSSProperties = {
    ...(width !== undefined ? { width } : {}),
    ...(height !== undefined ? { height } : {}),
    ...propStyle,
  };

  const hasStyle = Object.keys(computedStyle).length > 0;

  return (
    <div
      aria-hidden={props["aria-label"] ? undefined : true}
      className={cn(
        "animate-pulse bg-surface-sunken",
        variantClasses[variant],
        defaultHeightClass,
        className
      )}
      style={hasStyle ? computedStyle : undefined}
      {...props}
    />
  );
}

export function SkeletonCard() {
  return (
    <div className="rounded-lg border border-border-subtle bg-surface-2 p-canvas">
      <div className="flex items-center space-x-4">
        <Skeleton variant="circular" width={48} height={48} />
        <div className="flex-1 space-y-2">
          <Skeleton width="60%" height={16} />
          <Skeleton width="40%" height={12} />
        </div>
      </div>
      <div className="mt-4 space-y-3">
        <Skeleton width="100%" height={14} />
        <Skeleton width="80%" height={14} />
        <Skeleton width="90%" height={14} />
      </div>
    </div>
  );
}

export function SkeletonTable({
  rows = 5,
  cols = 4,
}: {
  rows?: number;
  cols?: number;
}) {
  return (
    <div className="rounded-lg border border-border-subtle bg-surface-2">
      <div className="border-b border-border-subtle">
        <div className="flex">
          {Array.from({ length: cols }).map((_, i) => (
            <div key={i} className="flex-1 p-4">
              <Skeleton width="80%" height={14} />
            </div>
          ))}
        </div>
      </div>
      <div>
        {Array.from({ length: rows }).map((_, rowI) => (
          <div
            key={rowI}
            className="flex border-b border-border-subtle last:border-0"
          >
            {Array.from({ length: cols }).map((_, colI) => (
              <div key={colI} className="flex-1 p-4">
                <Skeleton width={colI === 0 ? "60%" : "80%"} height={12} />
              </div>
            ))}
          </div>
        ))}
      </div>
    </div>
  );
}

export function SkeletonForm({ fields = 4 }: { fields?: number }) {
  return (
    <div className="space-y-6">
      {Array.from({ length: fields }).map((_, i) => (
        <div key={i} className="space-y-2">
          <Skeleton width={120} height={14} />
          <Skeleton width="100%" height={40} />
        </div>
      ))}
    </div>
  );
}

export function SkeletonList({ items = 4 }: { items?: number }) {
  return (
    <div className="space-y-3">
      {Array.from({ length: items }).map((_, i) => (
        <div
          key={i}
          className="flex items-center space-x-4 rounded-lg border border-border-subtle bg-surface-2 p-4"
        >
          <Skeleton variant="circular" width={40} height={40} />
          <div className="flex-1 space-y-2">
            <Skeleton width="40%" height={16} />
            <Skeleton width="60%" height={12} />
          </div>
        </div>
      ))}
    </div>
  );
}
