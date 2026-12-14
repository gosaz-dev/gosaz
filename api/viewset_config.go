package api

import (
	"net/http"
	"sync"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/api/parsers"
	"github.com/gosaz-dev/gosaz/api/permissions"
	"github.com/gosaz-dev/gosaz/api/renderers"
	"github.com/gosaz-dev/gosaz/api/throttling"
	"github.com/gosaz-dev/gosaz/api/versioning"
)

// ViewSetConfig represents configuration for a generic viewset
type ViewSetConfig struct {
	Model          interface{}
	Queryset       interface{} // Manager or QuerySet
	Serializer     Serializer
	ListFields     []string
	DetailFields   []string
	Filterable     []string
	Searchable     []string
	Ordering       []string
	PerPage        int
	Authentication []authentication.Authentication
	Permissions    []permissions.Permission
	Throttles      []throttling.Throttle
	Parsers        []parsers.Parser
	Renderers      []renderers.Renderer
	Versioning     versioning.Version
	ErrorWriter    func(http.ResponseWriter, *http.Request, error)
	// ReadOnly and RejectUnknownRequestFields are copied to the BaseViewSet
	// fields of the same name.
	ReadOnly                   bool
	RejectUnknownRequestFields bool
	OperationOnlyFields        []string

	// Internal viewset created lazily
	viewSetOnce sync.Once
	viewSet     *ConfigurableViewSet
}

// ConfigurableViewSet is a viewset created from configuration
type ConfigurableViewSet struct {
	*BaseViewSet
	config *ViewSetConfig
}

// NewConfigurableViewSet creates a new viewset from configuration
func NewConfigurableViewSet(config *ViewSetConfig) *ConfigurableViewSet {
	// Wrap the serializer instance in a factory function
	serializerFactory := func() Serializer {
		return config.Serializer.New()
	}

	// Create base viewset with nil queryset (will be handled dynamically)
	base := NewBaseViewSet(serializerFactory, config.Queryset, config.Model)
	if config.Filterable != nil {
		base.Filterable = append([]string{}, config.Filterable...)
	}
	base.Authentication = config.Authentication
	base.Permissions = config.Permissions
	base.Throttles = config.Throttles
	base.Parsers = config.Parsers
	base.Renderers = config.Renderers
	base.Versioning = config.Versioning
	base.PerPage = config.PerPage
	base.ErrorWriter = config.ErrorWriter
	base.ReadOnly = config.ReadOnly
	base.RejectUnknownRequestFields = config.RejectUnknownRequestFields
	if config.OperationOnlyFields != nil {
		base.OperationOnlyFields = append([]string{}, config.OperationOnlyFields...)
	}

	return &ConfigurableViewSet{
		BaseViewSet: base,
		config:      config,
	}
}

// getViewSet returns the underlying viewset, creating it if necessary
func (c *ViewSetConfig) getViewSet() ViewSet {
	c.viewSetOnce.Do(func() {
		c.viewSet = NewConfigurableViewSet(c)
	})
	return c.viewSet
}

// Implement ViewSet interface on ViewSetConfig

func (c *ViewSetConfig) List(w http.ResponseWriter, r *http.Request) {
	c.getViewSet().List(w, r)
}

func (c *ViewSetConfig) Create(w http.ResponseWriter, r *http.Request) {
	c.getViewSet().Create(w, r)
}

func (c *ViewSetConfig) Retrieve(w http.ResponseWriter, r *http.Request) {
	c.getViewSet().Retrieve(w, r)
}

func (c *ViewSetConfig) Update(w http.ResponseWriter, r *http.Request) {
	c.getViewSet().Update(w, r)
}

func (c *ViewSetConfig) PartialUpdate(w http.ResponseWriter, r *http.Request) {
	c.getViewSet().PartialUpdate(w, r)
}

func (c *ViewSetConfig) Destroy(w http.ResponseWriter, r *http.Request) {
	c.getViewSet().Destroy(w, r)
}

// Ensure ViewSetConfig implements ViewSet
var _ ViewSet = (*ViewSetConfig)(nil)
