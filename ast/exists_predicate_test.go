package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestExistsPredicate(t *testing.T) {
	// This represents EXISTS (SELECT 1) in SELECT EXISTS (SELECT 1).
	node := func(start, end int) ast.BaseNode {
		return ast.BaseNode{SourceSpan: token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}}
	}
	literal := &ast.NumberLiteral{BaseNode: node(22, 23), Text: "1"}
	predicate := &ast.ExistsPredicate{
		BaseNode: node(7, 24),
		Query: &ast.SelectStatement{
			BaseNode: node(15, 23),
			Items:    []ast.SelectItem{{BaseNode: literal.BaseNode, Expr: literal}},
		},
	}
	var expr ast.Expression = predicate
	if got, want := expr.Span(), node(7, 24).Span(); got != want {
		t.Errorf("EXISTS predicate span = %+v, want %+v", got, want)
	}
	if got, want := predicate.Query.Span(), node(15, 23).Span(); got != want {
		t.Errorf("inner query span = %+v, want %+v", got, want)
	}
}
