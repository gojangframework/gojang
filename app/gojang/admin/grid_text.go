package admin

import (
	"database/sql/driver"
	"strings"
	"unicode"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"modernc.org/sqlite"
)

const (
	gridASCIIWhitespace  = "\t\n\v\f\r "
	gridLatin1Whitespace = gridASCIIWhitespace + "\u0085\u00a0"
	// These are the whitespace characters recognized by strings.TrimSpace.
	gridWhitespace = gridLatin1Whitespace + "\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000"
)

const sqliteGridFold = "gojang_grid_fold"

var (
	postgresUTF8Upper, postgresUTF8Lower     = gridCaseMapping(unicode.MaxRune)
	postgresLatin1Upper, postgresLatin1Lower = gridCaseMapping(unicode.MaxLatin1)
)

func gridCaseMapping(maxRune rune) ([]byte, []byte) {
	var from, to strings.Builder
	for _, span := range unicode.CaseRanges {
		for r := rune(span.Lo); r <= rune(span.Hi) && r <= maxRune; r++ {
			if lower := unicode.ToLower(r); lower != r && lower <= maxRune {
				from.WriteRune(r)
				to.WriteRune(lower)
			}
		}
	}
	return []byte(from.String()), []byte(to.String())
}

func init() {
	// SQLite's built-in lower() handles ASCII. Register Go's case conversion
	// before the application opens any SQLite connections.
	sqlite.MustRegisterDeterministicScalarFunction(sqliteGridFold, 2, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		value, ok := args[0].(string)
		if !ok {
			return nil, nil
		}
		if args[1] == int64(1) {
			value = strings.TrimSpace(value)
		}
		return strings.ToLower(value), nil
	})
}

func gridTextMatch(s *entsql.Selector, storageKey, value string, exact bool) *entsql.Predicate {
	column := s.C(storageKey)
	value = strings.ToLower(value)
	return entsql.P().Append(func(b *entsql.Builder) {
		if exact {
			writeFoldedGridText(b, column, true)
			b.WriteString(" = ").Arg(value)
			return
		}
		// Substring functions treat % and _ in the input as literal characters.
		if b.Dialect() == dialect.SQLite {
			b.WriteString("INSTR(")
		} else {
			b.WriteString("STRPOS(")
		}
		writeFoldedGridText(b, column, false)
		b.Comma().Arg(value).WriteString(") > 0")
	})
}

func writeFoldedGridText(b *entsql.Builder, column string, trim bool) {
	if b.Dialect() == dialect.SQLite {
		b.WriteString(sqliteGridFold).WriteString("(").Ident(column)
		if trim {
			b.WriteString(", 1)")
		} else {
			b.WriteString(", 0)")
		}
		return
	}

	// Bind UTF-8 mappings as bytea so PostgreSQL can receive them even
	// when its server encoding cannot represent some of the characters.
	if trim {
		b.WriteString("BTRIM(")
	}
	b.WriteString("CASE current_setting('server_encoding') WHEN 'UTF8' THEN ").
		WriteString("CASE WHEN OCTET_LENGTH(").Ident(column).
		WriteString(") = CHAR_LENGTH(").Ident(column).
		WriteString(") THEN LOWER(").Ident(column).WriteString(" COLLATE \"C\") ELSE ")
	writePostgresCaseMap(b, column, postgresUTF8Upper, postgresUTF8Lower)
	b.WriteString(" END WHEN 'LATIN1' THEN ")
	writePostgresCaseMap(b, column, postgresLatin1Upper, postgresLatin1Lower)
	b.WriteString(" ELSE LOWER(").Ident(column).WriteString(") END")
	if trim {
		b.Comma().WriteString("CASE current_setting('server_encoding') WHEN 'UTF8' THEN CONVERT_FROM(").
			Arg([]byte(gridWhitespace)).WriteString(", 'UTF8') WHEN 'LATIN1' THEN CONVERT_FROM(").
			Arg([]byte(gridLatin1Whitespace)).WriteString(", 'UTF8') ELSE ").Arg(gridASCIIWhitespace).
			WriteString(" END)")
	}
}

func writePostgresCaseMap(b *entsql.Builder, column string, from, to []byte) {
	b.WriteString("TRANSLATE(").Ident(column).WriteString(", CONVERT_FROM(").
		Arg(from).WriteString(", 'UTF8'), CONVERT_FROM(").Arg(to).WriteString(", 'UTF8'))")
}
