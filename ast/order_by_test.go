package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestSortDirection(t *testing.T) {
	var zero ast.SortDirection
	if zero != ast.SortDefault {
		t.Errorf("zero value = %v, want SortDefault", zero)
	}
	if ast.SortAscending == ast.SortDescending || ast.SortAscending == zero || ast.SortDescending == zero {
		t.Error("default, ascending, and descending must have distinct directions")
	}
}

func TestSelectOrderBy(t *testing.T) {
	// This represents SELECT x, y, z ORDER BY x, y ASC, z DESC.
	node := func(start, end int) ast.BaseNode {
		return ast.BaseNode{SourceSpan: token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}}
	}
	column := func(name string, offset int) *ast.ColumnReference {
		base := node(offset, offset+1)
		return &ast.ColumnReference{
			BaseNode: base,
			Parts:    []ast.Identifier{{BaseNode: base, Name: name}},
		}
	}
	stmt := ast.SelectStatement{
		BaseNode: node(0, 40),
		Items: []ast.SelectItem{
			{BaseNode: node(7, 8), Expr: column("x", 7)},
			{BaseNode: node(10, 11), Expr: column("y", 10)},
			{BaseNode: node(13, 14), Expr: column("z", 13)},
		},
		OrderBy: []ast.OrderByItem{
			{BaseNode: node(24, 25), Expr: column("x", 24)},
			{BaseNode: node(27, 32), Expr: column("y", 27), Direction: ast.SortAscending},
			{BaseNode: node(34, 40), Expr: column("z", 34), Direction: ast.SortDescending},
		},
	}
	wantSpans := []token.Span{node(24, 25).Span(), node(27, 32).Span(), node(34, 40).Span()}
	for i, item := range stmt.OrderBy {
		var orderNode ast.Node = item
		if got := orderNode.Span(); got != wantSpans[i] {
			t.Errorf("ORDER BY item %d span = %+v, want %+v", i+1, got, wantSpans[i])
		}
	}
}
