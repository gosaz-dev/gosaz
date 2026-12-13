package project

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/templates"
	"github.com/gosaz-dev/gosaz/config"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func TestNewAdvancedTemplateWritesCompleteCommentedConfig(t *testing.T) {
	for _, tc := range []struct {
		name       string
		database   string
		wantDriver string
		wantName   string
	}{
		{name: "postgres", database: "postgres", wantDriver: "postgres", wantName: "gosaz_db"},
		{name: "sqlite", database: "sqlite", wantDriver: "sqlite3", wantName: "./gosaz.db"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			projectPath := filepath.Join(t.TempDir(), "adv")
			require.NoError(t, createProjectStructure(projectPath, "adv", templates.TemplateAdvanced, tc.database, false))

			raw, err := os.ReadFile(filepath.Join(projectPath, "config", "config.yaml"))
			require.NoError(t, err)
			content := string(raw)

			// Valid YAML with every top-level section present.
			var parsed map[string]any
			require.NoError(t, yaml.Unmarshal(raw, &parsed))
			for _, section := range []string{
				"app", "server", "database", "security", "admin",
				"auth", "identity", "apps", "migrate", "logging", "errors",
			} {
				_, ok := parsed[section]
				require.True(t, ok, "advanced config.yaml must contain top-level section %q", section)
			}

			// Chosen database driver and name are reflected in the generated config.
			dbMap, ok := parsed["database"].(map[string]any)
			require.True(t, ok)
			require.Equal(t, tc.wantDriver, dbMap["driver"])
			require.Equal(t, tc.wantName, dbMap["name"])
			_, hasDBPassword := dbMap["password"]
			require.False(t, hasDBPassword, "advanced config.yaml must not write database.password as an active value")

			// Non-secret scaffold overrides match the simple template's runtime wiring.
			srvMap, ok := parsed["server"].(map[string]any)
			require.True(t, ok)
			require.Equal(t, "./static", srvMap["static_files_path"])

			// Secrets stay in .env only, never in config.yaml.
			envValues := readDotEnv(t, filepath.Join(projectPath, ".env"))
			require.NotContains(t, content, envValues["GOSAZ_SECURITY_SECRET_KEY"])
			require.NotContains(t, content, envValues["GOSAZ_SECURITY_SESSION_SECRET"])
			require.Contains(t, content, "GOSAZ_SECURITY_SECRET_KEY")
			require.Contains(t, content, "GOSAZ_SECURITY_SESSION_SECRET")
			require.Contains(t, content, "GOSAZ_DATABASE_PASSWORD")

			// Loading through config.NewConfig + LoadSettings yields no settings warnings.
			cfg := config.NewConfig()
			cfg.SetConfigFile(filepath.Join(projectPath, "config", "config.yaml"))
			require.NoError(t, cfg.ReadInConfig())
			require.Empty(t, cfg.SettingsWarnings())
			settings := config.LoadSettings(cfg)
			require.Equal(t, tc.wantDriver, settings.Database.Driver)
			require.Equal(t, tc.wantName, settings.Database.Name)
			require.Equal(t, "./static", settings.Server.StaticFilesPath)
		})
	}
}

func TestNewSimpleTemplateKeepsShortConfigUnchanged(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "simple")
	require.NoError(t, createProjectStructure(projectPath, "simple", templates.TemplateSimple, "sqlite", false))

	raw, err := os.ReadFile(filepath.Join(projectPath, "config", "config.yaml"))
	require.NoError(t, err)

	var parsed map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &parsed))

	// Simple config keeps only its short set of sections.
	require.Len(t, parsed, 5)
	for _, section := range []string{"database", "server", "admin", "logging", "security"} {
		_, ok := parsed[section]
		require.True(t, ok, "simple config.yaml must contain section %q", section)
	}
	_, hasErrors := parsed["errors"]
	require.False(t, hasErrors, "simple config.yaml must stay short and omit errors section")
}
