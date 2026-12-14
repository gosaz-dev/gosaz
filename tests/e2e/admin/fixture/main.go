package main

import (
	"context"
	"fmt"
	stdlog "log"
	"net/http"
	"os"
	"strings"

	"github.com/gosaz-dev/gosaz/admin"
	"github.com/gosaz-dev/gosaz/audit"
	"github.com/gosaz-dev/gosaz/config"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/identity"
	identitybackends "github.com/gosaz-dev/gosaz/identity/backends"
	identitymodels "github.com/gosaz-dev/gosaz/identity/models"
	gosazlog "github.com/gosaz-dev/gosaz/log"
	"github.com/gosaz-dev/gosaz/server"
	"github.com/gosaz-dev/gosaz/stores"
)

func main() {
	ctx := context.Background()
	cfg := config.NewConfig()
	settings := config.LoadSettings(cfg)

	logger, err := gosazlog.NewLoggerFromSettings(settings.Logging)
	if err != nil {
		stdlog.Fatal(err)
	}
	defer func() { _ = logger.Sync() }()

	database, err := db.NewDBFromConfig(cfg)
	if err != nil {
		stdlog.Fatalf("connect database: %v", err)
	}
	defer database.Close()
	if err := database.PingContext(ctx); err != nil {
		stdlog.Fatalf("ping database: %v", err)
	}

	srv, err := buildServer(ctx, cfg, settings, logger, database)
	if err != nil {
		stdlog.Fatal(err)
	}

	fmt.Printf("Admin E2E fixture listening on http://%s:%s (admin: %s)\n",
		settings.Server.Host, settings.Server.Port, settings.Admin.Path)
	if err := srv.StartWithGracefulShutdown(); err != nil {
		stdlog.Fatal(err)
	}
}

func buildServer(
	ctx context.Context,
	cfg *config.Config,
	settings *config.Settings,
	logger *gosazlog.Logger,
	database *db.DB,
) (*server.Server, error) {
	if err := ensureSchema(ctx, database); err != nil {
		return nil, fmt.Errorf("ensure schema: %w", err)
	}

	idSys, err := identity.SetupIdentitySystem(database, nil)
	if err != nil {
		return nil, fmt.Errorf("setup identity: %w", err)
	}

	adminUser := strings.TrimSpace(os.Getenv("GOSAZ_ADMIN_USERNAME"))
	if adminUser == "" {
		adminUser = "admin"
	}
	adminPass := os.Getenv("GOSAZ_ADMIN_PASSWORD")
	if adminPass == "" {
		adminPass = "admin123"
	}
	if err := ensureSuperuser(ctx, idSys, adminUser, adminPass); err != nil {
		return nil, fmt.Errorf("seed superuser: %w", err)
	}

	adminSite := admin.NewSite("admin")
	uiCfg := adminSite.GetUIConfig()
	uiCfg.Prefix = settings.Admin.Path
	adminSite.WithUIConfig(uiCfg)
	adminSite.SetDB(database)

	if err := adminSite.UseDatabaseStores(ctx); err != nil {
		return nil, fmt.Errorf("admin database stores: %w", err)
	}
	adminSite.SetUserStore(idSys.UserRepo)
	adminSite.SetLoginAuthenticator(identitybackends.NewStaffLoginAuthenticator(identitybackends.NewPasswordBackend(idSys.UserRepo)))

	if err := registerAdmin(ctx, adminSite); err != nil {
		return nil, fmt.Errorf("register admin: %w", err)
	}

	adminAPIPath := strings.TrimRight(settings.Admin.Path, "/") + "/api"
	hasExempt := false
	for _, p := range settings.Security.CSRFExemptPaths {
		if p == adminAPIPath {
			hasExempt = true
			break
		}
	}
	if !hasExempt {
		settings.Security.CSRFExemptPaths = append(settings.Security.CSRFExemptPaths, adminAPIPath)
	}

	srv, err := server.NewServer(cfg, settings, logger, server.WithDatabase(database))
	if err != nil {
		return nil, fmt.Errorf("new server: %w", err)
	}
	srv.Health().RegisterFunc("database", func(ctx context.Context) error {
		return database.PingContext(ctx)
	})
	adminPath := strings.TrimRight(settings.Admin.Path, "/")
	if adminPath == "" {
		adminPath = "/admin"
	}
	srv.RegisterRoutes(func(router *server.Router) {
		router.Mount(adminPath, adminSite.Handler())
		if adminPath != "/" {
			router.Get(adminPath, func(w http.ResponseWriter, req *http.Request) {
				http.Redirect(w, req, adminPath+"/", http.StatusPermanentRedirect)
			})
		}
	})
	return srv, nil
}

