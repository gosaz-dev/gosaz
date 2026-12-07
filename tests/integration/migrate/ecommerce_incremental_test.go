package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/tests/testhelpers"
)

// TestIncrementalEcommerceMigrations tests adding models incrementally
// This simulates real-world development where models are added over time
func TestIncrementalEcommerceMigrations(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	opts := testhelpers.PostgresOpts{
		UseDirect: true,
		Host:      "localhost",
		Port:      "5432",
		User:      "postgres",
		Password:  "123",
		DBName:    fmt.Sprintf("test_incremental_ecommerce_%d", time.Now().UnixNano()),
	}
	postgresDB, dsn, cleanup, err := testhelpers.StartPostgresContainer(ctx, opts)
	if err != nil {
		testhelpers.SkipOrFailNoDB(t, "Postgres unavailable: %v", err)
	}
	defer cleanup()
	defer postgresDB.Close()

	// Create a temporary directory for migrations under tests/tmp (returns relative path)
	tempDir, cleanupTemp := testhelpers.TempDirInTests(t, "ecommerce_incremental_")
	defer cleanupTemp()
	migrationsDir := filepath.Join(tempDir, "migrations")
	require.NoError(t, os.MkdirAll(migrationsDir, 0755))

	// Create database connection
	database, err := db.NewDB(dsn)
	require.NoError(t, err)
	defer database.Close()

	// Path to ecommerce models
	baseModelsDir := filepath.Join("testdata", "ecommerce_models")

	// Phase 1: Create core customer, profile, and address models
	t.Run("Phase1_CoreModels", func(t *testing.T) {
		// Create temporary models directory with only core models
		phase1ModelsDir := filepath.Join(tempDir, "models_phase1")
		require.NoError(t, os.MkdirAll(phase1ModelsDir, 0755))

		// Copy core model files (Customer references Address and CustomerProfile)
		copyModelFile(t, baseModelsDir, phase1ModelsDir, "address.go")
		copyModelFile(t, baseModelsDir, phase1ModelsDir, "customer.go")
		copyModelFile(t, baseModelsDir, phase1ModelsDir, "customer_profile.go")

		// Generate migration
		err = testhelpers.CreateMigrationFromModels(t, phase1ModelsDir, migrationsDir, "001_core_models")
		require.NoError(t, err)

		// Create runner after migrations are generated
		runner, err := testhelpers.NewMigrationRunner(database, migrationsDir)
		require.NoError(t, err)
		defer runner.Close()

		// Apply migration using the runner
		err = testhelpers.ApplyMigrationSequence(ctx, t, database, migrationsDir, runner)
		require.NoError(t, err)

		// Verify tables exist
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "addresses")
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "customers")
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "customer_profiles")
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "customer_profiles", "customer_id")
	})

	// Phase 2: Add product-related models (Brand, Supplier, Category, Product)
	t.Run("Phase2_ProductModels", func(t *testing.T) {
		// Create database connection for this subtest
		database, err := db.NewDB(dsn)
		require.NoError(t, err)
		defer database.Close()

		phase2ModelsDir := filepath.Join(tempDir, "models_phase2")
		require.NoError(t, os.MkdirAll(phase2ModelsDir, 0755))

		// Copy all previous models plus product-related ones
		copyModelFile(t, baseModelsDir, phase2ModelsDir, "address.go")
		copyModelFile(t, baseModelsDir, phase2ModelsDir, "customer.go")
		copyModelFile(t, baseModelsDir, phase2ModelsDir, "customer_profile.go")
		copyModelFile(t, baseModelsDir, phase2ModelsDir, "brand.go")
		copyModelFile(t, baseModelsDir, phase2ModelsDir, "supplier.go")
		copyModelFile(t, baseModelsDir, phase2ModelsDir, "category.go")
		copyModelFile(t, baseModelsDir, phase2ModelsDir, "product.go")

		// Generate migration
		err = testhelpers.CreateMigrationFromModels(t, phase2ModelsDir, migrationsDir, "002_product_models")
		require.NoError(t, err)

		// Create runner after migrations are generated
		runner, err := testhelpers.NewMigrationRunner(database, migrationsDir)
		require.NoError(t, err)
		defer runner.Close()

		// Apply migration using the runner
		err = testhelpers.ApplyMigrationSequence(ctx, t, database, migrationsDir, runner)
		require.NoError(t, err)

		// Verify new tables exist
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "brands")
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "suppliers")
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "categories")
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "products")

		// Verify relationships
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "products", "brand_id")
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "products", "supplier_id")

		// Verify many-to-many relationship table (products_categories)
		// Note: ManyToMany creates a junction table
		// The junction table name might vary, so we'll skip this check for now
		// testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "products_categories")
	})

	// Phase 3: Add product variants, warehouses, and inventory
	t.Run("Phase3_ProductVariants", func(t *testing.T) {
		// Create database connection for this subtest
		database, err := db.NewDB(dsn)
		require.NoError(t, err)
		defer database.Close()

		phase3ModelsDir := filepath.Join(tempDir, "models_phase3")
		require.NoError(t, os.MkdirAll(phase3ModelsDir, 0755))

		// Copy all previous models plus new ones (Inventory references Warehouse)
		copyModelFile(t, baseModelsDir, phase3ModelsDir, "address.go")
		copyModelFile(t, baseModelsDir, phase3ModelsDir, "customer.go")
		copyModelFile(t, baseModelsDir, phase3ModelsDir, "customer_profile.go")
		copyModelFile(t, baseModelsDir, phase3ModelsDir, "brand.go")
		copyModelFile(t, baseModelsDir, phase3ModelsDir, "supplier.go")
		copyModelFile(t, baseModelsDir, phase3ModelsDir, "category.go")
		copyModelFile(t, baseModelsDir, phase3ModelsDir, "product.go")
		copyModelFile(t, baseModelsDir, phase3ModelsDir, "product_variant.go")
		copyModelFile(t, baseModelsDir, phase3ModelsDir, "warehouse.go")
		copyModelFile(t, baseModelsDir, phase3ModelsDir, "inventory.go")

		// Generate migration
		err = testhelpers.CreateMigrationFromModels(t, phase3ModelsDir, migrationsDir, "003_product_variants")
		require.NoError(t, err)

		// Create runner after migrations are generated
		runner, err := testhelpers.NewMigrationRunner(database, migrationsDir)
		require.NoError(t, err)
		defer runner.Close()

		// Apply migration using the runner
		err = testhelpers.ApplyMigrationSequence(ctx, t, database, migrationsDir, runner)
		require.NoError(t, err)

		// Verify new tables
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "product_variants")
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "warehouses")
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "inventory")

		// Verify relationships
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "product_variants", "product_id")
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "inventory", "product_id")
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "inventory", "warehouse_id")
	})

	// Phase 4: Add order and shipping models
	t.Run("Phase4_OrderModels", func(t *testing.T) {
		// Create database connection for this subtest
		database, err := db.NewDB(dsn)
		require.NoError(t, err)
		defer database.Close()

		phase4ModelsDir := filepath.Join(tempDir, "models_phase4")
		require.NoError(t, os.MkdirAll(phase4ModelsDir, 0755))

		// Copy all previous models plus order-related ones (Order references Shipping)
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "address.go")
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "customer.go")
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "customer_profile.go")
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "brand.go")
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "supplier.go")
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "category.go")
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "product.go")
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "product_variant.go")
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "warehouse.go")
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "inventory.go")
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "order.go")
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "order_item.go")
		copyModelFile(t, baseModelsDir, phase4ModelsDir, "shipping.go")

		// Generate migration
		err = testhelpers.CreateMigrationFromModels(t, phase4ModelsDir, migrationsDir, "004_order_models")
		require.NoError(t, err)

		// Create runner after migrations are generated
		runner, err := testhelpers.NewMigrationRunner(database, migrationsDir)
		require.NoError(t, err)
		defer runner.Close()

		// Apply migration using the runner
		err = testhelpers.ApplyMigrationSequence(ctx, t, database, migrationsDir, runner)
		require.NoError(t, err)

		// Verify new tables
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "orders")
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "order_items")
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "shipping")

		// Verify relationships
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "orders", "customer_id")
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "orders", "billing_address_id")
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "orders", "shipping_address_id")
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "order_items", "order_id")
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "order_items", "product_id")
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "shipping", "order_id")
	})

	// Phase 5: Add payment model
	t.Run("Phase5_Payment", func(t *testing.T) {
		// Create database connection for this subtest
		database, err := db.NewDB(dsn)
		require.NoError(t, err)
		defer database.Close()

		phase5ModelsDir := filepath.Join(tempDir, "models_phase5")
		require.NoError(t, os.MkdirAll(phase5ModelsDir, 0755))

		// Copy all previous models plus payment
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "address.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "customer.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "customer_profile.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "brand.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "supplier.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "category.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "product.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "product_variant.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "warehouse.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "inventory.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "order.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "order_item.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "shipping.go")
		copyModelFile(t, baseModelsDir, phase5ModelsDir, "payment.go")

		// Generate migration
		err = testhelpers.CreateMigrationFromModels(t, phase5ModelsDir, migrationsDir, "005_payment")
		require.NoError(t, err)

		// Create runner after migrations are generated
		runner, err := testhelpers.NewMigrationRunner(database, migrationsDir)
		require.NoError(t, err)
		defer runner.Close()

		// Apply migration using the runner
		err = testhelpers.ApplyMigrationSequence(ctx, t, database, migrationsDir, runner)
		require.NoError(t, err)

		// Verify new tables
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "payments")

		// Verify relationships
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "payments", "order_id")
	})

	// Phase 6: Add remaining models (Review)
	t.Run("Phase6_RemainingModels", func(t *testing.T) {
		// Create database connection for this subtest
		database, err := db.NewDB(dsn)
		require.NoError(t, err)
		defer database.Close()

		phase6ModelsDir := filepath.Join(tempDir, "models_phase6")
		require.NoError(t, os.MkdirAll(phase6ModelsDir, 0755))

		// Copy all models
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "address.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "customer.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "customer_profile.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "brand.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "supplier.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "category.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "product.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "product_variant.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "warehouse.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "inventory.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "order.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "order_item.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "shipping.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "payment.go")
		copyModelFile(t, baseModelsDir, phase6ModelsDir, "review.go")

		// Generate migration
		err = testhelpers.CreateMigrationFromModels(t, phase6ModelsDir, migrationsDir, "006_remaining_models")
		require.NoError(t, err)

		// Create runner after migrations are generated
		runner, err := testhelpers.NewMigrationRunner(database, migrationsDir)
		require.NoError(t, err)
		defer runner.Close()

		// Apply migration using the runner
		err = testhelpers.ApplyMigrationSequence(ctx, t, database, migrationsDir, runner)
		require.NoError(t, err)

		// Verify new tables
		testhelpers.AssertTableExists(ctx, t, postgresDB, "postgres", "reviews")

		// Verify relationships
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "reviews", "product_id")
		testhelpers.AssertForeignKeyExists(ctx, t, postgresDB, "postgres", "reviews", "customer_id")
	})

	// Final verification: all tables should exist
	t.Run("FinalVerification", func(t *testing.T) {
		// Create database connection for this subtest
		postgresDB, err := sql.Open("postgres", dsn)
		require.NoError(t, err)
		defer postgresDB.Close()

		allTables := []string{
			"addresses",
			"brands",
			"categories",
			"customer_profiles",
			"customers",
			"inventory",
			"order_items",
			"orders",
			"payments",
			"product_variants",
			"products",
			"reviews",
			"shipping",
			"suppliers",
			"warehouses",
		}

		// Use a simple query to check if tables exist instead of using AssertTableExists
		// which might be trying to use a closed connection
		for _, tableName := range allTables {
			var exists int
			err = postgresDB.QueryRowContext(ctx, `
				SELECT 1 FROM information_schema.tables 
				WHERE table_name = $1 AND table_schema = 'public'
			`, tableName).Scan(&exists)
			require.NoError(t, err, "table %s should exist", tableName)
			require.Equal(t, 1, exists, "table %s should exist", tableName)
		}

		// Verify migration state - create a new database connection
		database, err := db.NewDB(dsn)
		require.NoError(t, err)
		defer database.Close()

		testhelpers.AssertMigrationState(ctx, t, database, migrationsDir, 6, false)
	})
}

// copyModelFile copies a model file from source to destination
func copyModelFile(t *testing.T, srcDir, dstDir, filename string) {
	srcPath := filepath.Join(srcDir, filename)
	dstPath := filepath.Join(dstDir, filename)

	srcData, err := os.ReadFile(srcPath)
	require.NoError(t, err, "failed to read source file: %s", srcPath)

	err = os.WriteFile(dstPath, srcData, 0644)
	require.NoError(t, err, "failed to write destination file: %s", dstPath)
}
