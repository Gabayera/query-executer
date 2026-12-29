package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestNumberLiteral(t *testing.T) {
	for _, tt := range []struct {
		name string
		text string
	}{
		{name: "integer beyond exact float64 precision", text: "9007199254740993"},
		{name: "fraction without a leading digit", text: ".500"},
		{name: "scientific notation", text: "1.20E+03"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			span := token.Span{
				Start: token.Position{Offset: 7, Line: 1, Column: 8},
				End:   token.Position{Offset: 7 + len(tt.text), Line: 1, Column: 8 + len(tt.text)},
			}
			var expr ast.Expression = &ast.NumberLiteral{
				BaseNode: ast.BaseNode{SourceSpan: span},
				Text:     tt.text,
			}
			if got := expr.Span(); got != span {
				t.Errorf("Span() = %+v, want %+v", got, span)
			}
		})
	}
}
