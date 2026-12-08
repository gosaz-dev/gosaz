// Package filter parses structured query filters and applies them to ORM
// querysets with allowlist-based security controls.
//
// Callers define allowed filters on a FilterSet[T] (NewFilterSet) using Filter
// implementations such as BaseFilter, RelatedFilter, and CustomFilter
// (RegisterCustom). Parser (NewParser) parses query strings into a FilterNode
// tree constrained by SecurityConfig; QueryBuilder (NewQueryBuilder) and
// ExpressionConverter translate nodes into ORM expressions. Saved filters can
// be persisted through FilterStorage and DatabaseFilterStorage.
//
// Package orm executes the resulting expressions on orm.QuerySet, package api
// integrates FilterSet with viewsets via ApplyFilterSetToViewSet, and package
// db backs DatabaseFilterStorage.
//
// See https://gosaz-dev.github.io/gosaz/docs/filtering for the guide.
package filter
