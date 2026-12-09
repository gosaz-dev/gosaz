package core

import (
	"testing"

	"github.com/gosaz-dev/gosaz/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func TestModelsDir(t *testing.T) {
	tests := []struct {
		name      string
		flagVal   string
		setFlag   bool
		configVal string
		setConfig bool
		nilConfig bool
		want      string
	}{
		{
			name:      "flag set overrides config",
			flagVal:   "./custom-models",
			setFlag:   true,
			configVal: "./services",
			setConfig: true,
			want:      "./custom-models",
		},
		{
			name:      "config only",
			configVal: "./services",
			setConfig: true,
			want:      "./services",
		},
		{
			name: "neither flag nor config",
			want: DefaultAppsDir,
		},
		{
			name:      "nil config falls back to default",
			nilConfig: true,
			want:      DefaultAppsDir,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := &cobra.Command{Use: "test"}
			cmd.Flags().String("models", "", "models dir")
			if tc.setFlag {
				if err := cmd.Flags().Set("models", tc.flagVal); err != nil {
					t.Fatalf("set models flag: %v", err)
				}
			}

			var cfg *config.Config
			if !tc.nilConfig {
				cfg = &config.Config{Viper: viper.New()}
				if tc.setConfig {
					cfg.Set(AppsDirConfigKey, tc.configVal)
				}
			}

			got := ModelsDir(&Context{Cmd: cmd, Config: cfg})
			if got != tc.want {
				t.Fatalf("ModelsDir() = %q, want %q", got, tc.want)
			}
		})
	}
}
