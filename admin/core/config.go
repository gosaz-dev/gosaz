package core

import (
	"context"
	"log/slog"

	"github.com/gosaz-dev/gosaz/audit"
	"github.com/gosaz-dev/gosaz/orm"
)

// FieldOf is a field reference bound to model T at compile time.
// Generated model fields (orm.ModelField[T, V]), Name[T], Computed[T], and
// Desc[T] all satisfy FieldOf[T].
type FieldOf[T any] interface {
	Path() string
	FieldModel() *T
}

type nameRef[T any] string

func (n nameRef[T]) Path() string { return string(n) }
func (nameRef[T]) FieldModel() *T { return nil }

// Name creates a dynamic field or relation reference for model T.
// Names are validated against T's schema at admin.Register time.
func Name[T any](name string) FieldOf[T] { return nameRef[T](name) }

type computedRef[T any] string

func (c computedRef[T]) Path() string   { return string(c) }
func (computedRef[T]) FieldModel() *T   { return nil }
func (computedRef[T]) isComputed() bool { return true }

// Computed creates a safe reference to a method or computed field on model T.
func Computed[T any](name string) FieldOf[T] { return computedRef[T](name) }

// IsComputed reports whether f was created with Computed.
func IsComputed[T any](f FieldOf[T]) bool {
	if f == nil {
		return false
	}
	c, ok := f.(interface{ isComputed() bool })
	return ok && c.isComputed()
}

// Desc returns a descending ordering reference whose Path is "-" + f.Path().
func Desc[T any](f FieldOf[T]) FieldOf[T] {
	if f == nil {
		return nil
	}
	return nameRef[T]("-" + f.Path())
}

// Paths extracts the field paths from refs, preserving order.
// It is nil-safe and returns nil when refs is empty.
func Paths[T any](refs []FieldOf[T]) []string {
	if len(refs) == 0 {
		return nil
	}
	paths := make([]string, len(refs))
	for i, ref := range refs {
		if ref != nil {
			paths[i] = ref.Path()
		}
	}
	return paths
}

// Config represents the configuration for an admin instance
type Config[T any] struct {
	// Basic information
	VerboseName       string
	VerboseNamePlural string
	Description       string
	Icon              string
	Group             string // Sidebar group (app) label. Defaults to the Go package name of T.
	PageType          string // "list", "form", "list-form", "detail"
	HistoryManager    HistoryManager
	// AuditPolicy controls how history write failures affect admin mutations. Zero value is fail-closed.
	AuditPolicy audit.Policy
	// AuditLogger and AuditFailures configure fail-open diagnostics and counting.
	AuditLogger   *slog.Logger
	AuditFailures *audit.Counter
	UIOverrides   map[string]string // Target (e.g. "list.actions") -> Component Name in React registry

	// List view configuration
	ListDisplay         []FieldOf[T]
	ListDisplayLinks    []FieldOf[T]
	ListFilter          []FieldOf[T]
	SearchFields        []FieldOf[T]
	Ordering            []FieldOf[T]
	ListPerPage         int
	ListMaxShowAll      int
	ListSelectRelated   []FieldOf[T]
	ListPrefetchRelated []FieldOf[T]
	SortableBy          []FieldOf[T]

	// Form configuration
	Fields              []FieldOf[T]
	Exclude             []FieldOf[T]
	ReadOnlyFields      []FieldOf[T]
	OperationOnlyFields []FieldOf[T]
	RawIDFields         []FieldOf[T]
	AutocompleteFields  []FieldOf[T]
	Fieldsets           []Fieldset[T]
	InlineRelations     map[string]InlineRelationConfig
	GetFields           func(ctx context.Context, instance *T, isNew bool) []FieldOf[T]
	GetReadOnlyFields   func(ctx context.Context, instance *T, isNew bool) []FieldOf[T]

	// Actions
	Actions []Action[T]
	Filters []Filter[T]

	// Permissions
	PermissionChecker   PermissionChecker
	HasAddPermission    func(ctx context.Context, admin *Admin[T], user interface{}) bool
	HasChangePermission func(ctx context.Context, admin *Admin[T], user interface{}, obj *T) bool
	HasDeletePermission func(ctx context.Context, admin *Admin[T], user interface{}, obj *T) bool
	HasViewPermission   func(ctx context.Context, admin *Admin[T], user interface{}, obj *T) bool
	HasModulePermission func(ctx context.Context, admin *Admin[T], user interface{}) bool

	// View customization hooks
	GetQueryset func(ctx context.Context, admin *Admin[T], qs orm.QuerySet[T]) (orm.QuerySet[T], error)
	// SaveModel is called on create (isNew == true) and on update (isNew == false,
	// with instance holding the stored row with the submitted fields applied).
	// When nil, updates write only the submitted fields.
	SaveModel   func(ctx context.Context, admin *Admin[T], instance *T, isNew bool) error
	DeleteModel func(ctx context.Context, admin *Admin[T], instance *T) error
}

