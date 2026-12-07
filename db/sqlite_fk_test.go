package db

import (
	"context"
	"path/filepath"
	"sync"
	"testing"

	"github.com/gosaz-dev/gosaz/config"
)

func createParentChildTables(t *testing.T, database *DB) {
	t.Helper()
	_, err := database.Exec(`
		CREATE TABLE parents (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL
		);
		CREATE TABLE children (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			parent_id INTEGER NOT NULL REFERENCES parents(id) ON DELETE CASCADE,
			label TEXT NOT NULL
		);
	`)
	if err != nil {
		t.Fatalf("failed to create parent/child tables: %v", err)
	}
}

func pragmaForeignKeys(t *testing.T, database *DB) int {
	t.Helper()
	var enabled int
	if err := database.QueryRow("PRAGMA foreign_keys").Scan(&enabled); err != nil {
		t.Fatalf("failed to query PRAGMA foreign_keys: %v", err)
	}
	return enabled
}

func TestSQLiteForeignKeys_EnforcedByDefault(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "fk.sqlite")
	fileWithParams := filepath.Join(tmpDir, "fk_params.sqlite") + "?_busy_timeout=1000"
	fileURI := "file:" + filepath.Join(tmpDir, "fk_uri.sqlite") + "?cache=shared"

	tests := []struct {
		name string
		open func(t *testing.T) *DB
	}{
		{
			name: "in-memory via NewDB",
			open: func(t *testing.T) *DB {
				d, err := NewDB(":memory:", WithMaxOpenConns(1))
				if err != nil {
					t.Fatalf("NewDB(:memory:) failed: %v", err)
				}
				return d
			},
		},
		{
			name: "in-memory URI via NewDB",
			open: func(t *testing.T) *DB {
				d, err := NewDB("file::memory:", WithMaxOpenConns(1))
				if err != nil {
					t.Fatalf("NewDB(file::memory:) failed: %v", err)
				}
				return d
			},
		},
		{
			name: "shared in-memory URI via NewDB",
			open: func(t *testing.T) *DB {
				d, err := NewDB("file:fk_shared_mem?mode=memory&cache=shared", WithMaxOpenConns(2))
				if err != nil {
					t.Fatalf("NewDB(shared memory) failed: %v", err)
				}
				return d
			},
		},
		{
			name: "file path via NewDB",
			open: func(t *testing.T) *DB {
				d, err := NewDB(filePath)
				if err != nil {
					t.Fatalf("NewDB(file) failed: %v", err)
				}
				return d
			},
		},
		{
			name: "file path with existing query params via NewDB",
			open: func(t *testing.T) *DB {
				d, err := NewDB(fileWithParams)
				if err != nil {
					t.Fatalf("NewDB(file with params) failed: %v", err)
				}
				return d
			},
		},
		{
			name: "file URI via NewDBWithDriver",
			open: func(t *testing.T) *DB {
				d, err := NewDBWithDriver("sqlite3", fileURI)
				if err != nil {
					t.Fatalf("NewDBWithDriver(file URI) failed: %v", err)
				}
				return d
			},
		},
		{
			name: "empty temp-file DSN via NewDBWithDriver",
			open: func(t *testing.T) *DB {
				d, err := NewDBWithDriver("sqlite3", "", WithMaxOpenConns(1))
				if err != nil {
					t.Fatalf("NewDBWithDriver(sqlite3, empty) failed: %v", err)
				}
				return d
			},
		},
		{
			name: "leading question mark DSN via NewDBWithDriver",
			open: func(t *testing.T) *DB {
				d, err := NewDBWithDriver("sqlite3", "?_busy_timeout=1000", WithMaxOpenConns(1))
				if err != nil {
					t.Fatalf("NewDBWithDriver(sqlite3, ?_busy_timeout=1000) failed: %v", err)
				}
				return d
			},
		},
		{
			name: "empty _foreign_keys value replaced with 1",
			open: func(t *testing.T) *DB {
				d, err := NewDB(":memory:?_foreign_keys=", WithMaxOpenConns(1))
				if err != nil {
					t.Fatalf("NewDB(:memory:?_foreign_keys=) failed: %v", err)
				}
				return d
			},
		},
		{
			name: "empty _fk value replaced with 1",
			open: func(t *testing.T) *DB {
				d, err := NewDB(":memory:?_fk=", WithMaxOpenConns(1))
				if err != nil {
					t.Fatalf("NewDB(:memory:?_fk=) failed: %v", err)
				}
				return d
			},
		},
		{
			name: "both _foreign_keys and _fk empty replaced with 1",
			open: func(t *testing.T) *DB {
				d, err := NewDB(":memory:?_foreign_keys=&_fk=", WithMaxOpenConns(1))
				if err != nil {
					t.Fatalf("NewDB(:memory:?_foreign_keys=&_fk=) failed: %v", err)
				}
				return d
			},
		},
		{
			name: "NewDBFromConfig with sqlite3",
			open: func(t *testing.T) *DB {
				cfg := config.NewConfig()
				cfg.Set("database.driver", "sqlite3")
				cfg.Set("database.name", filepath.Join(tmpDir, "fk_cfg.sqlite"))
				d, err := NewDBFromConfig(cfg)
				if err != nil {
					t.Fatalf("NewDBFromConfig(sqlite3) failed: %v", err)
				}
				return d
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			database := tt.open(t)
			defer database.Close()

			if got := pragmaForeignKeys(t, database); got != 1 {
				t.Fatalf("PRAGMA foreign_keys = %d, want 1", got)
			}

			createParentChildTables(t, database)

			// Inserting a child referencing a missing parent must fail.
			if _, err := database.Exec("INSERT INTO children (parent_id, label) VALUES (999, 'orphan')"); err == nil {
				t.Fatal("expected foreign key violation error on orphan insert, got nil")
			}

			// Valid parent + child insert succeeds, and ON DELETE CASCADE removes the child.
			res, err := database.Exec("INSERT INTO parents (name) VALUES ('p1')")
			if err != nil {
				t.Fatalf("insert parent failed: %v", err)
			}
			parentID, err := res.LastInsertId()
			if err != nil {
				t.Fatalf("LastInsertId failed: %v", err)
			}

			if _, err := database.Exec("INSERT INTO children (parent_id, label) VALUES (?, 'c1')", parentID); err != nil {
				t.Fatalf("insert valid child failed: %v", err)
			}

			if _, err := database.Exec("DELETE FROM parents WHERE id = ?", parentID); err != nil {
				t.Fatalf("delete parent failed: %v", err)
			}

			var count int
			if err := database.QueryRow("SELECT COUNT(*) FROM children").Scan(&count); err != nil {
				t.Fatalf("count children failed: %v", err)
			}
			if count != 0 {
				t.Fatalf("expected ON DELETE CASCADE to delete child rows, got count = %d", count)
			}
		})
	}
}

