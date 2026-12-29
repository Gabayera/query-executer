package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestFunctionCall(t *testing.T) {
	// These calls appear after SELECT in single-line ASCII input.
	span := func(start, end int) token.Span {
		return token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}
	}
	for _, tt := range []struct {
		name string
		sql  string
		args []ast.Expression
	}{
		{name: "f", sql: "f()"},
		{
			name: "COALESCE",
			sql:  "COALESCE(NULL, 1)",
			args: []ast.Expression{
				&ast.NullLiteral{BaseNode: ast.BaseNode{SourceSpan: span(16, 20)}},
				&ast.NumberLiteral{BaseNode: ast.BaseNode{SourceSpan: span(22, 23)}, Text: "1"},
			},
		},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			want := span(7, 7+len(tt.sql))
			var expr ast.Expression = &ast.FunctionCall{
				BaseNode: ast.BaseNode{SourceSpan: want},
				Name: ast.Identifier{
					BaseNode: ast.BaseNode{SourceSpan: span(7, 7+len(tt.name))},
					Name:     tt.name,
				},
				Args: tt.args,
			}
			if got := expr.Span(); got != want {
				t.Errorf("Span() = %+v, want %+v", got, want)
			}
		})
	}
}
