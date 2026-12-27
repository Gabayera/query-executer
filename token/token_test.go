package token_test

import (
	"testing"

	"example.com/query-executer/token"
)

func TestTokenSourceData(t *testing.T) {
	tests := []struct {
		name   string
		source string
		token  token.Token
	}{
		{
			name:   "mixed case keyword",
			source: " sElEcT",
			token: token.Token{
				Type:   token.Select,
				Lexeme: "sElEcT",
				Span: token.Span{
					Start: token.Position{Offset: 1, Line: 1, Column: 2},
					End:   token.Position{Offset: 7, Line: 1, Column: 8},
				},
			},
		},
		{
			name:   "quoted Unicode identifier",
			source: "x\n \"é\"",
			token: token.Token{
				Type:   token.QuotedIdentifier,
				Lexeme: `"é"`,
				Span: token.Span{
					Start: token.Position{Offset: 3, Line: 2, Column: 2},
					End:   token.Position{Offset: 7, Line: 2, Column: 5},
				},
			},
		},
		{
			name:   "escaped string literal",
			source: "'it''s'",
			token: token.Token{
				Type:   token.String,
				Lexeme: "'it''s'",
				Span: token.Span{
					Start: token.StartPosition(),
					End:   token.Position{Offset: 7, Line: 1, Column: 8},
				},
			},
		},
		{
			name:   "end of input",
			source: "é",
			token: token.Token{
				Type:   token.EOF,
				Lexeme: "",
				Span: token.Span{
					Start: token.Position{Offset: 2, Line: 1, Column: 2},
					End:   token.Position{Offset: 2, Line: 1, Column: 2},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Check the public field types used by downstream packages.
			var _ *token.Type = &tt.token.Type
			var _ *string = &tt.token.Lexeme
			var _ *token.Span = &tt.token.Span

			span := tt.token.Span
			if !span.IsValid() || span.End.Offset > len(tt.source) {
				t.Fatalf("invalid source span %+v for %q", span, tt.source)
			}
			if want := tt.source[span.Start.Offset:span.End.Offset]; tt.token.Lexeme != want {
				t.Errorf("Lexeme = %q, want %q", tt.token.Lexeme, want)
			}
		})
	}
}

func TestTokenZeroValue(t *testing.T) {
	var tok token.Token
	if tok.Type != token.Illegal || tok.Lexeme != "" || tok.Span.IsValid() {
		t.Errorf("zero Token = %+v, want Illegal with an empty lexeme and unset span", tok)
	}
}
