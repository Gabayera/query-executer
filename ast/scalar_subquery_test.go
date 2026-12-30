package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestScalarSubquery(t *testing.T) {
	// This represents the item in SELECT (SELECT 1).
	node := func(start, end int) ast.BaseNode {
		return ast.BaseNode{SourceSpan: token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}}
	}
	literal := &ast.NumberLiteral{BaseNode: node(15, 16), Text: "1"}
	subquery := &ast.ScalarSubquery{
		BaseNode: node(7, 17),
		Query: &ast.SelectStatement{
			BaseNode: node(8, 16),
			Items:    []ast.SelectItem{{BaseNode: literal.BaseNode, Expr: literal}},
		},
	}
	var expr ast.Expression = subquery
	if got, want := expr.Span(), node(7, 17).Span(); got != want {
		t.Errorf("scalar subquery span = %+v, want %+v", got, want)
	}
	if got, want := subquery.Query.Span(), node(8, 16).Span(); got != want {
		t.Errorf("inner query span = %+v, want %+v", got, want)
	}
}
