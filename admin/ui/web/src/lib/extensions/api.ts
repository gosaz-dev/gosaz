import React from "react";
import { widgetRegistry, type WidgetProps } from "../widgets";
import type { BulkActionRequest } from "../../api/types";
import { withExtensionBoundary } from "./ExtensionBoundary";
import { recordExtensionFailure } from "./store";

// UI design-system primitives exposed to extensions
import { Button } from "../../components/ui/button";
import { Input } from "../../components/ui/input";
import { Label } from "../../components/ui/label";
import { Badge } from "../../components/ui/badge";
import { StatusBadge } from "../../components/ui/status-badge";
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
  CardFooter,
} from "../../components/ui/card";
import {
  Table,
  TableHeader,
  TableBody,
  TableFooter,
  TableHead,
  TableRow,
  TableCell,
  TableCaption,
} from "../../components/ui/table";
import {
  Tabs,
  TabsList,
  TabsTrigger,
  TabsContent,
} from "../../components/ui/tabs";
import {
  Dialog,
  DialogTrigger,
  DialogContent,
  DialogHeader,
  DialogFooter,
  DialogTitle,
  DialogDescription,
} from "../../components/ui/dialog";
import {
  Select,
  SelectGroup,
  SelectValue,
  SelectTrigger,
  SelectContent,
  SelectLabel,
  SelectItem,
  SelectSeparator,
} from "../../components/ui/select";
import { Checkbox } from "../../components/ui/checkbox";
import { Switch } from "../../components/ui/switch";
import { Textarea } from "../../components/ui/textarea";
import { PageHeader } from "../../components/ui/page-header";
import { EmptyState } from "../../components/ui/empty-state";
import { Skeleton } from "../../components/ui/skeleton";
import {
  Tooltip,
  TooltipTrigger,
  TooltipContent,
  TooltipProvider,
} from "../../components/ui/tooltip";

export const GOSAZ_ADMIN_API_VERSION = 1;

export interface PageNavConfig {
  label?: string;
  icon?: string | React.ComponentType<any>;
  order?: number;
  group?: string;
}

export interface RegisterPageOptions {
  path: string;
  title: string;
  nav?: PageNavConfig | boolean;
  extension?: string;
}

export interface RegisteredPage {
  name: string;
  path: string;
  fullPath: string;
  title: string;
  nav?: PageNavConfig;
  component: React.ComponentType<any>;
}

export interface FieldEditorTarget {
  model: string;
  field: string;
}

export interface ActionFormProps {
  model: string;
  ids: Readonly<BulkActionRequest["ids"]>;
  pending: boolean;
  onSubmit: (params: NonNullable<BulkActionRequest["params"]>) => void;
}

export interface GosazAdminAPI {
  version: number;
  registerWidget: (
    type: string,
    Component: React.ComponentType<WidgetProps>
  ) => void;
  registerPage: (
    options: RegisterPageOptions,
    Component: React.ComponentType<any>
  ) => void;
  registerFieldEditor: (
    target: FieldEditorTarget,
    Component: React.ComponentType<any>
  ) => void;
  registerActionForm: (
    actionName: string,
    Component: React.ComponentType<ActionFormProps>
  ) => void;
  react: typeof React;
  ui: Record<string, any>;
}

declare global {
  interface Window {
    GosazAdmin?: GosazAdminAPI;
  }
}

// Internal registries
const pageRegistry = new Map<string, RegisteredPage>();
const fieldEditorRegistry = new Map<string, React.ComponentType<any>>();
const actionFormRegistry = new Map<string, React.ComponentType<ActionFormProps>>();

const pageRegistryListeners = new Set<() => void>();
let pageRegistryVersion = 0;

function notifyPageRegistryListeners(): void {
  pageRegistryVersion += 1;
  pageRegistryListeners.forEach((listener) => listener());
}

export function subscribePageRegistry(listener: () => void): () => void {
  pageRegistryListeners.add(listener);
  return () => {
    pageRegistryListeners.delete(listener);
  };
}

export function getPageRegistryVersion(): number {
  return pageRegistryVersion;
}

let activeExtensionName: string | null = null;

export function setCurrentExtensionContext(name: string | null): void {
  activeExtensionName = name;
}

export function getCurrentExtensionContext(): string | null {
  return activeExtensionName;
}

function isNonEmptyString(value: unknown): value is string {
  return typeof value === "string" && value.trim().length > 0;
}

function reportRegistrationError(extensionName: string, message: string): void {
  const err = new Error(message);
  console.error(`[GosazAdmin] ${message}`);
  recordExtensionFailure({
    name: extensionName || "unknown-extension",
    version: GOSAZ_ADMIN_API_VERSION,
    reason: "execution_failed",
    error: err,
  });
}

