package admin

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"unicode"

	"github.com/gosaz-dev/gosaz/admin/core"
	"github.com/gosaz-dev/gosaz/schema"
)

// knownFilterLookups mirrors the lookup suffixes handled by parseLookup in admin/core/admin_list.go.
var knownFilterLookups = map[string]bool{
	"exact":       true,
	"ne":          true,
	"gt":          true,
	"gte":         true,
	"lt":          true,
	"lte":         true,
	"contains":    true,
	"icontains":   true,
	"startswith":  true,
	"istartswith": true,
	"endswith":    true,
	"iendswith":   true,
	"in":          true,
	"isnull":      true,
}

type fieldEntry struct {
	name     string
	computed bool
}

type checkListOpts struct {
	allowComputed   bool
	allowMethod     bool
	allowLookupPath bool
	stripFilter     bool
}

// validateConfig checks that every field and relation name referenced in cfg
// exists on model T / schema s, and rejects contradictory or duplicate entries.
func validateConfig[T any](cfg *core.Config[T], s schema.Schema) error {
	if cfg == nil {
		return nil
	}

	var zero T
	typ := reflect.TypeOf(zero)
	for typ != nil && typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	typeName := ""
	if typ != nil {
		typeName = typ.Name()
		if typeName == "" {
			typeName = typ.String()
		}
	}

	fields := make(map[string]bool)
	relations := make(map[string]bool)
	if s != nil {
		tableName := s.Meta().TableName
		for _, f := range schema.FieldsOf(s) {
			fields[f.Name] = true
			if f.Type == schema.TypeForeignKey || f.Type == schema.TypeManyToMany || f.Type == schema.TypeOneToOne {
				relations[f.Name] = true
				if trimmed := strings.TrimSuffix(f.Name, "_id"); trimmed != "" && trimmed != f.Name {
					relations[trimmed] = true
				}
			}
		}
		for _, r := range s.Relations() {
			relations[r.Name] = true
			if trimmed := strings.TrimSuffix(r.Name, "_id"); trimmed != "" && trimmed != r.Name {
				relations[trimmed] = true
			}
			if fields[r.Name+"_id"] {
				relations[r.Name+"_id"] = true
			}
			if r.RelatedName != "" && (strings.EqualFold(r.To, typeName) || (tableName != "" && strings.EqualFold(r.To, tableName))) {
				relations[r.RelatedName] = true
			}
		}
	}

	checkMethod := func(name string) bool {
		if name == "" || typ == nil {
			return false
		}
		if _, ok := typ.MethodByName(name); ok {
			return true
		}
		if _, ok := reflect.PointerTo(typ).MethodByName(name); ok {
			return true
		}
		return false
	}

	hasMethod := func(name string) bool {
		if checkMethod(name) {
			return true
		}
		if camel := snakeToCamel(name); camel != name {
			return checkMethod(camel)
		}
		return false
	}

	var errs []error
	addErr := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("admin config for %s: "+format, append([]any{typeName}, args...)...))
	}

	checkList := func(configField string, entries []fieldEntry, opts checkListOpts) {
		seen := make(map[string]bool, len(entries))
		for _, entry := range entries {
			name := entry.name
			if name == "" {
				addErr("%s: empty field name", configField)
				continue
			}
			if seen[name] {
				addErr("%s: duplicate %q", configField, name)
				continue
			}
			seen[name] = true
			if opts.allowComputed && entry.computed {
				continue
			}
			target := name
			if opts.stripFilter {
				target = stripFilterLookup(target)
			}
			if opts.allowLookupPath {
				if first, _, hasSep := strings.Cut(target, "__"); hasSep {
					if relations[first] {
						continue
					}
					if fields[first] {
						addErr("%s: %q: %q is not a relation", configField, name, first)
						continue
					}
					addErr("%s: unknown field %q", configField, name)
					continue
				}
			}
			if fields[target] || relations[target] || (opts.allowMethod && hasMethod(target)) {
				continue
			}
			addErr("%s: unknown field %q", configField, name)
		}
	}

	checkOrdering := func(configField string, names []string) {
		seen := make(map[string]bool, len(names))
		for _, raw := range names {
			stripped := strings.TrimPrefix(raw, "-")
			if seen[stripped] {
				addErr("%s: duplicate %q", configField, raw)
				continue
			}
			seen[stripped] = true
			if strings.Contains(stripped, "__") {
				parts := strings.Split(stripped, "__")
				if slices.Contains(parts, "") {
					addErr("%s: invalid lookup path %q", configField, raw)
					continue
				}
				first := parts[0]
				if relations[first] {
					continue
				}
				if fields[first] {
					addErr("%s: %q: %q is not a relation", configField, raw, first)
					continue
				}
				addErr("%s: unknown field %q", configField, raw)
				continue
			}
			if stripped != "" && (fields[stripped] || relations[stripped]) {
				continue
			}
			addErr("%s: unknown field %q", configField, raw)
		}
	}

	checkSortableBy := func(names []string) {
		sortable := core.OrderableSchemaFields(s)
		seen := make(map[string]bool, len(names))
		for _, name := range names {
			if seen[name] {
				addErr("SortableBy: duplicate %q", name)
				continue
			}
			seen[name] = true
			if sortable[name] {
				continue
			}
			addErr("SortableBy: unknown or unsortable field %q", name)
		}
	}

	checkRelations := func(configField string, names []string, allowLookupPath bool) {
		seen := make(map[string]bool, len(names))
		for _, name := range names {
			if seen[name] {
				addErr("%s: duplicate %q", configField, name)
				continue
			}
			seen[name] = true
			target := name
			if allowLookupPath {
				if first, _, ok := strings.Cut(name, "__"); ok {
					target = first
				}
			}
			if relations[target] {
				continue
			}
			if fields[target] {
				addErr("%s: %q is not a relation", configField, name)
				continue
			}
			addErr("%s: unknown field %q", configField, name)
		}
	}

	// Display-only lists (fields, relations, computed columns, or methods on T / *T).
	checkList("ListDisplay", fieldEntries(cfg.ListDisplay), checkListOpts{allowComputed: true, allowMethod: true, allowLookupPath: true})
	checkList("ListDisplayLinks", fieldEntries(cfg.ListDisplayLinks), checkListOpts{allowComputed: true, allowMethod: true, allowLookupPath: true})
	checkList("ReadOnlyFields", stringEntries(cfg.ReadOnlyFields), checkListOpts{allowMethod: true, allowLookupPath: true})
	for i, fs := range cfg.Fieldsets {
		checkList(fmt.Sprintf("Fieldsets[%d].Fields", i), stringEntries(fs.Fields), checkListOpts{allowMethod: true, allowLookupPath: true})
	}

	// Field-or-relation lists.
	checkList("ListFilter", fieldEntries(cfg.ListFilter), checkListOpts{allowLookupPath: true, stripFilter: true})
	checkList("SearchFields", fieldEntries(cfg.SearchFields), checkListOpts{allowLookupPath: true})
	checkList("Fields", stringEntries(cfg.Fields), checkListOpts{})
	checkList("Exclude", stringEntries(cfg.Exclude), checkListOpts{})
	checkList("OperationOnlyFields", stringEntries(cfg.OperationOnlyFields), checkListOpts{})

	// Ordering lists: Ordering allows optional leading "-" and relation "__" lookups;
	// SortableBy mirrors runtime orderableFields (id, pk, and safe schema fields only).
	checkOrdering("Ordering", fieldPaths(cfg.Ordering))
	checkSortableBy(fieldPaths(cfg.SortableBy))

	// Relation-only lists.
	checkRelations("ListSelectRelated", cfg.ListSelectRelated, true)
	checkRelations("ListPrefetchRelated", cfg.ListPrefetchRelated, true)
	checkRelations("RawIDFields", cfg.RawIDFields, false)
	checkRelations("AutocompleteFields", cfg.AutocompleteFields, false)

	// InlineRelations keys must reference a relation (or an explicit reverse inline relation).
	for _, key := range slices.Sorted(maps.Keys(cfg.InlineRelations)) {
		inlineCfg := cfg.InlineRelations[key]
		if relations[key] {
			continue
		}
		if fields[key] {
			addErr("InlineRelations: %q is not a relation", key)
			continue
		}
		if inlineCfg.RelatedModel != "" && inlineCfg.RelatedField != "" {
			continue
		}
		addErr("InlineRelations: unknown field %q", key)
	}

	// Cross-field checks.
	if len(cfg.Fields) > 0 && len(cfg.Exclude) > 0 {
		excluded := make(map[string]bool, len(cfg.Exclude))
		for _, name := range cfg.Exclude {
			excluded[name] = true
		}
		reported := make(map[string]bool)
		for _, name := range cfg.Fields {
			if excluded[name] && !reported[name] {
				reported[name] = true
				addErr("%q is in both Fields and Exclude", name)
			}
		}
	}

	if len(cfg.Fieldsets) > 0 && len(cfg.Fields) > 0 {
		addErr("Fieldsets and Fields are both set; use one")
	}

	return errors.Join(errs...)
}

