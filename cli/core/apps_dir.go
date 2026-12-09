package core

// AppsDirConfigKey is the config key that names the root directory of the project's apps.
const AppsDirConfigKey = "apps.dir"

// DefaultAppsDir is the apps root used when the config does not set apps.dir.
const DefaultAppsDir = "./app"

// ModelsDir returns the --models flag when the user set it, else apps.dir from config, else DefaultAppsDir.
func ModelsDir(ctx *Context) string {
	if ctx != nil && ctx.Cmd != nil && ctx.Cmd.Flags().Changed("models") {
		if dir, err := ctx.Cmd.Flags().GetString("models"); err == nil && dir != "" {
			return dir
		}
	}
	if ctx != nil && ctx.Config != nil && ctx.Config.Viper != nil {
		if dir := ctx.Config.GetString(AppsDirConfigKey, DefaultAppsDir); dir != "" {
			return dir
		}
	}
	return DefaultAppsDir
}
