// Package generator parses Gosaz schema definitions from Go ASTs and generates
// model code and REST API scaffolding.
//
// Generator (NewGenerator) coordinates ASTParser (NewASTParser) and Writer
// (NewWriter) to inspect schema files, build ModelDefinition, FieldDefinition,
// RelationDefinition, and MetaDefinition values, report unparsed expressions
// as Diagnostic entries, and write generated gen.go files. When SetGenerateAPI
// is enabled, it validates models with ValidateAPIModels and scaffolds api.go
// if absent.
//
// It reads model declarations written with package schema, emits code that
// targets packages orm, validate, and api, and is invoked by the saz generate
// command in package cli.
//
// See https://gosaz-dev.github.io/gosaz/docs/codegen for the guide.
package generator
