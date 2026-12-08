// Package admin provides a model administration site with a REST backend and
// an embedded React UI.
//
// Applications create a Site with NewSite, configure models with NewConfig and
// Config[T], and register them via Register or RegisterWithSite to produce an
// Admin[T]. Model views can be customized with Action (NewAction), Fieldset
// (NewFieldset), Filter, InlineConfig, Extension, HistoryManager, and
// UIConfig (DefaultUIConfig).
//
// Site.SetDB and Site.UseDatabaseStores bind persistence through package db,
// Site.Handler mounts the admin API and UI onto a server.Router, and
// Site.SetUserStore connects admin authentication to package identity.
//
// See https://gosaz-dev.github.io/gosaz/docs/admin/overview for the guide.
package admin
