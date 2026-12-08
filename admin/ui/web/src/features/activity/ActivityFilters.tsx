import type { ModelListMetadata } from "../../api/types";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "../../components/ui/select";

const ANY_MODEL_VALUE = "__all__";

interface ActivityFiltersProps {
  models: ModelListMetadata[];
  selectedModel: string | undefined;
  totalCount: number;
  onModelChange: (nextModel: string) => void;
}

export function ActivityFilters({
  models,
  selectedModel,
  totalCount,
  onModelChange,
}: ActivityFiltersProps) {
  const hasSelectedInModels = Boolean(
    selectedModel && models.some((m) => m.name === selectedModel)
  );
  const selectValue = selectedModel ?? ANY_MODEL_VALUE;

  return (
    <div className="flex flex-wrap items-center justify-between gap-3">
      <div className="flex items-center gap-2">
        <label
          htmlFor="activity-model-filter"
          className="text-meta font-medium text-muted-foreground"
        >
          Model
        </label>
        <Select
          value={selectValue}
          onValueChange={(value) =>
            onModelChange(value === ANY_MODEL_VALUE ? "" : value)
          }
        >
          <SelectTrigger
            id="activity-model-filter"
            data-testid="activity-model-filter"
            aria-label="Model"
            className="h-command w-auto min-w-[10rem] px-3 text-body"
          >
            <SelectValue placeholder="Any model" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ANY_MODEL_VALUE}>Any model</SelectItem>
            {selectedModel && !hasSelectedInModels && (
              <SelectItem value={selectedModel}>{selectedModel}</SelectItem>
            )}
            {models.map((m) => (
              <SelectItem key={m.name} value={m.name}>
                {m.verbose_name_plural || m.verbose_name || m.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {totalCount > 0 && (
        <span className="font-mono text-meta tabular-nums text-subtle-foreground">
          {totalCount.toLocaleString()}{" "}
          {totalCount === 1 ? "entry" : "entries"}
        </span>
      )}
    </div>
  );
}