func fieldPaths(items []core.Field) []string {
	if len(items) == 0 {
		return nil
	}
	paths := make([]string, len(items))
	for i, f := range items {
		if f != nil {
			paths[i] = f.Path()
		}
	}
	return paths
}

func fieldEntries(items []core.Field) []fieldEntry {
	if len(items) == 0 {
		return nil
	}
	entries := make([]fieldEntry, len(items))
	for i, f := range items {
		if f != nil {
			_, isMethod := f.(core.Method)
			entries[i] = fieldEntry{
				name:     f.Path(),
				computed: isMethod,
			}
		}
	}
	return entries
}

func stringEntries(names []string) []fieldEntry {
	if len(names) == 0 {
		return nil
	}
	entries := make([]fieldEntry, len(names))
	for i, name := range names {
		entries[i] = fieldEntry{name: name}
	}
	return entries
}

func stripFilterLookup(name string) string {
	idx := strings.LastIndex(name, "__")
	if idx < 0 {
		return name
	}
	if knownFilterLookups[name[idx+2:]] {
		return name[:idx]
	}
	return name
}

func snakeToCamel(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	upper := true
	for _, r := range s {
		if r == '_' {
			upper = true
			continue
		}
		if upper {
			b.WriteRune(unicode.ToUpper(r))
			upper = false
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
