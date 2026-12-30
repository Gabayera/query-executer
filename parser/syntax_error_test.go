package parser

import (
	"slices"
	"testing"

	"example.com/query-executer/diagnostic"
	"example.com/query-executer/token"
)

func TestSyntaxError(t *testing.T) {
	unexpected := token.Token{
		Type:   token.RightParen,
		Lexeme: ")",
		Span: token.Span{
			Start: token.Position{Offset: 8, Line: 2, Column: 1},
			End:   token.Position{Offset: 9, Line: 2, Column: 2},
		},
	}
	const message = "missing expression"
	expected := []token.Type{token.Identifier, token.Number}
	var got *diagnostic.Error = syntaxError(unexpected, message, expected...)
	expected[0] = token.EOF

	if got == nil {
		t.Fatal("syntaxError() returned nil")
	}
	if got.Category != diagnostic.Syntax || got.Message != message || got.Span != unexpected.Span {
		t.Errorf("diagnostic = (%v, %q, %+v), want (%v, %q, %+v)",
			got.Category, got.Message, got.Span, diagnostic.Syntax, message, unexpected.Span)
	}
	if got.Unexpected == nil || *got.Unexpected != unexpected {
		t.Errorf("unexpected token = %+v, want %+v", got.Unexpected, unexpected)
	}
	if want := []token.Type{token.Identifier, token.Number}; !slices.Equal(got.Expected, want) {
		t.Errorf("expected kinds = %v, want %v", got.Expected, want)
	}
}
