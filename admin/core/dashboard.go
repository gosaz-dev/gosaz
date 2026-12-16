package core

import (
	"context"
	"sync"

	"github.com/gosaz-dev/gosaz/admin/components"
)

// DashboardConfig defines the configuration for the admin dashboard
type DashboardConfig struct {
	Title  string
	Layout components.Component
}

// DashboardFunc builds a DashboardConfig dynamically per request.
type DashboardFunc func(ctx context.Context) (DashboardConfig, error)

// DashboardRegistry manages the dashboard configuration
type DashboardRegistry struct {
	config   *DashboardConfig
	provider DashboardFunc
	mu       sync.RWMutex
}

var globalDashboardRegistry = &DashboardRegistry{}

// SetDashboard sets a static global dashboard configuration.
func SetDashboard(config DashboardConfig) {
	globalDashboardRegistry.mu.Lock()
	defer globalDashboardRegistry.mu.Unlock()
	globalDashboardRegistry.config = &config
	globalDashboardRegistry.provider = nil
}

// SetDashboardFunc registers a per-request dashboard provider that evaluates
// fresh dashboard data on each request. Passing nil reverts to the last static
// dashboard configuration.
func SetDashboardFunc(fn func(ctx context.Context) (DashboardConfig, error)) {
	globalDashboardRegistry.mu.Lock()
	defer globalDashboardRegistry.mu.Unlock()
	globalDashboardRegistry.provider = fn
}

// ResolveDashboard returns the dashboard configuration for the request context,
// invoking the registered per-request provider if one is configured.
func ResolveDashboard(ctx context.Context) (*DashboardConfig, error) {
	globalDashboardRegistry.mu.RLock()
	provider := globalDashboardRegistry.provider
	staticCfg := globalDashboardRegistry.config
	globalDashboardRegistry.mu.RUnlock()

	if provider != nil {
		cfg, err := provider(ctx)
		if err != nil {
			return nil, err
		}
		return &cfg, nil
	}
	return staticCfg, nil
}

// GetDashboard returns the current dashboard configuration.
func GetDashboard(ctx context.Context) *DashboardConfig {
	cfg, err := ResolveDashboard(ctx)
	if err != nil {
		return nil
	}
	return cfg
}

func init() {
	SetDashboard(DefaultDashboard())
}

// DefaultDashboard creates a default dashboard layout
func DefaultDashboard() DashboardConfig {
	return DashboardConfig{
		Title: "Dashboard",
		Layout: components.Grid(12).WithChildren(
			components.Card("Welcome").
				WithColSpan(12).
				WithChildren(
					components.Text("Welcome to Gosaz Admin"),
				),
		),
	}
}
