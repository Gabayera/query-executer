package token

import "strings"

// keywords maps canonical uppercase SQL spellings to token kinds.
var keywords = map[string]Type{
	"SELECT":   Select,
	"DISTINCT": Distinct,
	"AS":       As,
	"FROM":     From,
	"WHERE":    Where,
	"GROUP":    Group,
	"BY":       By,
	"HAVING":   Having,
	"ORDER":    Order,
	"ASC":      Asc,
	"DESC":     Desc,
	"OFFSET":   Offset,
	"FETCH":    Fetch,
	"FIRST":    First,
	"ROW":      Row,
	"ROWS":     Rows,
	"ONLY":     Only,
	"JOIN":     Join,
	"INNER":    Inner,
	"LEFT":     Left,
	"RIGHT":    Right,
	"FULL":     Full,
	"OUTER":    Outer,
	"CROSS":    Cross,
	"ON":       On,
	"USING":    Using,
	"AND":      And,
	"OR":       Or,
	"NOT":      Not,
	"TRUE":     True,
	"FALSE":    False,
	"NULL":     Null,
	"IS":       Is,
	"LIKE":     Like,
	"IN":       In,
	"BETWEEN":  Between,
	"EXISTS":   Exists,
}

// LookupKeyword matches a complete lexeme using ASCII case-insensitive spelling.
// It returns Identifier when the lexeme is absent from the registry.
func LookupKeyword(lexeme string) Type {
	for i := 0; i < len(lexeme); i++ {
		if lexeme[i] >= 0x80 {
			return Identifier
		}
	}

	if kind, ok := keywords[strings.ToUpper(lexeme)]; ok {
		return kind
	}
	return Identifier
}
