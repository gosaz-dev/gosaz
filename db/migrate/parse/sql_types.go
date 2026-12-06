package parse

import (
	"strings"

	"github.com/gosaz-dev/gosaz/db/migrate/core"
)

// sqlTypeAliases maps PostgreSQL aliases to the spellings emitted by the SQL
// builder. Modifiers and array suffixes are preserved by CanonicalSQLType.
var sqlTypeAliases = map[string]string{
	"INT8":              "BIGINT",
	"INT4":              "INTEGER",
	"INT":               "INTEGER",
	"INT2":              "SMALLINT",
	"BOOL":              "BOOLEAN",
	"FLOAT8":            "DOUBLE PRECISION",
	"FLOAT4":            "REAL",
	"TIMESTAMPTZ":       "TIMESTAMP WITH TIME ZONE",
	"TIMETZ":            "TIME WITH TIME ZONE",
	"CHARACTER VARYING": "VARCHAR",
	"CHAR VARYING":      "VARCHAR",
	"CHARACTER":         "CHAR",
	"BPCHAR":            "CHAR",
	"VARBIT":            "BIT VARYING",
	"DECIMAL":           "NUMERIC",
	"DEC":               "NUMERIC",
}

// sqlGrammarTypeKeywords are type names PostgreSQL's grammar translates. A
// quoted spelling names the catalog type literally, which differs ("char" is
// a one-byte internal type, not CHAR(1)) or does not exist ("integer"), so a
// quoted keyword is never folded to the keyword.
var sqlGrammarTypeKeywords = map[string]bool{
	"BIGINT": true, "BIT": true, "BOOLEAN": true, "CHAR": true, "CHARACTER": true,
	"DEC": true, "DECIMAL": true, "DOUBLE": true, "FLOAT": true, "INT": true,
	"INTEGER": true, "NATIONAL": true, "NCHAR": true, "REAL": true, "SMALLINT": true,
}

// builtInSQLTypes lists, once, the PostgreSQL types that are not custom: what
// the column builders emit for built-in field types plus PostgreSQL's
// standard scalar types, in CanonicalSQLType spelling without modifiers and
// array dimensions. A column type change between two of them needs no
// handwritten USING cast.
var builtInSQLTypes = map[string]bool{
	// Numeric.
	"SMALLINT": true, "INTEGER": true, "BIGINT": true, "NUMERIC": true,
	"REAL": true, "DOUBLE PRECISION": true, "FLOAT": true, "MONEY": true,
	// Character and binary.
	"TEXT": true, "VARCHAR": true, "CHAR": true, `"char"`: true, "NAME": true,
	"BYTEA": true, "BLOB": true,
	// Boolean, bit strings, UUID.
	"BOOLEAN": true, "BIT": true, "BIT VARYING": true, "UUID": true,
	// Date and time.
	"DATE": true, "TIME": true, "TIME WITH TIME ZONE": true,
	"TIMESTAMP": true, "TIMESTAMP WITH TIME ZONE": true, "INTERVAL": true,
	// JSON, XML and text search.
	"JSON": true, "JSONB": true, "XML": true, "TSVECTOR": true, "TSQUERY": true,
	// Network addresses.
	"INET": true, "CIDR": true, "MACADDR": true, "MACADDR8": true,
	// Geometric.
	"POINT": true, "LINE": true, "LSEG": true, "BOX": true, "PATH": true,
	"POLYGON": true, "CIRCLE": true,
}

// sqlTypeExpr is a parsed column type.
type sqlTypeExpr struct {
	parts    []sqlToken // schema-qualified name, one identifier token each
	words    string     // second word of a multi-word name, upper-cased
	modifier []sqlToken // tokens inside the type modifier parentheses
	hasMod   bool
	timeZone string // " WITH TIME ZONE" or " WITHOUT TIME ZONE"
	arrays   []string
}

func (e sqlTypeExpr) qualified() bool { return len(e.parts) > 1 }

func (e sqlTypeExpr) quoted() bool {
	for _, part := range e.parts {
		if part.kind == sqlQuoted {
			return true
		}
	}
	return false
}

// render spells the type named name with its modifier, time zone and array
// suffixes, without insignificant whitespace.
func (e sqlTypeExpr) render(name string) string {
	var b strings.Builder
	b.WriteString(name)
	if e.hasMod {
		b.WriteString("(" + renderSQLTokens(e.modifier) + ")")
	}
	b.WriteString(e.timeZone)
	for _, array := range e.arrays {
		b.WriteString(array)
	}
	return b.String()
}

// normalizedName spells the name with unquoted words upper-cased and quoted
// identifiers kept exactly.
func (e sqlTypeExpr) normalizedName() string {
	name := renderSQLTokens(e.parts[:1])
	for _, part := range e.parts[1:] {
		name += "." + renderSQLTokens([]sqlToken{part})
	}
	if e.words != "" {
		name += " " + e.words
	}
	return name
}

func (e sqlTypeExpr) normalized() string { return e.render(e.normalizedName()) }

