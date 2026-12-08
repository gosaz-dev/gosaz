// Package registry provides thread-safe process-wide registries for models,
// generic types, plugins, and framework extensions.
//
// ModelRegistry (Global) stores ModelInfo records through RegisterModel,
// GetModel, and GetAllModels. TypeRegistry tracks generic TypeInfo[T] entries
// via Register and Get. PluginRegistry (RegisterPlugin, Plugin) and
// ExtensionRegistry (RegisterExtension, Extension) store registered plugins
// and extensions. Admin and API plugin hooks are not implemented;
// RegisterPlugin rejects plugins implementing AdminPlugin or APIPlugin with
// a NotImplemented error.
package registry