function normalizeExtPath(extensionName: string, rawPath: string): string {
  const trimmed = (rawPath || "").trim();
  if (trimmed.startsWith("/ext/")) {
    return trimmed.replace(/\/+$/, "") || trimmed;
  }
  const clean = trimmed.replace(/^\/+/, "").replace(/\/+$/, "");
  const cleanExt = (extensionName || "").trim().replace(/^\/+|\/+$/g, "");
  if (!cleanExt) {
    return clean ? `/ext/${clean}` : "/ext";
  }
  return clean ? `/ext/${cleanExt}/${clean}` : `/ext/${cleanExt}`;
}

function registerPageFor(
  scopedExtensionName: string | undefined,
  options: RegisterPageOptions,
  Component: React.ComponentType<any>
): void {
  const fallbackExt = scopedExtensionName || activeExtensionName || "custom";

  if (!options || typeof options !== "object") {
    reportRegistrationError(
      fallbackExt,
      "registerPage requires an options object with non-empty path and title."
    );
    return;
  }

  const extensionName =
    (isNonEmptyString(options.extension) ? options.extension.trim() : null) ||
    fallbackExt;

  if (!isNonEmptyString(options.path)) {
    reportRegistrationError(
      extensionName,
      `registerPage for "${extensionName}" requires a non-empty path.`
    );
    return;
  }

  if (!isNonEmptyString(options.title)) {
    reportRegistrationError(
      extensionName,
      `registerPage for "${extensionName}" requires a non-empty title.`
    );
    return;
  }

  if (typeof Component !== "function") {
    reportRegistrationError(
      extensionName,
      `registerPage("${options.path}") requires a component function.`
    );
    return;
  }

  const fullPath = normalizeExtPath(extensionName, options.path);

  let navConfig: PageNavConfig | undefined = undefined;
  if (options.nav === true) {
    navConfig = { label: options.title };
  } else if (typeof options.nav === "object" && options.nav !== null) {
    navConfig = {
      label: options.nav.label || options.title,
      ...options.nav,
    };
  }

  const WrappedComponent = withExtensionBoundary(Component, {
    extensionName,
    componentName: `Page:${options.title || options.path}`,
  });

  const entry: RegisteredPage = {
    name: extensionName,
    path: options.path,
    fullPath,
    title: options.title,
    nav: navConfig,
    component: WrappedComponent,
  };

  pageRegistry.set(fullPath, entry);
  notifyPageRegistryListeners();
}

export function registerPage(
  options: RegisterPageOptions,
  Component: React.ComponentType<any>
): void {
  registerPageFor(undefined, options, Component);
}

export function getRegisteredPages(): RegisteredPage[] {
  return Array.from(pageRegistry.values());
}

export function getRegisteredPage(path: string): RegisteredPage | undefined {
  const normalized = (path || "").trim().replace(/\/+$/, "");
  const withExt = normalized.startsWith("/ext")
    ? normalized
    : `/ext/${normalized.replace(/^\/+/, "")}`;
  return (
    pageRegistry.get(withExt) ||
    pageRegistry.get(normalized) ||
    Array.from(pageRegistry.values()).find(
      (p) => p.fullPath === withExt || p.fullPath === normalized
    )
  );
}

export function clearRegisteredPages(): void {
  pageRegistry.clear();
  notifyPageRegistryListeners();
}

function registerFieldEditorFor(
  scopedExtensionName: string | undefined,
  target: FieldEditorTarget,
  Component: React.ComponentType<any>
): void {
  const extensionName = scopedExtensionName || activeExtensionName || undefined;

  if (
    !target ||
    typeof target !== "object" ||
    !isNonEmptyString(target.model) ||
    !isNonEmptyString(target.field)
  ) {
    reportRegistrationError(
      extensionName || "field-editor",
      "registerFieldEditor requires target.model and target.field to be non-empty strings."
    );
    return;
  }

  if (typeof Component !== "function") {
    reportRegistrationError(
      extensionName || `${target.model}.${target.field}`,
      `registerFieldEditor("${target.model}.${target.field}") requires a component function.`
    );
    return;
  }

  const key = `${target.model.trim()}.${target.field.trim()}`;
  const WrappedComponent = withExtensionBoundary(Component, {
    extensionName,
    componentName: `FieldEditor:${key}`,
  });
  fieldEditorRegistry.set(key, WrappedComponent);
  notifyFieldEditorListeners();
}

const fieldEditorListeners = new Set<() => void>();

function notifyFieldEditorListeners(): void {
  for (const listener of fieldEditorListeners) {
    listener();
  }
}

export function subscribeFieldEditors(listener: () => void): () => void {
  fieldEditorListeners.add(listener);
  return () => {
    fieldEditorListeners.delete(listener);
  };
}

export function registerFieldEditor(
  target: FieldEditorTarget,
  Component: React.ComponentType<any>
): void {
  registerFieldEditorFor(undefined, target, Component);
}

export function getFieldEditor(
  model: string,
  field: string
): React.ComponentType<any> | undefined {
  return fieldEditorRegistry.get(`${model}.${field}`);
}

