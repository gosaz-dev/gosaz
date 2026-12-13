package admin

import (
	"context"
	"fmt"

	"github.com/gosaz-dev/gosaz/admin/core"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
)

// DefaultSite is the default admin site
var DefaultSite = NewSite("default")

// Register registers a model with the default admin site
func Register[T any](config *core.Config[T]) (*core.Admin[T], error) {
	return RegisterWithSite(DefaultSite, config)
}

// RegisterWithSite registers a model with a specific admin site
func RegisterWithSite[T any](s *Site, config *core.Config[T]) (*core.Admin[T], error) {
	// Create schema instance from type T
	// T must implement schema.Schema
	var schemaInstance schema.Schema
	var ok bool

	// Try pointer first (common for models)
	schemaInstance, ok = any(new(T)).(schema.Schema)
	if !ok {
		// Try value
		var zero T
		if s, ok := any(zero).(schema.Schema); ok {
			schemaInstance = s
		} else {
			return nil, fmt.Errorf("type %T does not implement schema.Schema", zero)
		}
	}

	// Validate config against schema before creating manager or registering.
	if err := validateConfig(config, schemaInstance); err != nil {
		return nil, err
	}

	// Get table name from schema for manager (resolving Meta.Extends when TableName is omitted)
	tableName := schema.TableNameOf(schemaInstance)

	manager, err := orm.NewManager[T](tableName)
	if err != nil {
		return nil, err
	}

	// Set DB if available on site
	if s.db != nil {
		manager.SetDB(s.db)
	}

	// Create admin instance
	admin, err := core.NewAdmin(schemaInstance, manager, config)
	if err != nil {
		return nil, err
	}

	// Register with site
	if err := s.registry.Register(admin); err != nil {
		return nil, err
	}
	useSiteHistory(admin, s.history)

	return admin, nil
}

// NewConfig creates a new configuration with defaults
func NewConfig[T any]() *core.Config[T] {
	return &core.Config[T]{}
}

// Alias core types for easier access
type Config[T any] = core.Config[T]
type Action[T any] = core.Action[T]
type Filter[T any] = core.Filter[T]
type Plugin = core.Plugin
type Field[T any] = core.Field[T]
type Fieldset[T any] = core.Fieldset[T]
type Admin[T any] = core.Admin[T]
type InlineRelationConfig = core.InlineRelationConfig
type InlineConfig = core.InlineConfig
type Choice = core.Choice

const (
	FilterTypeText      = "text"
	FilterTypeString    = "text"
	FilterTypeNumber    = "number"
	FilterTypeBoolean   = "boolean"
	FilterTypeChoice    = "choice"
	FilterTypeDateRange = "date_range"
	FilterTypeRelation  = "relation"
	FilterTypeRelated   = "relation"
	FilterTypeObjectID  = "object_id"
)

const (
	InlineTypeOneToMany  = "one_to_many"
	InlineTypeOneToOne   = "one_to_one"
	InlineTypeManyToMany = "many_to_many"
)

// NewFieldset creates a new fieldset for admin forms.
func NewFieldset[T any](name string, fields ...core.Field[T]) core.Fieldset[T] {
	return core.NewFieldset[T](name, fields...)
}

// Name creates a dynamic field or relation reference for model T.
// Names are validated against T's schema at Register time.
func Name[T any](name string) core.Field[T] {
	return core.Name[T](name)
}

// Computed creates a safe reference to a method or computed field on model T.
func Computed[T any](name string) core.Field[T] {
	return core.Computed[T](name)
}

// Desc returns a descending ordering reference whose Path is "-" + f.Path().
func Desc[T any](f core.Field[T]) core.Field[T] {
	return core.Desc(f)
}

// Paths extracts the field paths from refs, preserving order.
func Paths[T any](refs []core.Field[T]) []string {
	return core.Paths(refs)
}

// NewAction creates a new admin action.
func NewAction[T any](name, label string, handler func(ctx context.Context, instances []*T) error) core.Action[T] {
	return core.NewAction(name, label, handler)
}
