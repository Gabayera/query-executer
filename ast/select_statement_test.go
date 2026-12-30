package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestSelectStatement(t *testing.T) {
	node := func(start, end int) ast.BaseNode {
		return ast.BaseNode{SourceSpan: token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}}
	}
	id := ast.Identifier{BaseNode: node(16, 18), Name: "id"}
	users := ast.Identifier{BaseNode: node(24, 29), Name: "users"}
	for _, tt := range []struct {
		sql  string
		stmt ast.SelectStatement
	}{
		{
			sql: "SELECT 1",
			stmt: ast.SelectStatement{
				BaseNode: node(0, 8),
				Items: []ast.SelectItem{{
					BaseNode: node(7, 8),
					Expr:     &ast.NumberLiteral{BaseNode: node(7, 8), Text: "1"},
				}},
			},
		},
		{
			sql: "SELECT DISTINCT id FROM users WHERE TRUE",
			stmt: ast.SelectStatement{
				BaseNode: node(0, 40),
				Distinct: true,
				Items: []ast.SelectItem{{
					BaseNode: id.BaseNode,
					Expr:     &ast.ColumnReference{BaseNode: id.BaseNode, Parts: []ast.Identifier{id}},
				}},
				From: []ast.TableExpression{
					&ast.TableReference{BaseNode: users.BaseNode, Parts: []ast.Identifier{users}},
				},
				Where: &ast.BooleanLiteral{BaseNode: node(36, 40), Value: true},
			},
		},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			var stmt ast.Statement = &tt.stmt
			want := node(0, len(tt.sql)).Span()
			if got := stmt.Span(); got != want {
				t.Errorf("Span() = %+v, want %+v", got, want)
			}
		})
	}
}
