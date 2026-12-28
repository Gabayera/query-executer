package lexer

import (
	"testing"

	"example.com/query-executer/token"
)

func TestNextTokenUnquotedIdentifier(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		lexeme     string
		start, end token.Position
		next       token.Type
	}{
		{
			name:   "mixed case with digits and underscore",
			input:  "  Item_42,",
			lexeme: "Item_42",
			start:  token.Position{Offset: 2, Line: 1, Column: 3},
			end:    token.Position{Offset: 9, Line: 1, Column: 10},
			next:   token.Comma,
		},
		{
			name:   "leading underscore",
			input:  "_a.",
			lexeme: "_a",
			start:  token.Position{Offset: 0, Line: 1, Column: 1},
			end:    token.Position{Offset: 2, Line: 1, Column: 3},
			next:   token.Dot,
		},
		{
			name:   "Unicode letter after a newline",
			input:  "\nβ2",
			lexeme: "β2",
			start:  token.Position{Offset: 1, Line: 2, Column: 1},
			end:    token.Position{Offset: 4, Line: 2, Column: 3},
			next:   token.EOF,
		},
		{
			name:   "combining mark and Unicode digit",
			input:  "e\u0301٢)",
			lexeme: "e\u0301٢",
			start:  token.Position{Offset: 0, Line: 1, Column: 1},
			end:    token.Position{Offset: 5, Line: 1, Column: 4},
			next:   token.RightParen,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			want := token.Token{
				Type:   token.Identifier,
				Lexeme: tt.lexeme,
				Span:   token.Span{Start: tt.start, End: tt.end},
			}
			if got, err := l.NextToken(); err != nil || got != want {
				t.Fatalf("NextToken() = (%+v, %v), want (%+v, nil)", got, err, want)
			}
			if got, err := l.NextToken(); err != nil || got.Type != tt.next {
				t.Errorf("following NextToken() = (%+v, %v), want kind %v", got, err, tt.next)
			}
		})
	}
}
