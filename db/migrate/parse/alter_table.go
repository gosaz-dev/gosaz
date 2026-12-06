package parse

import (
	"fmt"
	"strings"

	"github.com/gosaz-dev/gosaz/db/migrate/core"
)

// alterTableStatement is an ALTER TABLE statement split into its top-level,
// comma-separated actions.
type alterTableStatement struct {
	sql     string
	table   string
	actions [][]sqlToken
}

// splitAlterTable tokenizes an ALTER TABLE statement. It reports false for
// any other statement.
func splitAlterTable(sql string) (alterTableStatement, bool) {
	tokens, ok := tokenizeSQL(sql)
	if !ok {
		return alterTableStatement{}, false
	}
	for len(tokens) > 0 && tokens[len(tokens)-1].isPunct(";") {
		tokens = tokens[:len(tokens)-1]
	}
	if len(tokens) < 3 || !tokens[0].isWord("ALTER") || !tokens[1].isWord("TABLE") {
		return alterTableStatement{}, false
	}
	rest := tokens[2:]
	if len(rest) >= 2 && rest[0].isWord("IF") && rest[1].isWord("EXISTS") {
		rest = rest[2:]
	}
	if len(rest) > 0 && rest[0].isWord("ONLY") {
		rest = rest[1:]
	}
	if len(rest) == 0 {
		return alterTableStatement{}, false
	}
	table, ok := rest[0].identifier()
	if !ok {
		return alterTableStatement{}, false
	}
	rest = rest[1:]
	if len(rest) > 0 && rest[0].isPunct("*") {
		rest = rest[1:]
	}
	if len(rest) == 0 {
		return alterTableStatement{}, false
	}
	return alterTableStatement{sql: sql, table: table, actions: splitTopLevel(rest)}, true
}

// alterColumnAction is one ALTER [COLUMN] c <action> of an ALTER TABLE.
type alterColumnAction struct {
	column string
	tokens []sqlToken // the action after the column name
}

// alterColumnActionOf returns the ALTER COLUMN action action holds, if any.
func alterColumnActionOf(action []sqlToken) (alterColumnAction, bool) {
	if len(action) < 2 || !action[0].isWord("ALTER") {
		return alterColumnAction{}, false
	}
	rest := action[1:]
	if len(rest) > 1 && rest[0].isWord("COLUMN") {
		rest = rest[1:]
	}
	column, ok := rest[0].identifier()
	if !ok || len(rest) < 2 {
		return alterColumnAction{}, false
	}
	return alterColumnAction{column: column, tokens: rest[1:]}, true
}

// alterColumnActions returns the ALTER COLUMN actions of an ALTER TABLE
// statement. It reports false when the statement has none, and an error when
// it mixes them with other actions, which replay cannot apply together.
func (s alterTableStatement) alterColumnActions() ([]alterColumnAction, bool, error) {
	var actions []alterColumnAction
	for _, tokens := range s.actions {
		action, ok := alterColumnActionOf(tokens)
		if !ok {
			continue
		}
		actions = append(actions, action)
	}
	if len(actions) == 0 {
		return nil, false, nil
	}
	if len(actions) != len(s.actions) {
		return nil, true, fmt.Errorf("ALTER TABLE %s mixes ALTER COLUMN with other actions; write each action as its own ALTER TABLE statement", s.table)
	}
	return actions, true, nil
}

// typeClause is the TYPE clause of an ALTER COLUMN action.
type typeClause struct {
	typeSQL  string
	hasUsing bool
}

