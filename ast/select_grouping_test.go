package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestSelectGrouping(t *testing.T) {
	const sql = "SELECT x, y FROM t GROUP BY x, y HAVING TRUE"
	node := func(start, end int) ast.BaseNode {
		return ast.BaseNode{SourceSpan: token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}}
	}
	identifier := func(name string, offset int) ast.Identifier {
		return ast.Identifier{BaseNode: node(offset, offset+len(name)), Name: name}
	}
	column := func(name string, offset int) *ast.ColumnReference {
		id := identifier(name, offset)
		return &ast.ColumnReference{BaseNode: id.BaseNode, Parts: []ast.Identifier{id}}
	}
	x, y := column("x", 7), column("y", 10)
	table := identifier("t", 17)
	stmt := ast.SelectStatement{
		BaseNode: node(0, len(sql)),
		Items: []ast.SelectItem{
			{BaseNode: x.BaseNode, Expr: x},
			{BaseNode: y.BaseNode, Expr: y},
		},
		From: []ast.TableExpression{
			&ast.TableReference{BaseNode: table.BaseNode, Parts: []ast.Identifier{table}},
		},
		GroupBy: []ast.Expression{column("x", 28), column("y", 31)},
		Having:  &ast.BooleanLiteral{BaseNode: node(40, 44), Value: true},
	}
	for i, want := range []token.Span{node(28, 29).Span(), node(31, 32).Span()} {
		if got := stmt.GroupBy[i].Span(); got != want {
			t.Errorf("GROUP BY item %d span = %+v, want %+v", i+1, got, want)
		}
	}
	if got, want := stmt.Having.Span(), node(40, 44).Span(); got != want {
		t.Errorf("HAVING expression span = %+v, want %+v", got, want)
	}
}
