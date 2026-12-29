package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestSelectItem(t *testing.T) {
	// Each item starts after SELECT in single-line ASCII input.
	span := func(start, end int) token.Span {
		return token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}
	}
	id := ast.Identifier{BaseNode: ast.BaseNode{SourceSpan: span(7, 9)}, Name: "id"}
	column := &ast.ColumnReference{BaseNode: id.BaseNode, Parts: []ast.Identifier{id}}
	for _, tt := range []struct {
		sql   string
		expr  ast.Expression
		alias *ast.Identifier
	}{
		{sql: "id", expr: column},
		{
			sql:  `id AS "Key"`,
			expr: column,
			alias: &ast.Identifier{
				BaseNode: ast.BaseNode{SourceSpan: span(13, 18)},
				Name:     "Key",
				Quoted:   true,
			},
		},
		{sql: "*", expr: &ast.Wildcard{BaseNode: ast.BaseNode{SourceSpan: span(7, 8)}}},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			want := span(7, 7+len(tt.sql))
			var item ast.Node = ast.SelectItem{
				BaseNode: ast.BaseNode{SourceSpan: want},
				Expr:     tt.expr,
				Alias:    tt.alias,
			}
			if got := item.Span(); got != want {
				t.Errorf("Span() = %+v, want %+v", got, want)
			}
		})
	}
}
