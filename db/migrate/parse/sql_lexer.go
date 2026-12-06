package parse

import "strings"

// sqlTokenKind classifies a lexical SQL token.
type sqlTokenKind int

const (
	sqlWord   sqlTokenKind = iota // unquoted identifier or keyword
	sqlQuoted                     // "quoted identifier"
	sqlString                     // 'string', E'string' or $tag$string$tag$
	sqlNumber                     // numeric literal
	sqlPunct                      // operator or punctuation, :: as one token
)

// sqlToken is one token; start and end are byte offsets in the source.
type sqlToken struct {
	kind       sqlTokenKind
	text       string
	start, end int
}

// isWord reports whether t is the unquoted keyword word, ignoring case.
func (t sqlToken) isWord(word string) bool {
	return t.kind == sqlWord && strings.EqualFold(t.text, word)
}

func (t sqlToken) isPunct(punct string) bool {
	return t.kind == sqlPunct && t.text == punct
}

// identifier returns the name an identifier token denotes: a quoted
// identifier without its quotes, an unquoted one as written.
func (t sqlToken) identifier() (string, bool) {
	switch t.kind {
	case sqlWord:
		return t.text, true
	case sqlQuoted:
		return strings.ReplaceAll(t.text[1:len(t.text)-1], `""`, `"`), true
	default:
		return "", false
	}
}

// tokenizeSQL splits s into tokens, skipping whitespace and comments. It
// returns false when a quoted identifier, string or block comment is not
// terminated.
func tokenizeSQL(s string) ([]sqlToken, bool) {
	var tokens []sqlToken
	for pos := 0; ; {
		token, next, ok := nextSQLToken(s, pos)
		if !ok {
			return tokens, false
		}
		if next == pos {
			return tokens, true
		}
		tokens = append(tokens, token)
		pos = next
	}
}

// nextSQLToken reads the token at or after pos. At end of input it returns
// next == pos and ok == true.
func nextSQLToken(s string, pos int) (sqlToken, int, bool) {
	pos, ok := skipSQLSpaceAndComments(s, pos)
	if !ok {
		return sqlToken{}, pos, false
	}
	if pos >= len(s) {
		return sqlToken{}, pos, true
	}
	end, kind, ok := scanSQLToken(s, pos)
	if !ok {
		return sqlToken{}, pos, false
	}
	return sqlToken{kind: kind, text: s[pos:end], start: pos, end: end}, end, true
}

func skipSQLSpaceAndComments(s string, pos int) (int, bool) {
	for pos < len(s) {
		switch {
		case isSQLSpace(s[pos]):
			pos++
		case strings.HasPrefix(s[pos:], "--"):
			newline := strings.IndexByte(s[pos:], '\n')
			if newline < 0 {
				return len(s), true
			}
			pos += newline + 1
		case strings.HasPrefix(s[pos:], "/*"):
			end, ok := skipSQLBlockComment(s, pos)
			if !ok {
				return pos, false
			}
			pos = end
		default:
			return pos, true
		}
	}
	return pos, true
}

// skipSQLBlockComment skips a block comment, which nests in PostgreSQL.
func skipSQLBlockComment(s string, pos int) (int, bool) {
	depth := 0
	for pos < len(s) {
		switch {
		case strings.HasPrefix(s[pos:], "/*"):
			depth++
			pos += 2
		case strings.HasPrefix(s[pos:], "*/"):
			depth--
			pos += 2
			if depth == 0 {
				return pos, true
			}
		default:
			pos++
		}
	}
	return pos, false
}

