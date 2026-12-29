package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestBooleanLiteral(t *testing.T) {
	for _, tt := range []struct {
		lexeme string
		value  bool
	}{
		{lexeme: "TRUE", value: true},
		{lexeme: "FALSE", value: false},
	} {
		t.Run(tt.lexeme, func(t *testing.T) {
			span := token.Span{
				Start: token.Position{Offset: 7, Line: 1, Column: 8},
				End:   token.Position{Offset: 7 + len(tt.lexeme), Line: 1, Column: 8 + len(tt.lexeme)},
			}
			var expr ast.Expression = &ast.BooleanLiteral{
				BaseNode: ast.BaseNode{SourceSpan: span},
				Value:    tt.value,
			}
			if got := expr.Span(); got != span {
				t.Errorf("Span() = %+v, want %+v", got, span)
			}
		})
	}
}
