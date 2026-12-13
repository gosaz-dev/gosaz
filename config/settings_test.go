package config

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/viper"
)

func TestLoadSettingsIncludesJWTKeyRotation(t *testing.T) {
	cfg := &Config{Viper: viper.New()}
	cfg.Set("security.secret_key_id", "current")
	cfg.Set("security.token_max_lifetime", "12h")
	cfg.Set("security.previous_secret_keys", []map[string]interface{}{{"id": "previous", "key": "previous-secret", "verify_until": "2030-01-02T03:04:05Z"}})
	settings := LoadSettings(cfg)
	if settings.Security.SecretKeyID != "current" || settings.Security.TokenMaxLifetime != 12*time.Hour {
		t.Fatalf("rotation settings not loaded: %+v", settings.Security)
	}
	wantDeadline := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	keys := settings.Security.PreviousSecretKeys
	if len(keys) != 1 || keys[0].ID != "previous" || keys[0].Key != "previous-secret" || !keys[0].VerifyUntil.Equal(wantDeadline) {
		t.Fatalf("previous key settings not loaded: %+v", keys)
	}
}

func TestLoadSettings(t *testing.T) {
	cfg := NewConfig()
	settings := LoadSettings(cfg)

	if settings == nil {
		t.Fatal("LoadSettings() returned nil")
	}
}

func TestLoadSettings_AppSettings(t *testing.T) {
	cfg := NewConfig()
	settings := LoadSettings(cfg)

	tests := []struct {
		name     string
		got      string
		expected string
	}{
		{"Name", settings.App.Name, "gosaz"},
		{"Env", settings.App.Env, "development"},
		{"Version", settings.App.Version, "0.1.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("App.%s = %q, want %q", tt.name, tt.got, tt.expected)
			}
		})
	}

	// Regression for #290: debug is opt-in.
	if settings.App.Debug != false {
		t.Errorf("App.Debug = %v, want false", settings.App.Debug)
	}
}

func TestLoadSettings_ServerSettings(t *testing.T) {
	cfg := NewConfig()
	settings := LoadSettings(cfg)

	tests := []struct {
		name     string
		got      string
		expected string
	}{
		{"Host", settings.Server.Host, "localhost"},
		{"Port", settings.Server.Port, "8000"},
		{"HealthCheckPath", settings.Server.HealthCheckPath, "/health"},
		{"MetricsPath", settings.Server.MetricsPath, "/metrics"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("Server.%s = %q, want %q", tt.name, tt.got, tt.expected)
			}
		})
	}

	testsInt := []struct {
		name     string
		got      int
		expected int
	}{
		{"ReadTimeout", settings.Server.ReadTimeout, 30},
		{"WriteTimeout", settings.Server.WriteTimeout, 30},
		{"GracefulTimeout", settings.Server.GracefulTimeout, 30},
	}

	durationTests := []struct {
		name     string
		got      time.Duration
		expected time.Duration
	}{
		{"ConnMaxLifetime", settings.Database.ConnMaxLifetime, 5 * time.Minute},
		{"ConnMaxIdleTime", settings.Database.ConnMaxIdleTime, 2 * time.Minute},
	}
	for _, tt := range durationTests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("Database.%s = %v, want %v", tt.name, tt.got, tt.expected)
			}
		})
	}

	for _, tt := range testsInt {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("Server.%s = %d, want %d", tt.name, tt.got, tt.expected)
			}
		})
	}

	if settings.Server.MetricsEnabled != false {
		t.Errorf("Server.MetricsEnabled = %v, want false", settings.Server.MetricsEnabled)
	}
	if settings.Server.EnableProfiling != false {
		t.Errorf("Server.EnableProfiling = %v, want false", settings.Server.EnableProfiling)
	}
}

func TestLoadSettings_DatabaseSettings(t *testing.T) {
	cfg := NewConfig()
	settings := LoadSettings(cfg)

	tests := []struct {
		name     string
		got      string
		expected string
	}{
		{"Driver", settings.Database.Driver, "postgres"},
		{"Host", settings.Database.Host, "localhost"},
		{"User", settings.Database.User, "postgres"},
		{"Password", settings.Database.Password, ""},
		{"Name", settings.Database.Name, "gosaz"},
		{"SSLMode", settings.Database.SSLMode, "disable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("Database.%s = %q, want %q", tt.name, tt.got, tt.expected)
			}
		})
	}

	testsInt := []struct {
		name     string
		got      int
		expected int
	}{
		{"Port", settings.Database.Port, 5432},
		{"MaxOpenConns", settings.Database.MaxOpenConns, 25},
		{"MaxIdleConns", settings.Database.MaxIdleConns, 10},
	}

	for _, tt := range testsInt {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("Database.%s = %d, want %d", tt.name, tt.got, tt.expected)
			}
		})
	}
}

