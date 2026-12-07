package parse

import (
	"strings"

	"github.com/gosaz-dev/gosaz/db/migrate/core"
)

// parseCommentStatement parses PostgreSQL COMMENT ON TABLE and COMMENT ON COLUMN
// statements into SetTableComment or SetColumnComment changes. It returns nil
// when stmt cannot be parsed as a valid table or column comment statement.
func parseCommentStatement(sql string) core.Change {
	tokens, ok := tokenizeSQL(sql)
	if !ok {
		return nil
	}
	for len(tokens) > 0 && tokens[len(tokens)-1].isPunct(";") {
		tokens = tokens[:len(tokens)-1]
	}
	if len(tokens) < 6 || !tokens[0].isWord("COMMENT") || !tokens[1].isWord("ON") {
		return nil
	}

	isTable := tokens[2].isWord("TABLE")
	isColumn := tokens[2].isWord("COLUMN")
	if !isTable && !isColumn {
		return nil
	}

	parts, rest, ok := parseQualifiedIdentifier(tokens[3:])
	if !ok || len(rest) != 2 || !rest[0].isWord("IS") {
		return nil
	}

	var comment *string
	switch {
	case rest[1].isWord("NULL"):
		comment = nil
	case rest[1].kind == sqlString:
		val, ok := unquoteSQLString(rest[1].text)
		if !ok {
			return nil
		}
		comment = &val
	default:
		return nil
	}

	if isTable {
		if len(parts) != 1 && len(parts) != 2 {
			return nil
		}
		return &core.SetTableComment{
			Table:   parts[len(parts)-1],
			Comment: comment,
		}
	}

	if len(parts) != 2 && len(parts) != 3 {
		return nil
	}
	return &core.SetColumnComment{
		Table:   parts[len(parts)-2],
		Column:  parts[len(parts)-1],
		Comment: comment,
	}
}

// parseQualifiedIdentifier reads a dot-separated sequence of SQL identifiers
// (unquoted or double-quoted) from the start of tokens.
func parseQualifiedIdentifier(tokens []sqlToken) ([]string, []sqlToken, bool) {
	if len(tokens) == 0 {
		return nil, nil, false
	}
	first, ok := tokens[0].identifier()
	if !ok {
		return nil, nil, false
	}
	parts := []string{first}
	i := 1
	for i < len(tokens) && tokens[i].isPunct(".") {
		if i+1 >= len(tokens) {
			return nil, nil, false
		}
		part, ok := tokens[i+1].identifier()
		if !ok {
			return nil, nil, false
		}
		parts = append(parts, part)
		i += 2
	}
	return parts, tokens[i:], true
}

// unquoteSQLString decodes a standard single-quoted, PostgreSQL E'...' escape,
// or dollar-quoted SQL string literal token.
func unquoteSQLString(raw string) (string, bool) {
	if len(raw) < 2 {
		return "", false
	}
	switch raw[0] {
	case '\'':
		if raw[len(raw)-1] != '\'' {
			return "", false
		}
		return strings.ReplaceAll(raw[1:len(raw)-1], "''", "'"), true
	case 'E', 'e':
		if len(raw) < 3 || raw[1] != '\'' || raw[len(raw)-1] != '\'' {
			return "", false
		}
		return unescapeSQLEscapeString(raw[2 : len(raw)-1]), true
	case '$':
		endTag := strings.IndexByte(raw[1:], '$')
		if endTag < 0 {
			return "", false
		}
		tagLen := endTag + 2
		if len(raw) < 2*tagLen || raw[len(raw)-tagLen:] != raw[:tagLen] {
			return "", false
		}
		return raw[tagLen : len(raw)-tagLen], true
	default:
		return "", false
	}
}

func unescapeSQLEscapeString(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\'':
			b.WriteByte('\'')
			if i+1 < len(s) && s[i+1] == '\'' {
				i++
			}
		case '\\':
			if i+1 >= len(s) {
				b.WriteByte('\\')
				continue
			}
			i++
			switch s[i] {
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(s[i])
			}
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
