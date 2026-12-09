package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	codegen "github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/gosaz-dev/gosaz/schema"
)

func TestApplyRejectsUnhandledChanges(t *testing.T) {
	for _, change := range []core.Change{&core.UnknownChange{SQL: "CREATE MATERIALIZED VIEW report AS SELECT 1"}, &core.RunSQL{SQL: "ALTER TABLE users ADD COLUMN x INT"}} {
		err := NewInMemoryState().Apply([]core.Change{change})
		if err == nil {
			t.Fatalf("Apply(%T) unexpectedly succeeded", change)
		}
	}
}

func TestApplyModifiesIndexState(t *testing.T) {
	manager := NewInMemoryState()
	manager.GetState().Tables["users"] = &TableState{Name: "users", Indexes: map[string]*IndexState{"old": {Name: "old", Fields: []string{"name"}}}}
	err := manager.Apply([]core.Change{&core.ModifyIndex{Table: "users", OldIndex: codegen.IndexDefinition{Name: "old"}, NewIndex: codegen.IndexDefinition{Name: "new", Fields: []string{"email"}, Unique: true}}})
	if err != nil {
		t.Fatal(err)
	}
	indexes := manager.GetState().Tables["users"].Indexes
	if indexes["old"] != nil || indexes["new"] == nil || !indexes["new"].Unique {
		t.Fatalf("indexes = %+v", indexes)
	}
}