func TestLoadSettings_SecuritySettings(t *testing.T) {
	cfg := NewConfig()
	settings := LoadSettings(cfg)

	got := map[string]string{
		"SecretKey":     settings.Security.SecretKey,
		"SessionSecret": settings.Security.SessionSecret,
	}
	want := map[string]string{
		"SecretKey":     cfg.GetString("security.secret_key", ""),
		"SessionSecret": cfg.GetString("security.session_secret", ""),
	}

	for name, v := range got {
		t.Run(name, func(t *testing.T) {
			if v == "" {
				t.Errorf("Security.%s is empty", name)
			}
			if v == "change-me-in-production" {
				t.Errorf("Security.%s ships the placeholder secret", name)
			}
			if v != want[name] {
				t.Errorf("Security.%s = %q, want configured %q", name, v, want[name])
			}
		})
	}
}

func TestLoadSettings_AdminSettings(t *testing.T) {
	cfg := NewConfig()
	settings := LoadSettings(cfg)

	tests := []struct {
		name     string
		got      string
		expected string
	}{
		{"Path", settings.Admin.Path, "/admin"},
		{"Title", settings.Admin.Title, "gosaz Admin"},
		{"HeaderTitle", settings.Admin.HeaderTitle, "gosaz"},
		{"SiteName", settings.Admin.SiteName, "gosaz"},
		{"UIDevURL", settings.Admin.UIDevURL, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("Admin.%s = %q, want %q", tt.name, tt.got, tt.expected)
			}
		})
	}

	if settings.Admin.Enabled != true {
		t.Errorf("Admin.Enabled = %v, want true", settings.Admin.Enabled)
	}

	cfg.Set("admin.ui_dev_url", "http://localhost:5173")
	if got := LoadSettings(cfg).Admin.UIDevURL; got != "http://localhost:5173" {
		t.Errorf("Admin.UIDevURL = %q, want %q", got, "http://localhost:5173")
	}
}

func TestLoadSettings_LoggingSettings(t *testing.T) {
	cfg := NewConfig()
	settings := LoadSettings(cfg)

	if settings.Logging.Level != "info" {
		t.Errorf("Logging.Level = %q, want 'info'", settings.Logging.Level)
	}
	if settings.Logging.Format != "json" {
		t.Errorf("Logging.Format = %q, want 'json'", settings.Logging.Format)
	}
}

func TestLoadSettings_LoggingFormatDefaultsByDebug(t *testing.T) {
	t.Run("debug defaults to compact console", func(t *testing.T) {
		cfg := NewConfig()
		cfg.Set("app.debug", true)
		settings := LoadSettings(cfg)
		if settings.Logging.Format != "console" {
			t.Errorf("Logging.Format = %q, want 'console' when app.debug is true", settings.Logging.Format)
		}
	})

	t.Run("explicit logging.format overrides debug default", func(t *testing.T) {
		cfg := NewConfig()
		cfg.Set("app.debug", true)
		cfg.Set("logging.format", "json")
		settings := LoadSettings(cfg)
		if settings.Logging.Format != "json" {
			t.Errorf("Logging.Format = %q, want 'json' when explicitly set", settings.Logging.Format)
		}
	})

	t.Run("explicit logging.format overrides production default", func(t *testing.T) {
		cfg := NewConfig()
		cfg.Set("app.debug", false)
		cfg.Set("logging.format", "console")
		settings := LoadSettings(cfg)
		if settings.Logging.Format != "console" {
			t.Errorf("Logging.Format = %q, want 'console' when explicitly set", settings.Logging.Format)
		}
	})
}

func TestLoadSettings_LoggingOutputs(t *testing.T) {
	cfg := NewConfig()
	cfg.Set("logging.outputs", []map[string]interface{}{
		{"type": "console", "enabled": true},
		{"type": "file", "enabled": true, "level": "warn", "path": "logs/app.log"},
	})
	settings := LoadSettings(cfg)

	want := []LoggingOutputConfig{
		{Type: "console", Enabled: true},
		{Type: "file", Enabled: true, Level: "warn", Path: "logs/app.log"},
	}
	if len(settings.Logging.Outputs) != len(want) {
		t.Fatalf("Logging.Outputs = %+v, want %+v", settings.Logging.Outputs, want)
	}
	for i := range want {
		if settings.Logging.Outputs[i] != want[i] {
			t.Errorf("Logging.Outputs[%d] = %+v, want %+v", i, settings.Logging.Outputs[i], want[i])
		}
	}
}