export function getRegisteredFieldEditors(): Map<
  string,
  React.ComponentType<any>
> {
  return new Map(fieldEditorRegistry);
}

export function clearRegisteredFieldEditors(): void {
  fieldEditorRegistry.clear();
  notifyFieldEditorListeners();
}

function registerActionFormFor(
  scopedExtensionName: string | undefined,
  actionName: string,
  Component: React.ComponentType<ActionFormProps>
): void {
  const extensionName = scopedExtensionName || activeExtensionName || undefined;

  if (!isNonEmptyString(actionName)) {
    reportRegistrationError(
      extensionName || "action-form",
      "registerActionForm requires a non-empty action name."
    );
    return;
  }

  if (typeof Component !== "function") {
    reportRegistrationError(
      extensionName || actionName,
      `registerActionForm("${actionName}") requires a component function.`
    );
    return;
  }

  const cleanName = actionName.trim();
  const WrappedComponent = withExtensionBoundary(Component, {
    extensionName,
    componentName: `ActionForm:${cleanName}`,
  });
  actionFormRegistry.set(cleanName, WrappedComponent);
}

export function registerActionForm(
  actionName: string,
  Component: React.ComponentType<ActionFormProps>
): void {
  registerActionFormFor(undefined, actionName, Component);
}

export function getActionForm(
  actionName: string
): React.ComponentType<ActionFormProps> | undefined {
  return actionFormRegistry.get(actionName);
}

export function getRegisteredActionForms(): Map<
  string,
  React.ComponentType<ActionFormProps>
> {
  return new Map(actionFormRegistry);
}

export function clearRegisteredActionForms(): void {
  actionFormRegistry.clear();
}

function registerWidgetFor(
  scopedExtensionName: string | undefined,
  type: string,
  Component: React.ComponentType<WidgetProps>
): void {
  const extensionName = scopedExtensionName || activeExtensionName || undefined;

  if (!isNonEmptyString(type)) {
    reportRegistrationError(
      extensionName || "widget",
      "registerWidget requires a non-empty widget name."
    );
    return;
  }

  if (typeof Component !== "function") {
    reportRegistrationError(
      extensionName || type,
      `registerWidget("${type}") requires a component function.`
    );
    return;
  }

  const cleanType = type.trim();
  const WrappedComponent = withExtensionBoundary(Component, {
    extensionName,
    componentName: `Widget:${cleanType}`,
  });
  widgetRegistry.register(cleanType, WrappedComponent);
}

export function registerWidget(
  type: string,
  Component: React.ComponentType<WidgetProps>
): void {
  registerWidgetFor(undefined, type, Component);
}

const uiPrimitives = Object.freeze({
  Button,
  Input,
  Label,
  Badge,
  StatusBadge,
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
  CardFooter,
  Table,
  TableHeader,
  TableBody,
  TableFooter,
  TableHead,
  TableRow,
  TableCell,
  TableCaption,
  Tabs,
  TabsList,
  TabsTrigger,
  TabsContent,
  Dialog,
  DialogTrigger,
  DialogContent,
  DialogHeader,
  DialogFooter,
  DialogTitle,
  DialogDescription,
  Select,
  SelectGroup,
  SelectValue,
  SelectTrigger,
  SelectContent,
  SelectLabel,
  SelectItem,
  SelectSeparator,
  Checkbox,
  Switch,
  Textarea,
  PageHeader,
  EmptyState,
  Skeleton,
  Tooltip,
  TooltipTrigger,
  TooltipContent,
  TooltipProvider,
});

export function createScopedExtensionAPI(extensionName: string): GosazAdminAPI {
  const api: GosazAdminAPI = {
    version: GOSAZ_ADMIN_API_VERSION,
    registerWidget: (
      type: string,
      Component: React.ComponentType<WidgetProps>
    ) => registerWidgetFor(extensionName, type, Component),
    registerPage: (
      options: RegisterPageOptions,
      Component: React.ComponentType<any>
    ) => registerPageFor(extensionName, options, Component),
    registerFieldEditor: (
      target: FieldEditorTarget,
      Component: React.ComponentType<any>
    ) => registerFieldEditorFor(extensionName, target, Component),
    registerActionForm: (
      actionName: string,
      Component: React.ComponentType<ActionFormProps>
    ) => registerActionFormFor(extensionName, actionName, Component),
    react: React,
    ui: uiPrimitives,
  };
  return Object.freeze(api);
}

export const GosazAdmin: GosazAdminAPI = Object.freeze({
  version: GOSAZ_ADMIN_API_VERSION,
  registerWidget,
  registerPage,
  registerFieldEditor,
  registerActionForm,
  react: React,
  ui: uiPrimitives,
});

// Mount on window object at module load
if (typeof window !== "undefined") {
  window.GosazAdmin = GosazAdmin;
}

export default GosazAdmin;
