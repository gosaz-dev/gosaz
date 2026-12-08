// Package config loads application configuration from YAML files, local .env
// files, and GOSAZ_* environment variables into typed settings structs.
//
// Callers create a Config with NewConfig and decode it into a Settings value
// via LoadSettings. Settings groups subsections such as AppSettings,
// ServerSettings, DatabaseSettings, SecuritySettings, LoggingSettings,
// AdminSettings, and ErrorSettings. Getenv and LookupEnv read prefixed
// environment variables directly.
//
// Packages server, db, log, and admin consume Config and Settings during
// application startup.
//
// See https://gosaz-dev.github.io/gosaz/docs/configuration for the guide.
package config
