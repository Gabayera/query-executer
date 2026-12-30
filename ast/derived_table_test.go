package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestDerivedTable(t *testing.T) {
	// This represents (SELECT 1) AS q in SELECT * FROM (SELECT 1) AS q.
	node := func(start, end int) ast.BaseNode {
		return ast.BaseNode{SourceSpan: token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}}
	}
	derived := &ast.DerivedTable{
		BaseNode: node(14, 29),
		Query: &ast.SelectStatement{
			BaseNode: node(15, 23),
			Items: []ast.SelectItem{{
				BaseNode: node(22, 23),
				Expr:     &ast.NumberLiteral{BaseNode: node(22, 23), Text: "1"},
			}},
		},
		Alias: &ast.Identifier{BaseNode: node(28, 29), Name: "q"},
	}
	var table ast.TableExpression = derived
	if got, want := table.Span(), node(14, 29).Span(); got != want {
		t.Errorf("derived table span = %+v, want %+v", got, want)
	}
	if got, want := derived.Query.Span(), node(15, 23).Span(); got != want {
		t.Errorf("inner query span = %+v, want %+v", got, want)
	}
}