// Fieldset represents a fieldset for grouping form fields
type Fieldset[T any] struct {
	Name        string
	Fields      []FieldOf[T]
	Collapsed   bool
	Description string
}

// InlineConfig configures UI behavior for inline relations.
type InlineConfig struct {
	ListDisplay []string
	Fieldsets   any
}

// InlineRelationConfig configures inline relation behavior in forms.
type InlineRelationConfig struct {
	Type         string       `json:"type,omitempty"` // one_to_many, one_to_one, many_to_many
	Label        string       `json:"label,omitempty"`
	Fields       []string     `json:"fields,omitempty"`
	RelatedModel string       `json:"related_model,omitempty"`
	RelatedField string       `json:"related_field,omitempty"`
	InlineConfig InlineConfig `json:"inline_config,omitempty"`
}

// NewFieldset creates a new fieldset
func NewFieldset[T any](name string, fields ...FieldOf[T]) Fieldset[T] {
	return Fieldset[T]{
		Name:   name,
		Fields: fields,
	}
}

// WithCollapsed sets the fieldset as collapsed
func (f Fieldset[T]) WithCollapsed(collapsed bool) Fieldset[T] {
	f.Collapsed = collapsed
	return f
}

// WithDescription sets the fieldset description
func (f Fieldset[T]) WithDescription(desc string) Fieldset[T] {
	f.Description = desc
	return f
}

// Action represents a bulk action
type Action[T any] struct {
	Name         string
	Label        string
	Description  string
	Handler      func(ctx context.Context, instances []*T) error
	Permissions  []string
	Confirmation string
	Dangerous    bool
	Icon         string
	UIComponent  string
}

// NewAction creates a new action
func NewAction[T any](
	name string,
	label string,
	handler func(ctx context.Context, instances []*T) error,
) Action[T] {
	return Action[T]{
		Name:    name,
		Label:   label,
		Handler: handler,
	}
}

// WithDescription sets the action description
func (a Action[T]) WithDescription(desc string) Action[T] {
	a.Description = desc
	return a
}

// WithPermissions sets required permissions
func (a Action[T]) WithPermissions(perms ...string) Action[T] {
	a.Permissions = perms
	return a
}

// WithConfirmation sets the confirmation message
func (a Action[T]) WithConfirmation(msg string) Action[T] {
	a.Confirmation = msg
	return a
}

// WithDangerous marks the action as dangerous
func (a Action[T]) WithDangerous(dangerous bool) Action[T] {
	a.Dangerous = dangerous
	return a
}

// WithIcon sets the action icon
func (a Action[T]) WithIcon(icon string) Action[T] {
	a.Icon = icon
	return a
}

// WithUIComponent sets the action UI component
func (a Action[T]) WithUIComponent(component string) Action[T] {
	a.UIComponent = component
	return a
}

// GetOperationOnlyFields returns the configured operation-only fields
func (c *Config[T]) GetOperationOnlyFields() []string {
	if c == nil {
		return nil
	}
	return Paths(c.OperationOnlyFields)
}

// Filter represents a manual filter definition
type Filter[T any] struct {
	Name        string
	Label       string
	Type        string // text, number, boolean, choice, date_range, relation
	Choices     []Choice
	Handler     func(ctx context.Context, qs orm.QuerySet[T], value interface{}) orm.QuerySet[T]
	UIComponent string
}
