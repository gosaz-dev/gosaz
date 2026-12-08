// Package registry provides thread-safe process-wide registries for models,
// generic types, plugins, and framework extensions.
//
// ModelRegistry (Global) stores ModelInfo records through RegisterModel,
// GetModel, and GetAllModels. TypeRegistry tracks generic TypeInfo[T] entries
// via Register and Get. PluginRegistry (RegisterPlugin, Plugin) and
// ExtensionRegistry (RegisterExtension, Extension) manage modular hooks for
// model, API, and admin integrations.
//
// Packages orm, api, and admin can query these registries at runtime to
// discover registered models, plugins, and extensions.
package registry
