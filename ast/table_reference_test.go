package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestTableReference(t *testing.T) {
	// Each reference follows SELECT * FROM in single-line ASCII input.
	span := func(start, end int) token.Span {
		return token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}
	}
	for _, tt := range []struct {
		sql   string
		parts []ast.Identifier
		alias *ast.Identifier
	}{
		{
			sql:   "users",
			parts: []ast.Identifier{{BaseNode: ast.BaseNode{SourceSpan: span(14, 19)}, Name: "users"}},
		},
		{
			sql: `app."Users" AS u`,
			parts: []ast.Identifier{
				{BaseNode: ast.BaseNode{SourceSpan: span(14, 17)}, Name: "app"},
				{BaseNode: ast.BaseNode{SourceSpan: span(18, 25)}, Name: "Users", Quoted: true},
			},
			alias: &ast.Identifier{BaseNode: ast.BaseNode{SourceSpan: span(29, 30)}, Name: "u"},
		},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			want := span(14, 14+len(tt.sql))
			var table ast.TableExpression = &ast.TableReference{
				BaseNode: ast.BaseNode{SourceSpan: want},
				Parts:    tt.parts,
				Alias:    tt.alias,
			}
			if got := table.Span(); got != want {
				t.Errorf("Span() = %+v, want %+v", got, want)
			}
		})
	}
}
