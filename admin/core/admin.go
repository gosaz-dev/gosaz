package core

import (
	"context"
	"fmt"
	"reflect"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
)

// Admin represents a type-safe admin configuration for a model
// It fully integrates with schema, ORM, and filter systems
type Admin[T any] struct {
	// Core dependencies
	schema      schema.Schema
	manager     *orm.Manager[T]
	modelSchema *orm.ModelSchema
	config      *Config[T]

	// Discovered information (cached)
	metadata *Metadata

	// Internal
	name string
	// defaultHistory is true when the config left HistoryManager unset, so
	// the site's shared history may replace the in-memory default.
	defaultHistory bool
}

// NewAdmin creates a new Admin instance
func NewAdmin[T any](
	schemaInstance schema.Schema,
	manager *orm.Manager[T],
	config *Config[T],
) (*Admin[T], error) {
	// Get model schema from ORM
	modelSchema, err := orm.GetModelSchema[T]()
	if err != nil {
		return nil, fmt.Errorf("failed to get model schema: %w", err)
	}

	// Get model name
	var zero T
	typ := reflect.TypeOf(zero)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	name := typ.Name()

	// Use table name from meta (or extended framework table) if available
	if tableName := schema.TableNameOf(schemaInstance); tableName != "" {
		name = tableName
	}

	// Apply defaults to config
	if config == nil {
		config = &Config[T]{}
	}
	defaultHistory := config.HistoryManager == nil
	applyConfigDefaults(config, schemaInstance)
	if config.Group == "" {
		config.Group = defaultGroupForType(typ)
	}

	admin := &Admin[T]{
		schema:      schemaInstance,
		manager:     manager,
		modelSchema: modelSchema,
		config:      config,
		name:        name,
	}
	admin.defaultHistory = defaultHistory

	return admin, nil
}

// SetDB sets the database connection for the admin manager
func (a *Admin[T]) SetDB(database *db.DB) {
	if a.manager != nil {
		a.manager.SetDB(database)
	}
}

// ModelName returns the name of the model
func (a *Admin[T]) ModelName() string {
	return a.name
}

// ModelType returns the model type
func (a *Admin[T]) ModelType() reflect.Type {
	var zero T
	typ := reflect.TypeOf(zero)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	return typ
}

// Schema returns the schema instance
func (a *Admin[T]) Schema() schema.Schema {
	return a.schema
}

// Manager returns the ORM manager
func (a *Admin[T]) Manager() *orm.Manager[T] {
	return a.manager
}

// ModelSchema returns the ORM model schema
func (a *Admin[T]) ModelSchema() *orm.ModelSchema {
	return a.modelSchema
}

// Config returns the configuration
func (a *Admin[T]) Config() *Config[T] {
	return a.config
}

// Interface implementation for type-agnostic access

func (a *Admin[T]) ManagerInterface() interface{} {
	return a.manager
}

func (a *Admin[T]) ConfigInterface() interface{} {
	return a.config
}

// OperationOnlyFields returns field names that cannot be changed via generic writes.
func (a *Admin[T]) OperationOnlyFields() []string {
	var fields []string
	if a != nil && a.config != nil && len(a.config.OperationOnlyFields) > 0 {
		fields = append(fields, Paths(a.config.OperationOnlyFields)...)
	}
	var zero T
	fields = append(fields, schema.OperationOnlyFieldNames(zero)...)
	return dedupeStrings(fields)
}

func dedupeStrings(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	result := make([]string, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}

// GetMetadata returns the metadata for this admin
// This is called by API handlers to send to frontend.
// Schema-derived parts are cached; per-request Permissions are computed
// fresh on a copy so concurrent users never see each other's permissions.
func (a *Admin[T]) GetMetadata(ctx context.Context, user interface{}) (*Metadata, error) {
	// Return cached metadata if available
	if a.metadata != nil {
		// Copy: never mutate the shared cache per-user
		meta := *a.metadata
		meta.ContractVersion = AdminContractVersion
		meta.Permissions = a.getPermissionsMetadata(ctx, user)
		return &meta, nil
	}

	// Build metadata from schema
	meta, err := buildMetadata(a.schema, a.config, a.name)
	if err != nil {
		return nil, err
	}

	meta.ContractVersion = AdminContractVersion

	// Add permissions
	meta.Permissions = a.getPermissionsMetadata(ctx, user)

	// Add page type
	meta.PageType = a.PageType()

	// Cache it
	a.metadata = meta

	return meta, nil
}

// GetQueryset returns the base queryset for this admin
func (a *Admin[T]) GetQueryset(ctx context.Context) (orm.QuerySet[T], error) {
	// Get base queryset from manager
	// Use pointer to Q for empty filter (all records)
	qs, err := a.manager.Filter(&orm.Q{})
	if err != nil {
		return nil, err
	}

	// Apply custom queryset hook if provided
	if a.config.GetQueryset != nil {
		return a.config.GetQueryset(ctx, a, qs)
	}

	return qs, nil
}

// PageType returns the preferred layout for this admin
func (a *Admin[T]) PageType() string {
	if a.config.PageType != "" {
		return a.config.PageType
	}
	return "list" // Default
}

// applyConfigDefaults applies default configuration from schema
func applyConfigDefaults[T any](config *Config[T], s schema.Schema) {
	meta := s.Meta()

	// Set verbose names if not provided
	if config.VerboseName == "" {
		config.VerboseName = meta.VerboseName
	}
	if config.VerboseNamePlural == "" {
		config.VerboseNamePlural = meta.VerboseNamePlural
	}

	// Set pagination defaults
	if config.ListPerPage == 0 {
		config.ListPerPage = 25
	}
	if config.ListMaxShowAll == 0 {
		config.ListMaxShowAll = 100
	}
}