func TestLoadSettings_ErrorSettings(t *testing.T) {
	cfg := NewConfig()
	settings := LoadSettings(cfg)

	// ProblemDetails
	if settings.Errors.ProblemDetails.TypeBaseURL != "https://api.example.com/problems" {
		t.Errorf("ProblemDetails.TypeBaseURL = %q, unexpected", settings.Errors.ProblemDetails.TypeBaseURL)
	}
	if settings.Errors.ProblemDetails.IncludeStackTrace != false {
		t.Error("ProblemDetails.IncludeStackTrace should be false")
	}

	// RequestID
	if settings.Errors.RequestID.HeaderName != "X-Request-ID" {
		t.Errorf("RequestID.HeaderName = %q, want 'X-Request-ID'", settings.Errors.RequestID.HeaderName)
	}
	if settings.Errors.RequestID.GenerateIfMissing != true {
		t.Error("RequestID.GenerateIfMissing should be true")
	}

	// Sanitization
	if settings.Errors.Sanitization.HideDatabaseErrors != true {
		t.Error("Sanitization.HideDatabaseErrors should be true")
	}
	if settings.Errors.Sanitization.HideStackTraces != true {
		t.Error("Sanitization.HideStackTraces should be true")
	}
	if settings.Errors.Sanitization.RedactPII != true {
		t.Error("Sanitization.RedactPII should be true")
	}

	// Idempotency
	if settings.Errors.Idempotency.Enabled != true {
		t.Error("Idempotency.Enabled should be true")
	}
	if settings.Errors.Idempotency.HeaderName != "Idempotency-Key" {
		t.Errorf("Idempotency.HeaderName = %q, want 'Idempotency-Key'", settings.Errors.Idempotency.HeaderName)
	}

	// HTTP
	if settings.Errors.HTTP.IncludeRetryAfter != true {
		t.Error("HTTP.IncludeRetryAfter should be true")
	}
	if settings.Errors.HTTP.IncludeLinkHeader != true {
		t.Error("HTTP.IncludeLinkHeader should be true")
	}
}

func TestSettings_Struct(t *testing.T) {
	settings := &Settings{
		App: AppSettings{
			Name:    "test-app",
			Env:     "production",
			Version: "1.0.0",
			Debug:   false,
		},
		Server: ServerSettings{
			Host:         "0.0.0.0",
			Port:         "8080",
			ReadTimeout:  60,
			WriteTimeout: 60,
		},
		Database: DatabaseSettings{
			Driver:   "mysql",
			Host:     "db.example.com",
			Port:     3306,
			User:     "admin",
			Password: "secret",
			Name:     "production_db",
		},
		Security: SecuritySettings{
			SecretKey:     "production-secret-key",
			SessionSecret: "session-secret",
		},
		Admin: AdminSettings{
			Enabled:     true,
			Path:        "/dashboard",
			Title:       "Admin Panel",
			HeaderTitle: "Dashboard",
			SiteName:    "MyApp",
		},
	}

	if settings.App.Name != "test-app" {
		t.Errorf("App.Name = %q, want 'test-app'", settings.App.Name)
	}
	if settings.Server.Port != "8080" {
		t.Errorf("Server.Port = %q, want '8080'", settings.Server.Port)
	}
	if settings.Database.Driver != "mysql" {
		t.Errorf("Database.Driver = %q, want 'mysql'", settings.Database.Driver)
	}
}

func TestAppSettings_Struct(t *testing.T) {
	app := AppSettings{
		Name:    "myapp",
		Env:     "staging",
		Version: "2.0.0",
		Debug:   true,
	}

	if app.Name != "myapp" {
		t.Errorf("Name = %q, want 'myapp'", app.Name)
	}
	if app.Env != "staging" {
		t.Errorf("Env = %q, want 'staging'", app.Env)
	}
}

