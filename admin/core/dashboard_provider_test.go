package core

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/gosaz-dev/gosaz/admin/components"
	"github.com/stretchr/testify/require"
)

func TestSetDashboardFuncEvaluatesPerRequest(t *testing.T) {
	t.Cleanup(func() {
		SetDashboard(DefaultDashboard())
	})

	var calls atomic.Int32
	SetDashboardFunc(func(ctx context.Context) (DashboardConfig, error) {
		n := calls.Add(1)
		return DashboardConfig{
			Title:  fmt.Sprintf("Live #%d", n),
			Layout: components.Text(fmt.Sprintf("count=%d", n)),
		}, nil
	})

	first, err := ResolveDashboard(context.Background())
	require.NoError(t, err)
	require.Equal(t, "Live #1", first.Title)

	second, err := ResolveDashboard(context.Background())
	require.NoError(t, err)
	require.Equal(t, "Live #2", second.Title)
	require.Equal(t, int32(2), calls.Load())
}

func TestSetDashboardFuncPropagatesErrorAndStaticOverridesProvider(t *testing.T) {
	t.Cleanup(func() {
		SetDashboard(DefaultDashboard())
	})

	SetDashboard(DashboardConfig{Title: "Static Fallback"})

	boom := errors.New("db unavailable")
	SetDashboardFunc(func(ctx context.Context) (DashboardConfig, error) {
		return DashboardConfig{}, boom
	})

	cfg, err := ResolveDashboard(context.Background())
	require.ErrorIs(t, err, boom)
	require.Nil(t, cfg)
	require.Nil(t, GetDashboard(context.Background()))

	// Clearing provider reverts to static dashboard.
	SetDashboardFunc(nil)
	cfg, err = ResolveDashboard(context.Background())
	require.NoError(t, err)
	require.Equal(t, "Static Fallback", cfg.Title)

	// Static SetDashboard clears any previous provider.
	SetDashboardFunc(func(ctx context.Context) (DashboardConfig, error) {
		return DashboardConfig{Title: "Dynamic"}, nil
	})
	SetDashboard(DashboardConfig{Title: "New Static"})
	cfg, err = ResolveDashboard(context.Background())
	require.NoError(t, err)
	require.Equal(t, "New Static", cfg.Title)
}