func TestLoadRejectsUnreadableMigration(t *testing.T) {
	dir := t.TempDir()
	name := "000001_missing.sql"
	if err := os.Symlink(filepath.Join(dir, "gone"), filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
	_, err := LoadStateFromFiles(dir)
	if err == nil || !strings.Contains(err.Error(), name) {
		t.Fatalf("load error = %v, want file name", err)
	}
}

func TestGetStateDoesNotHideReplayFailure(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink(filepath.Join(dir, "gone"), filepath.Join(dir, "000001_missing.sql")); err != nil {
		t.Fatal(err)
	}
	loader := NewFileStateLoader(dir)
	if got := loader.GetState(); got != nil {
		t.Fatalf("GetState returned an empty success state after replay failure: %+v", got)
	}
}

func TestLoadRejectsUnknownSchemaChange(t *testing.T) {
	dir := writeMigrations(t, map[string]string{"000001_bad.sql": `CREATE MATERIALIZED VIEW report AS SELECT 1;`})
	_, err := LoadStateFromFiles(dir)
	if err == nil || !strings.Contains(err.Error(), "000001_bad.sql") {
		t.Fatalf("load error = %v, want file name", err)
	}
}

func TestLoadIgnoresCustomTypeSetupBeforeTable(t *testing.T) {
	dir := writeMigrations(t, map[string]string{
		"000001_domain.sql": `CREATE DOMAIN short_code AS varchar(16);`,
		"000002_table.sql":  `CREATE TABLE posts (id BIGINT PRIMARY KEY, code short_code NOT NULL);`,
	})
	schema, err := LoadStateFromFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	posts := schema.Tables["posts"]
	if posts == nil || posts.Columns["code"] == nil {
		t.Fatalf("custom type setup did not replay the following table: %+v", schema.Tables)
	}
}

func TestLoadRejectsUnresolvedDeferredChange(t *testing.T) {
	dir := writeMigrations(t, map[string]string{"000001_bad.sql": `CREATE INDEX missing_idx ON missing_table (id);`})
	_, err := LoadStateFromFiles(dir)
	if err == nil || !strings.Contains(err.Error(), "000001_bad.sql") {
		t.Fatalf("load error = %v, want file name", err)
	}
}

func writeMigrations(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestLoadAppliesFilesInOrder covers a table dropped in one migration and
// created again in a later one, which the loader used to create first and
// drop last.
func TestLoadAppliesFilesInOrder(t *testing.T) {
	dir := writeMigrations(t, map[string]string{
		"000001_a.sql": `CREATE TABLE books ("id" BIGINT PRIMARY KEY, "old" TEXT);`,
		"000002_b.sql": `DROP TABLE IF EXISTS books CASCADE;`,
		"000003_c.sql": "CREATE TABLE books (\"id\" BIGINT PRIMARY KEY, \"new\" TEXT);\nDROP TABLE IF EXISTS notes;\nCREATE TABLE notes (\"id\" BIGINT PRIMARY KEY);",
	})
	state, err := LoadStateFromFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	books := state.Tables["books"]
	if books == nil {
		t.Fatalf("re-created table missing from state: %v", state.Tables)
	}
	if _, ok := books.Columns["new"]; !ok || len(books.Columns) != 2 {
		t.Errorf("books columns %v, want id and new", books.Columns)
	}
	if state.Tables["notes"] == nil {
		t.Errorf("table created after a DROP in the same file is missing: %v", state.Tables)
	}
}

// TestLoadRetriesChangesOnLaterTables keeps the retry for migrations written
// out of order: an index on a table that a later file creates still loads.
func TestLoadRetriesChangesOnLaterTables(t *testing.T) {
	dir := writeMigrations(t, map[string]string{
		"000001_a.sql": `CREATE INDEX IF NOT EXISTS notes_title_idx ON notes ("title");`,
		"000002_b.sql": `CREATE TABLE notes ("id" BIGINT PRIMARY KEY, "title" TEXT);`,
	})
	state, err := LoadStateFromFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	notes := state.Tables["notes"]
	if notes == nil || notes.Indexes["notes_title_idx"] == nil {
		t.Fatalf("index on a later table was not retried: %+v", notes)
	}
}

func TestLoadReplaysOnlyUpInNumericOrder(t *testing.T) {
	dir := writeMigrations(t, map[string]string{
		"2_init.sql":   "CREATE TABLE books (id INTEGER PRIMARY KEY);\n-- gosaz:down\nDROP TABLE books;",
		"10_title.sql": "ALTER TABLE books ADD COLUMN title TEXT;\n-- gosaz:down\nCREATE TABLE rollback_only (id INTEGER);",
	})
	schema, err := LoadStateFromFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(schema.Tables) != 1 || schema.Tables["books"] == nil || schema.Tables["books"].Columns["title"] == nil {
		t.Fatalf("unexpected schema: %+v", schema.Tables)
	}
}

func TestLoadReplaysExtendableTableAddColumn(t *testing.T) {
	dir := writeMigrations(t, map[string]string{
		"000001_user_phone.sql": `ALTER TABLE users ADD COLUMN phone VARCHAR(255);`,
	})
	loaded, err := LoadStateFromFiles(dir)
	if err != nil {
		t.Fatalf("LoadStateFromFiles failed: %v", err)
	}
	users := loaded.Tables["users"]
	if users == nil || users.Columns["phone"] == nil {
		t.Fatalf("expected users table with phone column, got: %+v", loaded.Tables)
	}
	if users.Extends != schema.ExtendsIdentityUser {
		t.Fatalf("users.Extends = %q, want %q", users.Extends, schema.ExtendsIdentityUser)
	}
	defs := loaded.ToModelDefinitions()
	if len(defs) != 1 {
		t.Fatalf("len(defs) = %d, want 1", len(defs))
	}
	if defs[0].Meta.Extends != schema.ExtendsIdentityUser {
		t.Fatalf("Meta.Extends = %q, want %q", defs[0].Meta.Extends, schema.ExtendsIdentityUser)
	}
}

func TestLoadRejectsUnknownTableAddColumn(t *testing.T) {
	dir := writeMigrations(t, map[string]string{
		"000001_unknown.sql": `ALTER TABLE unknown ADD COLUMN x TEXT;`,
	})
	_, err := LoadStateFromFiles(dir)
	if err == nil {
		t.Fatalf("expected error for ALTER TABLE unknown ADD COLUMN x, got nil")
	}
}

func TestLoadReplaysExtendableTableAddIndexAndConstraint(t *testing.T) {
	t.Run("create index on users without prior create table", func(t *testing.T) {
		dir := writeMigrations(t, map[string]string{
			"000001_user_idx.sql": `CREATE INDEX idx_users_email ON users (email);`,
		})
		loaded, err := LoadStateFromFiles(dir)
		if err != nil {
			t.Fatalf("LoadStateFromFiles failed: %v", err)
		}
		users := loaded.Tables["users"]
		if users == nil || users.Indexes["idx_users_email"] == nil {
			t.Fatalf("expected users table with idx_users_email, got: %+v", loaded.Tables)
		}
		if users.Extends != schema.ExtendsIdentityUser {
			t.Fatalf("users.Extends = %q, want %q", users.Extends, schema.ExtendsIdentityUser)
		}
	})

	t.Run("add constraint on users without prior create table", func(t *testing.T) {
		dir := writeMigrations(t, map[string]string{
			"000001_user_chk.sql": `ALTER TABLE users ADD CONSTRAINT chk_users_email CHECK (email <> '');`,
		})
		loaded, err := LoadStateFromFiles(dir)
		if err != nil {
			t.Fatalf("LoadStateFromFiles failed: %v", err)
		}
		users := loaded.Tables["users"]
		if users == nil || users.Constraints["chk_users_email"] == nil {
			t.Fatalf("expected users table with chk_users_email, got: %+v", loaded.Tables)
		}
		if users.Extends != schema.ExtendsIdentityUser {
			t.Fatalf("users.Extends = %q, want %q", users.Extends, schema.ExtendsIdentityUser)
		}
	})

	t.Run("add foreign key on users without prior create table", func(t *testing.T) {
		manager := NewInMemoryState()
		err := manager.Apply([]core.Change{
			&core.AddForeignKey{
				Table:       "users",
				Relation:    codegen.RelationDefinition{Name: "org_id", Type: "ForeignKey"},
				TargetTable: "orgs",
			},
		})
		if err != nil {
			t.Fatalf("Apply(AddForeignKey) failed: %v", err)
		}
		users := manager.GetState().Tables["users"]
		if users == nil || users.ForeignKeys["fk_users_org_id"] == nil {
			t.Fatalf("expected users table with fk_users_org_id, got: %+v", manager.GetState().Tables)
		}
		if users.Extends != schema.ExtendsIdentityUser {
			t.Fatalf("users.Extends = %q, want %q", users.Extends, schema.ExtendsIdentityUser)
		}
	})
}
