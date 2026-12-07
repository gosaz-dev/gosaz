package db

import (
	"testing"
)

func TestDetectDriverFromDSN(t *testing.T) {
	tests := []struct {
		dsn      string
		expected string
	}{
		{
			dsn:      "postgres://u:p@h:5432/d?sslmode=disable",
			expected: "postgres",
		},
		{
			dsn:      "postgresql://h/d",
			expected: "postgres",
		},
		{
			dsn:      "host=localhost port=5432 user=u dbname=d sslmode=disable",
			expected: "postgres",
		},
		{
			dsn:      "dbname=app.sqlite host=localhost sslmode=disable",
			expected: "postgres",
		},
		{
			dsn:      "file:app.sqlite?sslmode=disable",
			expected: "sqlite3",
		},
		{
			dsn:      ":memory:",
			expected: "sqlite3",
		},
		{
			dsn:      "file::memory:?cache=shared",
			expected: "sqlite3",
		},
		{
			dsn:      "/tmp/host=data.sqlite",
			expected: "sqlite3",
		},
		{
			dsn:      "./data/app.db",
			expected: "sqlite3",
		},
		{
			dsn:      "app.SQLITE3",
			expected: "sqlite3",
		},
		{
			dsn:      "app.db?_foreign_keys=on",
			expected: "sqlite3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.dsn, func(t *testing.T) {
			actual := DetectDriverFromDSN(tt.dsn)
			if actual != tt.expected {
				t.Errorf("DetectDriverFromDSN(%q) = %q; want %q", tt.dsn, actual, tt.expected)
			}
		})
	}
}

func TestEnsureSQLiteForeignKeys(t *testing.T) {
	tests := []struct {
		name string
		dsn  string
		want string
	}{
		{name: "empty dsn", dsn: "", want: "file:?_foreign_keys=1"},
		{name: "memory", dsn: ":memory:", want: ":memory:?_foreign_keys=1"},
		{name: "file memory uri", dsn: "file::memory:", want: "file::memory:?_foreign_keys=1"},
		{name: "file memory shared", dsn: "file::memory:?cache=shared", want: "file::memory:?cache=shared&_foreign_keys=1"},
		{name: "plain file path", dsn: "./data/app.db", want: "./data/app.db?_foreign_keys=1"},
		{name: "file path with query", dsn: "app.sqlite?_busy_timeout=5000", want: "app.sqlite?_busy_timeout=5000&_foreign_keys=1"},
		{name: "trailing question mark", dsn: "app.sqlite?", want: "app.sqlite?_foreign_keys=1"},
		{name: "trailing ampersand", dsn: "app.sqlite?cache=shared&", want: "app.sqlite?cache=shared&_foreign_keys=1"},
		{name: "explicit _foreign_keys=0", dsn: "app.db?_foreign_keys=0", want: "app.db?_foreign_keys=0"},
		{name: "explicit _foreign_keys=off", dsn: "app.db?_foreign_keys=off", want: "app.db?_foreign_keys=off"},
		{name: "explicit _foreign_keys=on", dsn: "app.db?_foreign_keys=on", want: "app.db?_foreign_keys=on"},
		{name: "explicit _fk=0", dsn: ":memory:?_fk=0", want: ":memory:?_fk=0"},
		{name: "explicit _fk=false with other params", dsn: "file:app.db?cache=shared&_fk=false", want: "file:app.db?cache=shared&_fk=false"},
		{name: "empty _foreign_keys replaced", dsn: "app.db?_foreign_keys=", want: "app.db?_foreign_keys=1"},
		{name: "bare _foreign_keys replaced", dsn: "app.db?_foreign_keys", want: "app.db?_foreign_keys=1"},
		{name: "empty _fk replaced", dsn: "app.db?_fk=", want: "app.db?_fk=1"},
		{name: "empty _foreign_keys with other params no duplicate", dsn: "file:app.db?cache=shared&_foreign_keys=", want: "file:app.db?_foreign_keys=1&cache=shared"},
		{name: "empty _fk with other params no duplicate", dsn: "file:app.db?cache=shared&_fk=", want: "file:app.db?_fk=1&cache=shared"},
		{name: "duplicate _foreign_keys with empty first replaced cleanly", dsn: "app.db?_foreign_keys=&_foreign_keys=0", want: "app.db?_foreign_keys=1"},
		{name: "both keys non-empty kept", dsn: "app.db?_foreign_keys=0&_fk=0", want: "app.db?_foreign_keys=0&_fk=0"},
		{name: "both keys empty replaced with single _foreign_keys=1", dsn: "app.db?_foreign_keys=&_fk=", want: "app.db?_foreign_keys=1"},
		{name: "non-empty _foreign_keys and empty _fk keeps non-empty", dsn: "app.db?_foreign_keys=0&_fk=", want: "app.db?_foreign_keys=0"},
		{name: "empty _foreign_keys and non-empty _fk keeps non-empty", dsn: "app.db?_foreign_keys=&_fk=0", want: "app.db?_fk=0"},
		{name: "leading question mark normalized", dsn: "?", want: "file:?_foreign_keys=1"},
		{name: "leading question mark with params normalized", dsn: "?_busy_timeout=1000", want: "file:?_busy_timeout=1000&_foreign_keys=1"},
		{name: "leading question mark with explicit opt-out normalized", dsn: "?_foreign_keys=0", want: "file:?_foreign_keys=0"},
		{name: "leading question mark with empty _foreign_keys normalized", dsn: "?_foreign_keys=", want: "file:?_foreign_keys=1"},
		{name: "invalid query left to driver", dsn: "app.db?%zz", want: "app.db?%zz"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ensureSQLiteForeignKeys(tt.dsn); got != tt.want {
				t.Errorf("ensureSQLiteForeignKeys(%q) = %q; want %q", tt.dsn, got, tt.want)
			}
		})
	}
}