func ensureSchema(ctx context.Context, database *db.DB) error {
	if err := stores.Migrate(ctx, database); err != nil {
		return fmt.Errorf("migrate stores: %w", err)
	}
	if err := identity.Migrate(ctx, database); err != nil {
		return fmt.Errorf("migrate identity: %w", err)
	}
	if err := audit.NewSQLSink(database).EnsureSchema(ctx); err != nil {
		return fmt.Errorf("migrate audit: %w", err)
	}

	var ddl string
	if database.Driver == "postgres" || database.Driver == "postgresql" {
		ddl = postgresFixtureDDL
	} else {
		ddl = sqliteFixtureDDL
	}
	if _, err := database.ExecContext(ctx, ddl); err != nil {
		return fmt.Errorf("create fixture tables: %w", err)
	}
	return nil
}

func ensureSuperuser(ctx context.Context, idSys *identity.IdentitySystem, username, password string) error {
	if existing, err := idSys.UserRepo.GetByUsername(ctx, username); err == nil && existing != nil {
		return nil
	}
	email := username
	if !strings.Contains(email, "@") {
		email = username + "@example.local"
	}
	hash, err := identity.HashPassword(password)
	if err != nil {
		return err
	}
	return idSys.UserRepo.Create(ctx, &identitymodels.User{
		Username:      username,
		Email:         email,
		Password:      hash,
		FirstName:     "Admin",
		LastName:      "Operator",
		IsActive:      true,
		IsStaff:       true,
		IsSuperuser:   true,
		EmailVerified: true,
	})
}

const postgresFixtureDDL = `
CREATE TABLE IF NOT EXISTS categories (
	id BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
	parent_id BIGINT REFERENCES categories(id) ON DELETE SET NULL,
	name VARCHAR(120) NOT NULL,
	slug VARCHAR(140) NOT NULL UNIQUE,
	description TEXT,
	sort_order INTEGER NOT NULL DEFAULT 0,
	level INTEGER NOT NULL DEFAULT 0,
	is_active BOOLEAN NOT NULL DEFAULT TRUE,
	created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
	updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS products (
	id BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
	category_id BIGINT NOT NULL,
	name VARCHAR(200) NOT NULL,
	slug VARCHAR(220) NOT NULL UNIQUE,
	sku VARCHAR(64) NOT NULL UNIQUE,
	price NUMERIC(10,2) NOT NULL,
	stock_quantity INTEGER NOT NULL DEFAULT 0,
	is_active BOOLEAN NOT NULL DEFAULT TRUE,
	created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
	CONSTRAINT fk_products_category_id FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS carts (
	id BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
	session_token VARCHAR(128),
	status VARCHAR(24) NOT NULL DEFAULT 'active',
	created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
	updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS payments (
	id BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
	provider VARCHAR(40) NOT NULL DEFAULT 'demo_card',
	transaction_id VARCHAR(100) NOT NULL UNIQUE,
	amount NUMERIC(10,2) NOT NULL,
	currency VARCHAR(8) NOT NULL DEFAULT 'USD',
	status VARCHAR(24) NOT NULL DEFAULT 'succeeded',
	created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);
`

const sqliteFixtureDDL = `
CREATE TABLE IF NOT EXISTS categories (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	parent_id INTEGER REFERENCES categories(id) ON DELETE SET NULL,
	name VARCHAR(120) NOT NULL,
	slug VARCHAR(140) NOT NULL UNIQUE,
	description TEXT,
	sort_order INTEGER NOT NULL DEFAULT 0,
	level INTEGER NOT NULL DEFAULT 0,
	is_active INTEGER NOT NULL DEFAULT 1,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS products (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	category_id INTEGER NOT NULL,
	name VARCHAR(200) NOT NULL,
	slug VARCHAR(220) NOT NULL UNIQUE,
	sku VARCHAR(64) NOT NULL UNIQUE,
	price NUMERIC(10,2) NOT NULL,
	stock_quantity INTEGER NOT NULL DEFAULT 0,
	is_active INTEGER NOT NULL DEFAULT 1,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	CONSTRAINT fk_products_category_id FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS carts (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	session_token VARCHAR(128),
	status VARCHAR(24) NOT NULL DEFAULT 'active',
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS payments (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	provider VARCHAR(40) NOT NULL DEFAULT 'demo_card',
	transaction_id VARCHAR(100) NOT NULL UNIQUE,
	amount NUMERIC(10,2) NOT NULL,
	currency VARCHAR(8) NOT NULL DEFAULT 'USD',
	status VARCHAR(24) NOT NULL DEFAULT 'succeeded',
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
