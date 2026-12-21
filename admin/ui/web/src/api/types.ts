// Auto-generated types from backend admin API

export interface FieldMetadata {
  name: string;
  type: string;
  label: string;
  help_text?: string;
  required: boolean;
  read_only: boolean;
  choices?: Choice[];
  widget: string;
  validators?: ValidatorMetadata[];
  default_value?: any;
  has_default?: boolean;
  max_length?: number;
  min_length?: number;
  max_value?: any;
  min_value?: any;
  accept?: string;
  max_size?: number;
  multiple?: boolean;
  related_model?: string;
  allow_create?: boolean;
  upload_supported?: boolean;
}

export interface Choice {
  value: any;
  label: string;
}

export interface ValidatorMetadata {
  name: string;
  message?: string;
  params?: Record<string, any>;
}

export interface RelationMetadata {
  name: string;
  type: string; // 'foreign_key' | 'one_to_one' | 'many_to_many'
  related_model: string;
  related_field?: string;
  label: string;
  inline?: InlineRelationConfig;
}

export interface InlineRelationConfig {
  type?: string;
  label?: string;
  fields?: string[];
  related_model?: string;
  related_field?: string;
}

export interface PermissionMetadata {
  add: boolean;
  change: boolean;
  delete: boolean;
  view: boolean;
}

export interface ActionMetadata {
  name: string;
  label: string;
  description?: string;
  confirmation?: string;
  permissions?: string[];
  dangerous?: boolean;
  icon?: string;
  ui_component?: string;
}

export interface FilterMetadata {
  name: string;
  type: string; // 'text' | 'number' | 'boolean' | 'choice' | 'date_range' | 'relation'
  label: string;
  choices?: Choice[];
  related_model?: string;
  multiple?: boolean;
  params?: Record<string, any>;
  ui_component?: string;
}

export interface PaginationConfig {
  page_size: number;
  max_page_size: number;
}

export interface FieldsetMetadata {
  name: string;
  fields: string[];
  collapsed?: boolean;
  description?: string;
}

export interface Metadata {
  contract_version?: number;
  name: string;
  verbose_name: string;
  verbose_name_plural: string;
  description?: string;
  icon?: string;
  group?: string;
  fields: FieldMetadata[];
  fieldsets?: FieldsetMetadata[];
  relations?: RelationMetadata[];
  permissions: PermissionMetadata;
  actions: ActionMetadata[];
  filters: FilterMetadata[];
  list_display: string[];
  list_fields?: FieldMetadata[];
  list_display_links?: string[];
  sortable_by?: string[];
  list_filter?: string[];
  search_fields?: string[];
  ordering?: string[];
  pagination: PaginationConfig;
  page_type?: string;
  ui_overrides?: Record<string, string>;
  extensions?: ExtensionMetadata[];
}

export interface ModelListMetadata {
  name: string;
  verbose_name: string;
  verbose_name_plural: string;
  icon?: string;
  group?: string;
  count: number;
  permissions: PermissionMetadata;
}

export interface PaginatedResponse<T = any> {
  count: number;
  next?: string;
  previous?: string;
  page_size: number;
  page: number;
  total_pages: number;
  results: T[];
  display?: Record<string, Record<string, string>>;
}

export interface ErrorResponse {
  error?: {
    code: string;
    message: string;
    details?: Record<string, any>;
  };
  detail?: string;
  title?: string;
  request_id?: string;
  meta?: Record<string, any>;
}

export interface BulkActionRequest {
  ids: (string | number)[];
  params?: Record<string, any>;
}

export interface BulkActionResponse {
  success: boolean;
  affected: number;
  message: string;
  errors?: BulkActionError[];
}

export interface BulkActionError {
  index?: number;
  id?: string | number;
  code?: string;
  message: string;
}

export interface BulkCreateResponse<T = any> {
  created: number;
  objects: T[];
  errors?: BulkActionError[];
}

export interface BulkUpdateResponse<T = any> {
  updated: number;
  objects: T[];
  errors?: BulkActionError[];
}

export interface BulkDeleteResponse {
  deleted: number;
  errors?: BulkActionError[];
}

export interface SearchRequest {
  query: string;
  models?: string[];
}

export interface SearchResponse {
  results: SearchResultGroup[];
}

export interface SearchResultGroup {
  model: string;
  count: number;
  items: SearchResultItem[];
}

export interface SearchResultItem {
  id: string | number;
  title: string;
  highlight?: string;
  url: string;
}

export interface AutocompleteResponse {
  results: AutocompleteItem[];
}

export interface AutocompleteItem {
  value: any;
  label: string;
}

export interface UploadResponse {
  url: string;
  filename: string;
  size: number;
  mime_type: string;
  width?: number;
  height?: number;
  uploaded_at: string;
}

export interface HistoryEntry {
  id: number;
  timestamp: string;
  user_id?: string;
  user_name?: string;
  model_name?: string;
  object_id?: string;
  object_repr?: string;
  action?: string;
  change_stats?: string;
}

export interface HistoryResponse {
  entries: HistoryEntry[];
}

export interface ActivityParams {
  limit?: number;
  offset?: number;
  model?: string;
}

export interface ActivityResponse {
  results: HistoryEntry[];
  count: number;
  limit: number;
  offset: number;
}

export interface SavedView {
  id: string;
  name: string;
  search?: string;
  filters: Record<string, any>;
  ordering: string[];
  display: string[];
  created_at: string;
  updated_at: string;
}

export interface SavedViewRequest {
  name: string;
  search?: string;
  filters: Record<string, any>;
  ordering: string[];
  display: string[];
}

// Frontend-specific types

export interface ListParams {
  page?: number;
  page_size?: number;
  search?: string;
  ordering?: string;
  [key: string]: any; // filters
}

export interface ModelFormData {
  [key: string]: any;
}

export interface PluginMetadata {
  name: string;
  label: string;
  icon?: string;
  pages?: CustomPageMetadata[];
  widgets?: WidgetMetadata[];
  menuEntries?: MenuEntryMetadata[];
  ui_overrides?: Record<string, string>;
}

export interface CustomPageMetadata {
  name: string;
  label: string;
  path: string;
  component: string;
}

export interface WidgetMetadata {
  type: string;
  title: string;
  description?: string;
  defaultSize?: string;
  config?: Record<string, any>;
}

export interface MenuEntryMetadata {
  label: string;
  icon?: string;
  path?: string;
  children?: MenuEntryMetadata[];
  order?: number;
}

export interface ExtensionMetadata {
  name: string;
  entry: string;
  version: number;
}

export interface MetadataResponse {
  models: ModelListMetadata[];
  plugins: PluginMetadata[];
  extensions?: ExtensionMetadata[];
}
