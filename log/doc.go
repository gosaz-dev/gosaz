// Package log provides structured Go logging, dev console encoding, automatic
// secret redaction, and HTTP access-log middleware for Gosaz applications.
//
// Callers configure a *Logger from config.LoggingSettings, read request-scoped
// loggers via FromContext, and mount HTTP access logging through package
// server.
//
// See https://gosaz-dev.github.io/gosaz/docs/logging for the guide.
package log