func scanSQLToken(s string, pos int) (int, sqlTokenKind, bool) {
	c := s[pos]
	switch {
	case c == '"':
		end, ok := scanSQLQuoted(s, pos, '"')
		return end, sqlQuoted, ok
	case c == '\'':
		end, ok := scanSQLQuoted(s, pos, '\'')
		return end, sqlString, ok
	case (c == 'E' || c == 'e') && pos+1 < len(s) && s[pos+1] == '\'':
		end, ok := scanSQLEscapeString(s, pos+1)
		return end, sqlString, ok
	case c == '$':
		if end, ok := scanSQLDollarString(s, pos); ok {
			return end, sqlString, true
		}
		return pos + 1, sqlPunct, true
	case isSQLIdentStart(c):
		end := pos + 1
		for end < len(s) && isSQLIdentPart(s[end]) {
			end++
		}
		return end, sqlWord, true
	case c >= '0' && c <= '9' || c == '.' && pos+1 < len(s) && s[pos+1] >= '0' && s[pos+1] <= '9':
		return scanSQLNumber(s, pos), sqlNumber, true
	case c == ':' && pos+1 < len(s) && s[pos+1] == ':':
		return pos + 2, sqlPunct, true
	default:
		return pos + 1, sqlPunct, true
	}
}

// scanSQLQuoted scans a quoted identifier or standard string, in which the
// quote is escaped by doubling it.
func scanSQLQuoted(s string, pos int, quote byte) (int, bool) {
	for i := pos + 1; i < len(s); i++ {
		if s[i] != quote {
			continue
		}
		if i+1 < len(s) && s[i+1] == quote {
			i++
			continue
		}
		return i + 1, true
	}
	return len(s), false
}

// scanSQLEscapeString scans the quoted part of an E'...' string, in which a
// backslash escapes the next character.
func scanSQLEscapeString(s string, pos int) (int, bool) {
	for i := pos + 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '\'':
			if i+1 < len(s) && s[i+1] == '\'' {
				i++
				continue
			}
			return i + 1, true
		}
	}
	return len(s), false
}

// scanSQLDollarString scans $tag$...$tag$. It returns false when pos does not
// start a dollar-quoted string, such as a $1 parameter.
func scanSQLDollarString(s string, pos int) (int, bool) {
	end := pos + 1
	if end < len(s) && isSQLIdentStart(s[end]) {
		for end < len(s) && isSQLIdentPart(s[end]) && s[end] != '$' {
			end++
		}
	}
	if end >= len(s) || s[end] != '$' {
		return pos, false
	}
	tag := s[pos : end+1]
	closing := strings.Index(s[end+1:], tag)
	if closing < 0 {
		return pos, false
	}
	return end + 1 + closing + len(tag), true
}

func scanSQLNumber(s string, pos int) int {
	end := pos
	for end < len(s) && (s[end] >= '0' && s[end] <= '9' || s[end] == '.') {
		end++
	}
	if end < len(s) && (s[end] == 'e' || s[end] == 'E') {
		exponent := end + 1
		if exponent < len(s) && (s[exponent] == '+' || s[exponent] == '-') {
			exponent++
		}
		if exponent < len(s) && s[exponent] >= '0' && s[exponent] <= '9' {
			end = exponent
			for end < len(s) && s[end] >= '0' && s[end] <= '9' {
				end++
			}
		}
	}
	return end
}

func isSQLSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

func isSQLIdentStart(c byte) bool {
	return c == '_' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= 0x80
}

func isSQLIdentPart(c byte) bool {
	return isSQLIdentStart(c) || c >= '0' && c <= '9' || c == '$'
}

// splitTopLevel splits tokens on commas outside parentheses and brackets.
func splitTopLevel(tokens []sqlToken) [][]sqlToken {
	var parts [][]sqlToken
	depth, start := 0, 0
	for i, token := range tokens {
		if token.kind != sqlPunct {
			continue
		}
		switch token.text {
		case "(", "[":
			depth++
		case ")", "]":
			depth--
		case ",":
			if depth == 0 {
				parts = append(parts, tokens[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, tokens[start:])
}

// renderSQLTokens joins tokens in a compact canonical spelling: unquoted
// words upper-cased, quoted identifiers and strings kept exactly, and a
// single space only between adjacent words, literals and identifiers.
func renderSQLTokens(tokens []sqlToken) string {
	var b strings.Builder
	for i, token := range tokens {
		if i > 0 && token.kind != sqlPunct && tokens[i-1].kind != sqlPunct {
			b.WriteByte(' ')
		}
		if token.kind == sqlWord {
			b.WriteString(strings.ToUpper(token.text))
		} else {
			b.WriteString(token.text)
		}
	}
	return b.String()
}
