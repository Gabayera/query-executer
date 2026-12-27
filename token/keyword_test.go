package token

import (
	"strings"
	"testing"
)

func TestKeywordRegistry(t *testing.T) {
	want := map[string]Type{
		"SELECT": Select, "DISTINCT": Distinct, "AS": As,
		"FROM": From, "WHERE": Where, "GROUP": Group, "BY": By,
		"HAVING": Having, "ORDER": Order, "ASC": Asc, "DESC": Desc,
		"OFFSET": Offset, "FETCH": Fetch, "FIRST": First,
		"ROW": Row, "ROWS": Rows, "ONLY": Only,
		"JOIN": Join, "INNER": Inner, "LEFT": Left, "RIGHT": Right,
		"FULL": Full, "OUTER": Outer, "CROSS": Cross, "ON": On, "USING": Using,
		"AND": And, "OR": Or, "NOT": Not, "TRUE": True, "FALSE": False,
		"NULL": Null, "IS": Is, "LIKE": Like, "IN": In, "BETWEEN": Between,
		"EXISTS": Exists,
	}

	for spelling, wantKind := range want {
		got, ok := keywords[spelling]
		if !ok {
			t.Errorf("missing keyword %q", spelling)
		} else if got != wantKind {
			t.Errorf("keyword %q has kind %v, want %v", spelling, got, wantKind)
		}
	}

	for spelling := range keywords {
		if _, ok := want[spelling]; !ok {
			t.Errorf("unexpected registry entry %q", spelling)
		}
	}
}

func TestLookupKeywordRegisteredSpellings(t *testing.T) {
	for spelling, want := range keywords {
		t.Run(spelling, func(t *testing.T) {
			for _, lexeme := range []string{spelling, strings.ToLower(spelling)} {
				if got := LookupKeyword(lexeme); got != want {
					t.Errorf("LookupKeyword(%q) = %v, want %v", lexeme, got, want)
				}
			}
		})
	}
}

func TestLookupKeywordExactMatch(t *testing.T) {
	tests := []struct {
		lexeme string
		want   Type
	}{
		{"sElEcT", Select},
		{"nUlL", Null},
		{"selective", Identifier},
		{"select_1", Identifier},
		{"préfixe", Identifier},
		{"ſelect", Identifier},
		{"ın", Identifier},
		{"", Identifier},
		{" SELECT ", Identifier},
		{`"SELECT"`, Identifier},
	}

	for _, tt := range tests {
		if got := LookupKeyword(tt.lexeme); got != tt.want {
			t.Errorf("LookupKeyword(%q) = %v, want %v", tt.lexeme, got, tt.want)
		}
	}
}
