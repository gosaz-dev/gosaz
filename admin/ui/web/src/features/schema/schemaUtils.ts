import type { FieldMetadata, ModelListMetadata } from "../../api/types";

export type FieldMetadataWithExtras = FieldMetadata & {
  unique?: boolean;
  primary?: boolean;
  primary_key?: boolean;
};

export type ModelListWithGroup = ModelListMetadata & {
  group?: string;
  app?: string;
};

export interface ConfigModelGroup {
  label?: string;
  name?: string;
  app?: string;
  models?: string[];
  model_names?: string[];
  modelNames?: string[];
}

export interface ConfigWithGroups {
  model_groups?: ConfigModelGroup[] | Record<string, string[]>;
  modelGroups?: ConfigModelGroup[] | Record<string, string[]>;
  model_groups_by_app?: ConfigModelGroup[] | Record<string, string[]>;
}

export interface ModelGroup {
  label: string;
  models: ModelListWithGroup[];
}

export interface SchemaEndpoint {
  verb: string;
  path: string;
}

export const VERB_TONE_CLASSES: Record<string, string> = {
  GET: "bg-info-surface text-info",
  POST: "bg-success-surface text-success",
  PATCH: "bg-warning-surface text-warning",
  DELETE: "bg-danger-surface text-danger",
};

export function formatGroupLabel(value: string): string {
  return value
    .replace(/[_-]+/g, " ")
    .replace(/\b\w/g, (char) => char.toUpperCase());
}

export function groupModels(
  models: ModelListWithGroup[],
  configData: ConfigWithGroups | undefined
): ModelGroup[] {
  const configGroups =
    configData?.model_groups ??
    configData?.modelGroups ??
    configData?.model_groups_by_app ??
    null;
  const modelGroupMap = new Map<string, string>();

  if (Array.isArray(configGroups)) {
    configGroups.forEach((group) => {
      const label = group.label || group.name || group.app || "Other";
      const groupModelNames: string[] =
        group.models || group.model_names || group.modelNames || [];
      groupModelNames.forEach((modelName: string) => {
        modelGroupMap.set(modelName, label);
      });
    });
  } else if (configGroups && typeof configGroups === "object") {
    Object.entries(configGroups).forEach(([label, groupModelNames]) => {
      if (Array.isArray(groupModelNames)) {
        groupModelNames.forEach((modelName: string) => {
          modelGroupMap.set(modelName, label);
        });
      }
    });
  }

  const grouped = new Map<string, ModelListWithGroup[]>();
  (models ?? []).forEach((model) => {
    if (!model) return;
    const modelName = model.name ?? "";
    const explicitGroup =
      modelGroupMap.get(modelName) || model.group || model.app;
    const derivedGroup = (() => {
      if (modelName.includes(".")) return modelName.split(".")[0];
      if (modelName.includes("__")) return modelName.split("__")[0];
      return "";
    })();
    const label = formatGroupLabel(explicitGroup || derivedGroup);
    const list = grouped.get(label) || [];
    list.push(model);
    grouped.set(label, list);
  });

  return Array.from(grouped.entries())
    .map(([label, groupItems]) => ({
      label,
      models: [...groupItems].sort((a, b) =>
        (a.verbose_name_plural || a.verbose_name || a.name || "").localeCompare(
          b.verbose_name_plural || b.verbose_name || b.name || ""
        )
      ),
    }))
    .sort((a, b) => {
      if (a.label === "" && b.label !== "") return -1;
      if (a.label !== "" && b.label === "") return 1;
      return a.label.localeCompare(b.label);
    });
}

export function getFieldFlags(
  field: FieldMetadataWithExtras,
  meta: {
    list_display?: string[];
    search_fields?: string[];
    list_filter?: string[];
    filters?: { name: string }[];
  }
): string[] {
  const flags: string[] = [];
  if (field.required) flags.push("required");
  if (field.read_only) flags.push("readonly");
  if (field.primary || field.primary_key) flags.push("primary");
  if (field.unique) flags.push("unique");

  const listDisplay = meta.list_display ?? [];
  if (listDisplay.length > 0 && !listDisplay.includes(field.name)) {
    flags.push("hidden-in-list");
  }
  if (meta.search_fields?.includes(field.name)) {
    flags.push("searchable");
  }
  const isFilterable =
    meta.list_filter?.includes(field.name) ||
    meta.filters?.some((f) => f.name === field.name);
  if (isFilterable) {
    flags.push("filterable");
  }
  return flags;
}

export function buildModelEndpoints(
  apiBase: string,
  modelName: string
): SchemaEndpoint[] {
  return [
    { verb: "GET", path: `${apiBase}/${modelName}` },
    { verb: "POST", path: `${apiBase}/${modelName}` },
    { verb: "GET", path: `${apiBase}/${modelName}/{id}` },
    { verb: "PATCH", path: `${apiBase}/${modelName}/{id}` },
    { verb: "DELETE", path: `${apiBase}/${modelName}/{id}` },
  ];
}
