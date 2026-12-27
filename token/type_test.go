package token

import "testing"

func TestTypeZeroValue(t *testing.T) {
	var zero Type
	if zero != Illegal {
		t.Errorf("zero Type = %d, want Illegal (%d)", zero, Illegal)
	}
}

func TestTypeValuesAreDistinct(t *testing.T) {
	kinds := []Type{
		Illegal, EOF,
		Identifier, QuotedIdentifier, Number, String,
		Plus, Minus, Star, Slash,
		Equal, NotEqual, Less, LessEqual, Greater, GreaterEqual,
		Comma, Dot, Semicolon, LeftParen, RightParen,
		Select, Distinct, As, From, Where, Group, By, Having, Order, Asc, Desc,
		Offset, Fetch, First, Row, Rows, Only,
		Join, Inner, Left, Right, Full, Outer, Cross, On, Using,
		And, Or, Not, True, False, Null, Is, Like, In, Between, Exists,
	}

	seen := make(map[Type]int, len(kinds))
	for i, kind := range kinds {
		if previous, ok := seen[kind]; ok {
			t.Errorf("token kind at index %d shares value %d with index %d", i, kind, previous)
		}
		seen[kind] = i
	}
}

func TestTypeString(t *testing.T) {
	tests := []struct {
		kind Type
		want string
	}{
		{Illegal, "illegal token"},
		{EOF, "end of input"},
		{Identifier, "identifier"},
		{QuotedIdentifier, "quoted identifier"},
		{Number, "number"},
		{String, "string literal"},
		{Plus, "+"}, {Minus, "-"}, {Star, "*"}, {Slash, "/"},
		{Equal, "="}, {NotEqual, "<>"}, {Less, "<"}, {LessEqual, "<="},
		{Greater, ">"}, {GreaterEqual, ">="},
		{Comma, ","}, {Dot, "."}, {Semicolon, ";"}, {LeftParen, "("}, {RightParen, ")"},
		{Select, "SELECT"}, {Distinct, "DISTINCT"}, {As, "AS"}, {From, "FROM"},
		{Where, "WHERE"}, {Group, "GROUP"}, {By, "BY"}, {Having, "HAVING"},
		{Order, "ORDER"}, {Asc, "ASC"}, {Desc, "DESC"},
		{Offset, "OFFSET"}, {Fetch, "FETCH"}, {First, "FIRST"},
		{Row, "ROW"}, {Rows, "ROWS"}, {Only, "ONLY"},
		{Join, "JOIN"}, {Inner, "INNER"}, {Left, "LEFT"}, {Right, "RIGHT"},
		{Full, "FULL"}, {Outer, "OUTER"}, {Cross, "CROSS"}, {On, "ON"}, {Using, "USING"},
		{And, "AND"}, {Or, "OR"}, {Not, "NOT"}, {True, "TRUE"}, {False, "FALSE"},
		{Null, "NULL"}, {Is, "IS"}, {Like, "LIKE"}, {In, "IN"}, {Between, "BETWEEN"},
		{Exists, "EXISTS"},
		{Type(-1), "unknown token (-1)"},
		{Type(1000), "unknown token (1000)"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.kind.String(); got != tt.want {
				t.Errorf("Type(%d).String() = %q, want %q", tt.kind, got, tt.want)
			}
		})
	}
}