// typeClauseOf returns the [SET DATA] TYPE clause of an ALTER COLUMN action.
func (a alterColumnAction) typeClauseOf(sql string) (typeClause, bool, error) {
	tokens := a.tokens
	if len(tokens) >= 3 && tokens[0].isWord("SET") && tokens[1].isWord("DATA") {
		tokens = tokens[2:]
	}
	if len(tokens) == 0 || !tokens[0].isWord("TYPE") {
		return typeClause{}, false, nil
	}
	if len(tokens) < 2 {
		return typeClause{}, true, fmt.Errorf("ALTER COLUMN %s TYPE has no type", a.column)
	}
	// The type ends at the first COLLATE or USING; the USING expression
	// itself is not inspected.
	end, typeEnded := tokens[len(tokens)-1].end, false
	clause := typeClause{}
	for _, token := range tokens[2:] {
		if !typeEnded && (token.isWord("COLLATE") || token.isWord("USING")) {
			end, typeEnded = token.start, true
		}
		if token.isWord("USING") {
			clause.hasUsing = true
			break
		}
	}
	typeSQL := strings.TrimSpace(sql[tokens[1].start:end])
	if _, ok := parseWholeSQLType(typeSQL); !ok {
		return typeClause{}, true, fmt.Errorf("ALTER COLUMN %s TYPE: cannot parse type %q", a.column, typeSQL)
	}
	clause.typeSQL = typeSQL
	return clause, true, nil
}

// change returns the schema change an ALTER COLUMN action makes. It reports
// false for actions that do not change the column's model, such as SET
// STATISTICS or SET STORAGE.
func (a alterColumnAction) change(table, sql string) (*core.AlterColumn, bool, error) {
	change := &core.AlterColumn{Table: table, Column: a.column}
	tokens := a.tokens
	switch {
	case len(tokens) == 3 && tokens[1].isWord("NOT") && tokens[2].isWord("NULL") && (tokens[0].isWord("SET") || tokens[0].isWord("DROP")):
		notNull := tokens[0].isWord("SET")
		change.NotNull = &notNull
		return change, true, nil
	case len(tokens) == 2 && tokens[0].isWord("DROP") && tokens[1].isWord("DEFAULT"):
		change.DropDefault = true
		return change, true, nil
	case len(tokens) > 2 && tokens[0].isWord("SET") && tokens[1].isWord("DEFAULT"):
		change.SetDefault = true
		expression := sql[tokens[2].start:tokens[len(tokens)-1].end]
		change.Default, change.DBDefault = parseDefault(readExpression(expression))
		return change, true, nil
	}
	clause, isType, err := a.typeClauseOf(sql)
	if err != nil || !isType {
		return nil, false, err
	}
	typeName, _, _ := matchSQLTypeExpression(clause.typeSQL)
	field := fieldForSQLType("", typeName)
	change.NewType = &field
	return change, true, nil
}

// parseAlterColumns replays every ALTER COLUMN action of an ALTER TABLE
// statement, in order. It reports false for a statement without ALTER COLUMN
// actions.
func parseAlterColumns(sql string) ([]core.Change, bool, error) {
	statement, ok := splitAlterTable(strings.TrimSpace(sql))
	if !ok {
		return nil, false, nil
	}
	actions, ok, err := statement.alterColumnActions()
	if !ok || err != nil {
		return nil, ok, err
	}
	var changes []core.Change
	for _, action := range actions {
		change, ok, err := action.change(statement.table, statement.sql)
		if err != nil {
			return nil, true, fmt.Errorf("ALTER TABLE %s: %w", statement.table, err)
		}
		if ok {
			changes = append(changes, change)
		}
	}
	return changes, true, nil
}

// AlterColumnTypeChange is one ALTER COLUMN .. TYPE action of a statement.
type AlterColumnTypeChange struct {
	Table    string
	Column   string
	Type     string // the type as written, without COLLATE and USING
	HasUsing bool
}

// AlterColumnTypeChanges returns every ALTER COLUMN .. TYPE action of an
// ALTER TABLE statement, including those of a multi-action statement.
func AlterColumnTypeChanges(sql string) []AlterColumnTypeChange {
	statement, ok := splitAlterTable(strings.TrimSpace(sql))
	if !ok {
		return nil
	}
	var changes []AlterColumnTypeChange
	for _, tokens := range statement.actions {
		action, ok := alterColumnActionOf(tokens)
		if !ok {
			continue
		}
		clause, isType, err := action.typeClauseOf(statement.sql)
		if err != nil || !isType {
			continue
		}
		changes = append(changes, AlterColumnTypeChange{
			Table: statement.table, Column: action.column, Type: clause.typeSQL, HasUsing: clause.hasUsing,
		})
	}
	return changes
}