func TestSQLiteForeignKeys_ExplicitOptOutRespected(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name string
		dsn  string
	}{
		{name: "memory _foreign_keys=0", dsn: ":memory:?_foreign_keys=0"},
		{name: "memory _foreign_keys=off", dsn: ":memory:?_foreign_keys=off"},
		{name: "memory _foreign_keys=false", dsn: ":memory:?_foreign_keys=false"},
		{name: "memory _foreign_keys=no", dsn: ":memory:?_foreign_keys=no"},
		{name: "memory _fk=0", dsn: ":memory:?_fk=0"},
		{name: "memory _fk=off", dsn: ":memory:?_fk=off"},
		{name: "file _foreign_keys=0", dsn: filepath.Join(tmpDir, "optout1.sqlite") + "?_foreign_keys=0"},
		{name: "file URI _fk=off with other param", dsn: "file:" + filepath.Join(tmpDir, "optout2.sqlite") + "?cache=shared&_fk=off"},
		{name: "both keys non-empty 0", dsn: ":memory:?_foreign_keys=0&_fk=0"},
		{name: "non-empty _foreign_keys=0 with empty _fk", dsn: ":memory:?_foreign_keys=0&_fk="},
		{name: "empty _foreign_keys with non-empty _fk=0", dsn: ":memory:?_foreign_keys=&_fk=0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			database, err := NewDB(tt.dsn, WithMaxOpenConns(1))
			if err != nil {
				t.Fatalf("NewDB(%q) failed: %v", tt.dsn, err)
			}
			defer database.Close()

			if got := pragmaForeignKeys(t, database); got != 0 {
				t.Fatalf("PRAGMA foreign_keys = %d, want 0 for explicit opt-out %q", got, tt.dsn)
			}

			createParentChildTables(t, database)

			// With foreign keys explicitly disabled, orphan insert is allowed.
			if _, err := database.Exec("INSERT INTO children (parent_id, label) VALUES (999, 'orphan')"); err != nil {
				t.Fatalf("expected orphan insert to succeed when foreign keys explicitly disabled, got: %v", err)
			}
		})
	}
}

func TestSQLiteForeignKeys_EnforcedAcrossPooledConnections(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "pooled_fk.sqlite")
	database, err := NewDB(filePath, WithMaxOpenConns(4), WithMaxIdleConns(4))
	if err != nil {
		t.Fatalf("NewDB failed: %v", err)
	}
	defer database.Close()

	// Hold 4 distinct connections simultaneously from the pool and verify PRAGMA foreign_keys=1 on each.
	const numConns = 4
	ctx := context.Background()

	type connResult struct {
		enabled int
		err     error
	}
	results := make([]connResult, numConns)
	ready := make(chan struct{})
	var openWG sync.WaitGroup
	var doneWG sync.WaitGroup

	for i := range numConns {
		openWG.Add(1)
		doneWG.Add(1)
		go func(idx int) {
			defer doneWG.Done()
			c, err := database.Conn(ctx)
			if err != nil {
				openWG.Done()
				results[idx] = connResult{err: err}
				return
			}
			defer c.Close()
			openWG.Done()
			<-ready

			var enabled int
			err = c.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&enabled)
			results[idx] = connResult{enabled: enabled, err: err}
		}(i)
	}

	openWG.Wait()
	close(ready)
	doneWG.Wait()

	for i, r := range results {
		if r.err != nil {
			t.Fatalf("conn %d query failed: %v", i, r.err)
		}
		if r.enabled != 1 {
			t.Fatalf("conn %d PRAGMA foreign_keys = %d, want 1", i, r.enabled)
		}
	}
}
