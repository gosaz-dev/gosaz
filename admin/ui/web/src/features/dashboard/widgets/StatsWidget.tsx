import type { WidgetProps } from "../../../lib/widgets";
import { ArrowDownRight, ArrowUpRight, Minus } from "lucide-react";
import { ModelIcon } from "../../../components/ModelIcon";
import { StatusBadge } from "../../../components/ui/status-badge";

export default function StatsWidget({ config }: WidgetProps) {
  const { value, trend, icon } = config.params || {};
  const trendText =
    trend !== undefined && trend !== null ? String(trend).trim() : "";
  const isNegative = trendText.startsWith("-");
  const isZero =
    trendText === "0" || trendText === "0%" || trendText === "0.0%";
  const tone = isNegative ? "danger" : isZero ? "neutral" : "success";
  const directionLabel = isNegative
    ? "decrease"
    : isZero
      ? "no change"
      : "increase";

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center justify-between gap-2">
        <div className="font-mono text-display font-medium tabular-nums text-foreground">
          {value !== undefined && value !== null ? String(value) : "—"}
        </div>
        {typeof icon === "string" && icon.trim() !== "" && (
          <div className="rounded-lg border border-border-subtle bg-surface-sunken p-2 text-muted-foreground">
            <ModelIcon name={icon} className="h-4 w-4" />
          </div>
        )}
      </div>
      {trendText !== "" && (
        <StatusBadge tone={tone} className="w-fit">
          {isNegative ? (
            <ArrowDownRight className="h-3 w-3" aria-hidden />
          ) : isZero ? (
            <Minus className="h-3 w-3" aria-hidden />
          ) : (
            <ArrowUpRight className="h-3 w-3" aria-hidden />
          )}
          <span className="sr-only">{directionLabel}</span>
          <span className="font-mono tabular-nums">{trendText}</span>
        </StatusBadge>
      )}
    </div>
  );
}
