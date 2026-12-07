package migrate

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/gosaz-dev/gosaz/db/migrate/generate"
)

func TestEcommerceMigrationGeneration(t *testing.T) {
	modelsDir := filepath.Join("testdata", "ecommerce_models")
	gen, err := generate.NewMigrationGeneratorForDriver(modelsDir, t.TempDir(), core.DriverPostgreSQL)
	require.NoError(t, err)

	plan, err := gen.Plan(generate.GenerateOptions{WithDown: true})
	require.NoError(t, err)
	require.Contains(t, plan.UpSQL, `"billing_address_id" BIGINT,`)
	require.Contains(t, plan.UpSQL, `"shipping_address_id" BIGINT,`)
	require.Contains(t, plan.UpSQL, `"profile" BIGINT UNIQUE`)
	require.Contains(t, plan.UpSQL, `"shipping" BIGINT UNIQUE`)
	require.Contains(t, plan.UpSQL, `FOREIGN KEY ("billing_address_id") REFERENCES addresses (id) ON DELETE SET NULL`)
	require.Contains(t, plan.UpSQL, `FOREIGN KEY ("shipping_address_id") REFERENCES addresses (id) ON DELETE SET NULL`)
	require.Contains(t, plan.UpSQL, `FOREIGN KEY ("profile") REFERENCES customer_profiles (id)`)
	require.Contains(t, plan.UpSQL, `FOREIGN KEY ("shipping") REFERENCES shipping (id)`)
	require.NotEmpty(t, plan.DownSQL)
}