// sqlTypeParser reads one type expression from SQL text.
type sqlTypeParser struct {
	s   string
	pos int
}

// peek returns the token at the parser position without consuming it.
func (p *sqlTypeParser) peek() (sqlToken, bool) {
	token, next, ok := nextSQLToken(p.s, p.pos)
	if !ok || next == p.pos {
		return sqlToken{}, false
	}
	return token, true
}

func (p *sqlTypeParser) take() (sqlToken, bool) {
	token, ok := p.peek()
	if ok {
		p.pos = token.end
	}
	return token, ok
}

// takeWord consumes the next token if it is the unquoted keyword word.
func (p *sqlTypeParser) takeWord(word string) bool {
	token, ok := p.peek()
	if !ok || !token.isWord(word) {
		return false
	}
	p.pos = token.end
	return true
}

func (p *sqlTypeParser) takePunct(punct string) bool {
	token, ok := p.peek()
	if !ok || !token.isPunct(punct) {
		return false
	}
	p.pos = token.end
	return true
}

func (p *sqlTypeParser) takeIdentifier() (sqlToken, bool) {
	token, ok := p.peek()
	if !ok || (token.kind != sqlWord && token.kind != sqlQuoted) {
		return sqlToken{}, false
	}
	p.pos = token.end
	return token, true
}

func (p *sqlTypeParser) parse() (sqlTypeExpr, bool) {
	var expr sqlTypeExpr
	first, ok := p.takeIdentifier()
	if !ok {
		return expr, false
	}
	expr.parts = []sqlToken{first}
	for p.takePunct(".") {
		part, ok := p.takeIdentifier()
		if !ok {
			return expr, false
		}
		expr.parts = append(expr.parts, part)
	}

	// A schema-qualified or quoted name is opaque: a following word starts a
	// constraint, not a multi-word type name or a time zone suffix.
	plain := !expr.qualified() && !expr.quoted()
	if plain {
		expr.words = p.multiWordSuffix(strings.ToUpper(first.text))
	}
	if p.takePunct("(") {
		modifier, ok := p.modifierTokens()
		if !ok {
			return expr, false
		}
		expr.modifier, expr.hasMod = modifier, true
	}
	// Precision precedes this suffix, as in TIMESTAMP(3) WITH TIME ZONE.
	if plain {
		expr.timeZone = p.timeZoneSuffix()
	}
	arrays, ok := p.arraySuffixes()
	if !ok {
		return expr, false
	}
	expr.arrays = arrays
	return expr, true
}

func (p *sqlTypeParser) multiWordSuffix(word string) string {
	switch word {
	case "DOUBLE":
		if p.takeWord("PRECISION") {
			return "PRECISION"
		}
	case "CHARACTER", "CHAR", "BIT":
		if p.takeWord("VARYING") {
			return "VARYING"
		}
	}
	return ""
}

// modifierTokens reads the tokens up to the parenthesis closing the one
// already consumed. A string literal is one token, so a ")" inside it does
// not end the modifier.
func (p *sqlTypeParser) modifierTokens() ([]sqlToken, bool) {
	var tokens []sqlToken
	depth := 1
	for {
		token, ok := p.take()
		if !ok {
			return nil, false
		}
		switch {
		case token.isPunct("("):
			depth++
		case token.isPunct(")"):
			depth--
			if depth == 0 {
				return tokens, true
			}
		}
		tokens = append(tokens, token)
	}
}

func (p *sqlTypeParser) timeZoneSuffix() string {
	saved := p.pos
	for _, prefix := range []string{"WITH", "WITHOUT"} {
		if p.takeWord(prefix) && p.takeWord("TIME") && p.takeWord("ZONE") {
			return " " + prefix + " TIME ZONE"
		}
		p.pos = saved
	}
	return ""
}

// arraySuffixes reads [n] and [] and the SQL-standard ARRAY and ARRAY[n].
func (p *sqlTypeParser) arraySuffixes() ([]string, bool) {
	var arrays []string
	for {
		switch {
		case p.takePunct("["):
			dimension, ok := p.arrayDimension()
			if !ok {
				return nil, false
			}
			arrays = append(arrays, dimension)
		case p.takeWord("ARRAY"):
			dimension := "[]"
			if p.takePunct("[") {
				var ok bool
				if dimension, ok = p.arrayDimension(); !ok {
					return nil, false
				}
			}
			arrays = append(arrays, dimension)
		default:
			return arrays, true
		}
	}
}

// arrayDimension reads an optional size and the closing bracket.
func (p *sqlTypeParser) arrayDimension() (string, bool) {
	token, ok := p.take()
	if !ok {
		return "", false
	}
	if token.isPunct("]") {
		return "[]", true
	}
	if token.kind != sqlNumber || !p.takePunct("]") {
		return "", false
	}
	return "[" + token.text + "]", true
}

// parseSQLTypeAt parses the type expression at the beginning of sql and
// returns it with the byte offset just past it.
func parseSQLTypeAt(sql string) (sqlTypeExpr, int, bool) {
	p := &sqlTypeParser{s: sql}
	expr, ok := p.parse()
	return expr, p.pos, ok
}

