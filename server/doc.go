// Package server provides the HTTP server, router, middleware stack, session
// management, and health check registry for Gosaz applications.
//
// Applications construct a Server with NewServer (typically passing
// WithDatabase), attach routes via Server.RegisterRoutes on a Router
// (NewRouter), and run with Start or StartWithGracefulShutdown. Built-in
// Middleware includes DefaultMiddlewares, CORS, CSRF, SecureHeaders,
// ErrorHandler, RequestIDMiddleware, RateLimitByIP, RateLimitByUser, and ETag,
// alongside SessionManager, HealthRegistry, RegisterHealthCheck, and Response.
//
// NewServer reads settings from package config, logs through package log, and
// serves routes mounted by packages api, admin, and identity.
//
// See https://gosaz-dev.github.io/gosaz/docs/server/overview for the guide.
package server