func TestServerSettings_Struct(t *testing.T) {
	server := ServerSettings{
		Host:            "127.0.0.1",
		Port:            "3000",
		ReadTimeout:     15,
		WriteTimeout:    15,
		StaticFilesPath: "/static",
		HealthCheckPath: "/healthz",
		MetricsEnabled:  true,
		MetricsPath:     "/metrics",
		GracefulTimeout: 10,
		MaxRequestSize:  5 * 1024 * 1024,
		EnableProfiling: true,
	}

	if server.Port != "3000" {
		t.Errorf("Port = %q, want '3000'", server.Port)
	}
	if !server.MetricsEnabled {
		t.Error("MetricsEnabled should be true")
	}
}

func TestDatabaseSettings_Struct(t *testing.T) {
	db := DatabaseSettings{
		Driver:          "postgres",
		Host:            "localhost",
		User:            "user",
		Password:        "pass",
		Name:            "db",
		SSLMode:         "require",
		Port:            5432,
		MaxOpenConns:    100,
		MaxIdleConns:    20,
		ConnMaxLifetime: 10 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}

	if db.Driver != "postgres" {
		t.Errorf("Driver = %q, want 'postgres'", db.Driver)
	}
	if db.MaxOpenConns != 100 {
		t.Errorf("MaxOpenConns = %d, want 100", db.MaxOpenConns)
	}
}

func TestSecuritySettings_Struct(t *testing.T) {
	security := SecuritySettings{
		SecretKey:     "key1",
		SessionSecret: "key3",
	}

	if security.SecretKey != "key1" {
		t.Errorf("SecretKey = %q, want 'key1'", security.SecretKey)
	}
}

func TestAdminSettings_Struct(t *testing.T) {
	admin := AdminSettings{
		Path:        "/admin",
		Title:       "Admin",
		HeaderTitle: "Header",
		SiteName:    "Site",
		Enabled:     true,
	}

	if !admin.Enabled {
		t.Error("Enabled should be true")
	}
}

func TestLoadSettings_TrustedProxiesFromEnv(t *testing.T) {
	t.Setenv("GOSAZ_SERVER_TRUSTED_PROXIES", "10.0.0.0/8, 127.0.0.1")
	settings := LoadSettings(NewConfig())
	want := []string{"10.0.0.0/8", "127.0.0.1"}
	if len(settings.Server.TrustedProxies) != len(want) {
		t.Fatalf("TrustedProxies = %q, want %q", settings.Server.TrustedProxies, want)
	}
	for i := range want {
		if settings.Server.TrustedProxies[i] != want[i] {
			t.Fatalf("TrustedProxies = %q, want %q", settings.Server.TrustedProxies, want)
		}
	}
}

func TestLoadSettings_TrustedProxiesDefaultEmpty(t *testing.T) {
	if got := LoadSettings(NewConfig()).Server.TrustedProxies; len(got) != 0 {
		t.Fatalf("TrustedProxies default = %q, want empty", got)
	}
}

func TestLoadSettings_CSRFTrustedOrigins(t *testing.T) {
	want := []string{"https://app.example.com", "http://localhost:3000"}
	t.Run("YAML", func(t *testing.T) {
		cfg := &Config{Viper: viper.New()}
		cfg.SetConfigType("yaml")
		if err := cfg.ReadConfig(strings.NewReader("security:\n  csrf_trusted_origins:\n    - https://app.example.com\n    - http://localhost:3000\n")); err != nil {
			t.Fatal(err)
		}
		if got := LoadSettings(cfg).Security.CSRFTrustedOrigins; !slices.Equal(got, want) {
			t.Fatalf("CSRFTrustedOrigins = %q, want %q", got, want)
		}
	})
	t.Run("environment", func(t *testing.T) {
		t.Setenv("GOSAZ_SECURITY_CSRF_TRUSTED_ORIGINS", "https://app.example.com, http://localhost:3000")
		if got := LoadSettings(NewConfig()).Security.CSRFTrustedOrigins; !slices.Equal(got, want) {
			t.Fatalf("CSRFTrustedOrigins = %q, want %q", got, want)
		}
	})
}

func TestLoadSettings_AuthSettings(t *testing.T) {
	t.Run("default empty", func(t *testing.T) {
		settings := LoadSettings(NewConfig())
		if settings.Auth.UserModel != "" {
			t.Errorf("Auth.UserModel = %q, want empty", settings.Auth.UserModel)
		}
	})

	t.Run("configured", func(t *testing.T) {
		cfg := &Config{Viper: viper.New()}
		cfg.Set("auth.user_model", "auth.User")
		settings := LoadSettings(cfg)
		if settings.Auth.UserModel != "auth.User" {
			t.Errorf("Auth.UserModel = %q, want %q", settings.Auth.UserModel, "auth.User")
		}
	})
}
