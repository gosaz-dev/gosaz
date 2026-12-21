package config

import (
	"strings"
	"testing"
)

func TestSettingsWarnings_MalformedLoggingOutputs(t *testing.T) {
	tests := []struct {
		name  string
		value interface{}
	}{
		{"scalar instead of list", "console"},
		{"list of scalars", []interface{}{"console", "file"}},
		{"wrong field type", []map[string]interface{}{{"type": "file", "enabled": map[string]interface{}{"x": 1}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewConfig()
			cfg.Set("logging.outputs", tt.value)

			settings := LoadSettings(cfg)
			if len(settings.Logging.Outputs) != 0 {
				t.Fatalf("Logging.Outputs = %+v, want none for a malformed list", settings.Logging.Outputs)
			}
			warnings := cfg.SettingsWarnings()
			if len(warnings) != 1 || !strings.Contains(warnings[0], "logging.outputs is malformed") {
				t.Fatalf("SettingsWarnings() = %q, want one logging.outputs warning", warnings)
			}
		})
	}
}

func TestSettingsWarnings_ValidOrMissingLoggingOutputs(t *testing.T) {
	cfg := NewConfig()
	if warnings := cfg.SettingsWarnings(); len(warnings) != 0 {
		t.Fatalf("SettingsWarnings() without logging.outputs = %q, want none", warnings)
	}

	cfg.Set("logging.outputs", []map[string]interface{}{
		{"type": "console", "enabled": true},
		{"type": "file", "enabled": true, "path": "logs/app.log"},
	})
	if warnings := cfg.SettingsWarnings(); len(warnings) != 0 {
		t.Fatalf("SettingsWarnings() with a valid list = %q, want none", warnings)
	}

	var nilCfg *Config
	if warnings := nilCfg.SettingsWarnings(); len(warnings) != 0 {
		t.Fatalf("nil Config SettingsWarnings() = %q, want none", warnings)
	}
}

func TestLoggingAccessSettingsDefaultsAndOverrides(t *testing.T) {
	cfg := NewConfig()
	settings := LoadSettings(cfg)

	if settings.Logging.Access.Quiet {
		t.Fatalf("Logging.Access.Quiet = true, want false by default")
	}
	wantSkip := []string{"/static/", "/admin/assets/"}
	if len(settings.Logging.Access.SkipPaths) != len(wantSkip) ||
		settings.Logging.Access.SkipPaths[0] != wantSkip[0] ||
		settings.Logging.Access.SkipPaths[1] != wantSkip[1] {
		t.Fatalf("Logging.Access.SkipPaths = %v, want %v", settings.Logging.Access.SkipPaths, wantSkip)
	}
	if len(settings.Logging.Access.Fields) != 0 {
		t.Fatalf("Logging.Access.Fields = %v, want empty", settings.Logging.Access.Fields)
	}

	cfg.Set("logging.access.quiet", true)
	cfg.Set("logging.access.skip_paths", []string{})
	cfg.Set("logging.access.fields", []string{"bytes", "ip"})
	overridden := LoadSettings(cfg)

	if !overridden.Logging.Access.Quiet {
		t.Fatalf("Logging.Access.Quiet = false, want true")
	}
	if len(overridden.Logging.Access.SkipPaths) != 0 {
		t.Fatalf("Logging.Access.SkipPaths = %v, want empty when overridden", overridden.Logging.Access.SkipPaths)
	}
	if len(overridden.Logging.Access.Fields) != 2 || overridden.Logging.Access.Fields[0] != "bytes" || overridden.Logging.Access.Fields[1] != "ip" {
		t.Fatalf("Logging.Access.Fields = %v, want [bytes ip]", overridden.Logging.Access.Fields)
	}
}
