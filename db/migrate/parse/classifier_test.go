package parse

import "testing"

// TestClassifyDropColumnByStructure checks that only ALTER TABLE .. DROP
// COLUMN is a drop: a literal that contains "DROP COLUMN" must not turn an
// ADD COLUMN or ADD CONSTRAINT into one, or it would be missing from state.
func TestClassifyDropColumnByStructure(t *testing.T) {
	c := NewClassifier()
	cases := []struct {
		stmt string
		want StatementKind
	}{
		{`ALTER TABLE authors DROP COLUMN "note";`, StmtDropColumn},
		{`alter table "authors" drop column note;`, StmtDropColumn},
		{`ALTER TABLE IF EXISTS authors DROP COLUMN IF EXISTS note;`, StmtDropColumn},
		{`ALTER TABLE authors ADD COLUMN "note" TEXT DEFAULT 'drop column';`, StmtAlterTable},
		{`ALTER TABLE authors ADD CONSTRAINT c CHECK (note <> 'DROP COLUMN');`, StmtAlterTable},
	}
	for _, tc := range cases {
		if got := c.Classify(tc.stmt); got != tc.want {
			t.Errorf("Classify(%q) = %v, want %v", tc.stmt, got, tc.want)
		}
	}
}

func TestClassifyCustomTypeSetupAsStateNeutral(t *testing.T) {
	c := NewClassifier()
	for _, statement := range []string{
		`CREATE DOMAIN short_code AS varchar(16);`,
		`CREATE TYPE order_status AS ENUM ('open', 'closed');`,
		`CREATE EXTENSION IF NOT EXISTS citext;`,
		"CREATE TYPE\nmood AS ENUM ('sad', 'ok');",
		"CREATE\tDOMAIN short_code AS text;",
		`ALTER TYPE order_status ADD VALUE 'archived';`,
		`ALTER DOMAIN short_code SET NOT NULL;`,
		`ALTER EXTENSION citext UPDATE;`,
		`DROP TYPE IF EXISTS order_status;`,
		`DROP DOMAIN short_code;`,
		`DROP EXTENSION citext;`,
		`COMMENT ON TYPE order_status IS 'state';`,
		`COMMENT ON DOMAIN short_code IS 'code';`,
		"-- setup\nCREATE TYPE mood AS ENUM ('sad');",
	} {
		if got := c.Classify(statement); got != StmtNonDDL {
			t.Errorf("Classify(%q) = %v, want state-neutral %v", statement, got, StmtNonDDL)
		}
	}
}

func TestClassifyTableStatementsAreNotTypeSetup(t *testing.T) {
	c := NewClassifier()
	if got := c.Classify(`ALTER TABLE posts ALTER COLUMN body TYPE citext;`); got != StmtAlterTable {
		t.Errorf("ALTER TABLE .. TYPE classified as %v, want %v", got, StmtAlterTable)
	}
	if got := c.Classify(`DROP TABLE types;`); got != StmtDropTable {
		t.Errorf("DROP TABLE classified as %v, want %v", got, StmtDropTable)
	}
}
