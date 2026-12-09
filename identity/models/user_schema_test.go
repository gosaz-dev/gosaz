package models

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/schema"
)

func TestUserSchemaFieldsMatchDBTagsAndSQLiteMigration(t *testing.T) {
	u := User{}
	fields := u.Fields()
	if len(fields) == 0 {
		t.Fatal("User.Fields() returned empty slice")
	}

	fieldSet := make(map[string]struct{}, len(fields))
	for _, f := range fields {
		if f.Name == "" {
			t.Fatal("User.Fields() contains a field with empty Name")
		}
		if _, dup := fieldSet[f.Name]; dup {
			t.Fatalf("User.Fields() contains duplicate field %q", f.Name)
		}
		fieldSet[f.Name] = struct{}{}
	}

	dbTagSet := collectDBTags(reflect.TypeOf(u))
	assertEqualSets(t, "User.Fields()", fieldSet, "User db tags", dbTagSet)

	migrationPath := filepath.Join("..", "migrations", "sqlite3", "000001_identity.sql")
	sqlBytes, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read sqlite migration %s: %v", migrationPath, err)
	}
	sqlCols := parseCreateTableColumns(t, string(sqlBytes), "users")
	assertEqualSets(t, "User.Fields()", fieldSet, "sqlite3 users columns", sqlCols)
}

func TestUserSchemaMetaAndRegistration(t *testing.T) {
	u := User{}
	if got := u.Meta().TableName; got != "users" {
		t.Fatalf("User.Meta().TableName = %q, want %q", got, "users")
	}

	type customUser struct {
		User
		Department string
	}
	var cu customUser
	if got := cu.Meta().TableName; got != "users" {
		t.Fatalf("embedded User.Meta().TableName = %q, want %q", got, "users")
	}
	if len(cu.Fields()) != len(u.Fields()) {
		t.Fatalf("embedded User.Fields() len = %d, want %d", len(cu.Fields()), len(u.Fields()))
	}

	ext := extendedUserModel{}
	got := schema.FieldsOf(ext)
	base := u.Fields()
	if len(got) != len(base)+1 {
		t.Fatalf("schema.FieldsOf(extended) len = %d, want %d", len(got), len(base)+1)
	}
	for i := range base {
		if got[i].Name != base[i].Name {
			t.Fatalf("schema.FieldsOf(extended)[%d].Name = %q, want %q", i, got[i].Name, base[i].Name)
		}
	}
	if got[len(base)].Name != "department" {
		t.Fatalf("schema.FieldsOf(extended) last field = %q, want %q", got[len(base)].Name, "department")
	}
}

type extendedUserModel struct {
	schema.BaseSchema
}

func (extendedUserModel) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("department"),
	}
}

func (extendedUserModel) Meta() schema.Meta {
	return schema.Meta{Extends: schema.ExtendsIdentityUser}
}

func collectDBTags(t reflect.Type) map[string]struct{} {
	out := make(map[string]struct{})
	var walk func(reflect.Type)
	walk = func(rt reflect.Type) {
		if rt.Kind() == reflect.Ptr {
			rt = rt.Elem()
		}
		if rt.Kind() != reflect.Struct {
			return
		}
		for i := 0; i < rt.NumField(); i++ {
			f := rt.Field(i)
			if f.Anonymous {
				walk(f.Type)
				continue
			}
			tag := f.Tag.Get("db")
			if tag == "" || tag == "-" {
				continue
			}
			name := strings.Split(tag, ",")[0]
			if name != "" {
				out[name] = struct{}{}
			}
		}
	}
	walk(t)
	return out
}

func parseCreateTableColumns(t *testing.T, sqlText, table string) map[string]struct{} {
	t.Helper()
	lines := strings.Split(sqlText, "\n")
	inTable := false
	cols := make(map[string]struct{})

	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if !inTable {
			upper := strings.ToUpper(line)
			if strings.HasPrefix(upper, "CREATE TABLE") && strings.Contains(line, table) && strings.Contains(line, "(") {
				inTable = true
			}
			continue
		}
		if strings.HasPrefix(line, ");") || line == ")" {
			break
		}
		if idx := strings.Index(line, "--"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		firstUpper := strings.ToUpper(fields[0])
		switch firstUpper {
		case "PRIMARY", "UNIQUE", "FOREIGN", "CONSTRAINT", "CHECK":
			continue
		}
		col := strings.Trim(fields[0], "`\"[],")
		cols[col] = struct{}{}
	}

	if !inTable {
		t.Fatalf("CREATE TABLE %s block not found in SQL", table)
	}
	return cols
}

func assertEqualSets(t *testing.T, leftName string, left map[string]struct{}, rightName string, right map[string]struct{}) {
	t.Helper()
	var onlyLeft, onlyRight []string
	for k := range left {
		if _, ok := right[k]; !ok {
			onlyLeft = append(onlyLeft, k)
		}
	}
	for k := range right {
		if _, ok := left[k]; !ok {
			onlyRight = append(onlyRight, k)
		}
	}
	slices.Sort(onlyLeft)
	slices.Sort(onlyRight)
	if len(onlyLeft) > 0 || len(onlyRight) > 0 {
		t.Fatalf("column mismatch between %s and %s: only in %s=%v, only in %s=%v",
			leftName, rightName, leftName, onlyLeft, rightName, onlyRight)
	}
}
