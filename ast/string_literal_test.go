package ast_test

import (
	"testing"
	"unicode/utf8"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestStringLiteral(t *testing.T) {
	for _, tt := range []struct {
		name   string
		lexeme string
		value  string
	}{
		{name: "empty string", lexeme: "''"},
		{name: "Unicode and doubled quote", lexeme: "'café''s'", value: "café's"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			start := token.Position{Offset: 7, Line: 1, Column: 8}
			span := token.Span{
				Start: start,
				End: token.Position{
					Offset: start.Offset + len(tt.lexeme),
					Line:   start.Line,
					Column: start.Column + utf8.RuneCountInString(tt.lexeme),
				},
			}
			var expr ast.Expression = &ast.StringLiteral{
				BaseNode: ast.BaseNode{SourceSpan: span},
				Value:    tt.value,
			}
			if got := expr.Span(); got != span {
				t.Errorf("Span() = %+v, want %+v", got, span)
			}
		})
	}
}