// parseWholeSQLType parses sqlType, which must hold nothing but one type.
func parseWholeSQLType(sqlType string) (sqlTypeExpr, bool) {
	expr, end, ok := parseSQLTypeAt(sqlType)
	if !ok {
		return expr, false
	}
	rest, complete := tokenizeSQL(sqlType[end:])
	return expr, complete && len(rest) == 0
}

// matchSQLTypeExpression returns the normalized type expression at the
// beginning of sql and the number of consumed bytes. It deliberately
// recognizes only type syntax, leaving column constraints for the caller.
func matchSQLTypeExpression(sql string) (string, int, bool) {
	expr, end, ok := parseSQLTypeAt(sql)
	if !ok {
		return "", 0, false
	}
	return expr.normalized(), end, true
}

// NormalizeSQLType upper-cases unquoted SQL words and removes insignificant
// whitespace. Quoted identifiers and string literals keep their exact
// spelling, and both array syntaxes are spelled with brackets.
func NormalizeSQLType(sqlType string) string {
	if expr, ok := parseWholeSQLType(sqlType); ok {
		return expr.normalized()
	}
	tokens, ok := tokenizeSQL(sqlType)
	if !ok {
		return strings.TrimSpace(sqlType)
	}
	return renderSQLTokens(tokens)
}

// CanonicalSQLTypeFor returns the spelling under which two column types of
// driver compare equal. PostgreSQL aliases are resolved only for PostgreSQL:
// SQLite derives column affinity and rowid behavior from the declared
// spelling, so INT and INTEGER differ there.
func CanonicalSQLTypeFor(driver core.Driver, sqlType string) string {
	if driver.IsPostgreSQL() {
		return CanonicalSQLType(sqlType)
	}
	return NormalizeSQLType(sqlType)
}

// CanonicalSQLType maps PostgreSQL aliases to one comparison spelling while
// preserving modifiers, dimensions and non-system schema qualification.
func CanonicalSQLType(sqlType string) string {
	expr, ok := parseWholeSQLType(sqlType)
	if !ok {
		return NormalizeSQLType(sqlType)
	}
	parts := expr.parts
	if len(parts) > 1 && canonicalSQLTypeIdentifier(parts[0]) == "PG_CATALOG" {
		parts = parts[1:]
	}
	name := canonicalSQLTypeIdentifier(parts[0])
	for _, part := range parts[1:] {
		name += "." + canonicalSQLTypeIdentifier(part)
	}
	if expr.words != "" {
		name += " " + expr.words
	}
	if alias, ok := sqlTypeAliases[name]; ok && len(parts) == 1 {
		name = alias
	}
	if base, suffix, ok := strings.Cut(name, " WITH TIME ZONE"); ok && suffix == "" && expr.timeZone == "" {
		// TIMESTAMPTZ(3) is TIMESTAMP(3) WITH TIME ZONE.
		name, expr.timeZone = base, " WITH TIME ZONE"
	}
	if expr.timeZone == " WITHOUT TIME ZONE" {
		expr.timeZone = "" // PostgreSQL's default for TIME and TIMESTAMP.
	}
	return expr.render(name)
}

// canonicalSQLTypeIdentifier folds an identifier as PostgreSQL resolves it:
// a quoted lower-case identifier names the same type as its unquoted
// spelling, except for grammar keywords (see sqlGrammarTypeKeywords).
func canonicalSQLTypeIdentifier(token sqlToken) string {
	if token.kind == sqlWord {
		return strings.ToUpper(token.text)
	}
	name, _ := token.identifier()
	if !isPlainLowerSQLIdentifier(name) || sqlGrammarTypeKeywords[strings.ToUpper(name)] {
		return token.text
	}
	return strings.ToUpper(name)
}

func isPlainLowerSQLIdentifier(name string) bool {
	if name == "" || !isSQLIdentStart(name[0]) {
		return false
	}
	for i := 0; i < len(name); i++ {
		if !isSQLIdentPart(name[i]) || name[i] >= 'A' && name[i] <= 'Z' {
			return false
		}
	}
	return true
}

// IsBuiltInSQLType reports whether sqlType is a built-in PostgreSQL type (see
// builtInSQLTypes). Aliases, modifiers, array dimensions and pg_catalog
// qualification are accepted through CanonicalSQLType.
func IsBuiltInSQLType(sqlType string) bool {
	return builtInSQLTypes[sqlTypeWithoutModifiers(sqlType)]
}

// sqlTypeWithoutModifiers returns the canonical type name without its
// modifier and array dimensions.
func sqlTypeWithoutModifiers(sqlType string) string {
	canonical := CanonicalSQLType(sqlType)
	expr, ok := parseWholeSQLType(canonical)
	if !ok {
		return canonical
	}
	expr.modifier, expr.hasMod, expr.arrays = nil, false, nil
	return expr.normalized()
}
