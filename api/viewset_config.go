package api

import (
	"net/http"
	"sync"
	"time"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/api/parsers"
	"github.com/gosaz-dev/gosaz/api/permissions"
	"github.com/gosaz-dev/gosaz/api/renderers"
	"github.com/gosaz-dev/gosaz/api/throttling"
	"github.com/gosaz-dev/gosaz/api/versioning"
)

// ViewSetConfig represents configuration for a generic viewset bound to model T.
type ViewSetConfig[T any] struct {
	Model                 *T
	Queryset              interface{} // Manager or QuerySet
	Serializer            Serializer
	ListFields            []Field[T]
	DetailFields          []Field[T]
	Filterable            []Field[T]
	Searchable            []Field[T]
	Ordering              []Field[T]
	ExcludeResponseFields []Field[T]
	ReadOnlyRequestFields []Field[T]
	OperationOnlyFields   []Field[T]
	LookupField           Field[T]
	Pagination            PaginationStyle
	PerPage               int
	RequestTimeout        time.Duration
	Authentication        []authentication.Authentication
	Permissions           []permissions.Permission
	Throttles             []throttling.Throttle
	Parsers               []parsers.Parser
	Renderers             []renderers.Renderer
	Versioning            versioning.Version
	ErrorWriter           func(http.ResponseWriter, *http.Request, error)
	GetQueryset           func(r *http.Request, base interface{}) (interface{}, error)
	PerformCreate         func(r *http.Request, instance interface{}) error
	PerformUpdate         func(r *http.Request, instance interface{}) error
	PerformDestroy        func(r *http.Request, instance interface{}) error
	// ReadOnly and RejectUnknownRequestFields are copied to the BaseViewSet
	// fields of the same name.
	ReadOnly                   bool
	RejectUnknownRequestFields bool

	// Internal viewset created lazily
	viewSetOnce sync.Once
	viewSet     *ConfigurableViewSet[T]
}

// ConfigurableViewSet is a viewset created from configuration.
type ConfigurableViewSet[T any] struct {
	*BaseViewSet
	config *ViewSetConfig[T]
}

// NewConfigurableViewSet creates a new viewset from configuration.
func NewConfigurableViewSet[T any](config *ViewSetConfig[T]) *ConfigurableViewSet[T] {
	serializerFactory := func() Serializer {
		if config.Serializer == nil {
			return NewBaseSerializer(nil)
		}
		return config.Serializer.New()
	}

	var model interface{} = config.Model
	if config.Model == nil {
		model = new(T)
	}

	base := NewBaseViewSet(serializerFactory, config.Queryset, model)
	base.ListFields = FieldPaths(config.ListFields)
	base.DetailFields = FieldPaths(config.DetailFields)
	base.Filterable = FieldPaths(config.Filterable)
	base.Searchable = FieldPaths(config.Searchable)
	base.Ordering = FieldPaths(config.Ordering)
	base.ExcludeResponseFields = FieldPaths(config.ExcludeResponseFields)
	base.ReadOnlyRequestFields = FieldPaths(config.ReadOnlyRequestFields)
	base.OperationOnlyFields = FieldPaths(config.OperationOnlyFields)
	if config.LookupField != nil {
		base.LookupField = config.LookupField.Path()
	}
	base.Pagination = config.Pagination
	base.PerPage = config.PerPage
	base.RequestTimeout = config.RequestTimeout
	base.Authentication = config.Authentication
	base.Permissions = config.Permissions
	base.Throttles = config.Throttles
	base.Parsers = config.Parsers
	base.Renderers = config.Renderers
	base.Versioning = config.Versioning
	base.ErrorWriter = config.ErrorWriter
	base.GetQueryset = config.GetQueryset
	base.PerformCreate = config.PerformCreate
	base.PerformUpdate = config.PerformUpdate
	base.PerformDestroy = config.PerformDestroy
	base.ReadOnly = config.ReadOnly
	base.RejectUnknownRequestFields = config.RejectUnknownRequestFields

	return &ConfigurableViewSet[T]{
		BaseViewSet: base,
		config:      config,
	}
}

// getViewSet returns the underlying viewset, creating it if necessary.
func (c *ViewSetConfig[T]) getViewSet() ViewSet {
	c.viewSetOnce.Do(func() {
		c.viewSet = NewConfigurableViewSet(c)
	})
	return c.viewSet
}

func (c *ViewSetConfig[T]) baseViewSet() *BaseViewSet {
	if c == nil {
		return nil
	}
	if cvs, ok := c.getViewSet().(*ConfigurableViewSet[T]); ok && cvs != nil {
		return cvs.BaseViewSet
	}
	return nil
}

// Implement ViewSet interface on ViewSetConfig[T]

func (c *ViewSetConfig[T]) List(w http.ResponseWriter, r *http.Request) {
	c.getViewSet().List(w, r)
}

func (c *ViewSetConfig[T]) Create(w http.ResponseWriter, r *http.Request) {
	c.getViewSet().Create(w, r)
}

func (c *ViewSetConfig[T]) Retrieve(w http.ResponseWriter, r *http.Request) {
	c.getViewSet().Retrieve(w, r)
}

func (c *ViewSetConfig[T]) Update(w http.ResponseWriter, r *http.Request) {
	c.getViewSet().Update(w, r)
}

func (c *ViewSetConfig[T]) PartialUpdate(w http.ResponseWriter, r *http.Request) {
	c.getViewSet().PartialUpdate(w, r)
}

func (c *ViewSetConfig[T]) Destroy(w http.ResponseWriter, r *http.Request) {
	c.getViewSet().Destroy(w, r)
}
