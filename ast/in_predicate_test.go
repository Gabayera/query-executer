package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestInPredicate(t *testing.T) {
	span := func(start, end int) token.Span {
		return token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}
	}
	x := ast.BaseNode{SourceSpan: span(7, 8)}
	for _, tt := range []struct {
		sql     string
		negated bool
	}{
		{sql: "x IN (1, 2)"},
		{sql: "x NOT IN (1, 2)", negated: true},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			end := 7 + len(tt.sql)
			want := span(7, end)
			var expr ast.Expression = &ast.InPredicate{
				BaseNode: ast.BaseNode{SourceSpan: want},
				Operand: &ast.ColumnReference{
					BaseNode: x,
					Parts:    []ast.Identifier{{BaseNode: x, Name: "x"}},
				},
				Values: []ast.Expression{
					&ast.NumberLiteral{BaseNode: ast.BaseNode{SourceSpan: span(end-5, end-4)}, Text: "1"},
					&ast.NumberLiteral{BaseNode: ast.BaseNode{SourceSpan: span(end-2, end-1)}, Text: "2"},
				},
				Negated: tt.negated,
			}
			if got := expr.Span(); got != want {
				t.Errorf("Span() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestInPredicateSubquery(t *testing.T) {
	node := func(start, end int) ast.BaseNode {
		return ast.BaseNode{SourceSpan: token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}}
	}
	const start = len("SELECT ")
	x := node(start, start+1)
	for _, tt := range []struct {
		prefix  string
		negated bool
	}{
		{prefix: "x IN ("},
		{prefix: "x NOT IN (", negated: true},
	} {
		t.Run(tt.prefix+"SELECT 1)", func(t *testing.T) {
			queryStart := start + len(tt.prefix)
			queryEnd := queryStart + len("SELECT 1")
			literal := &ast.NumberLiteral{BaseNode: node(queryEnd-1, queryEnd), Text: "1"}
			predicate := &ast.InPredicate{
				BaseNode: node(start, queryEnd+1),
				Operand: &ast.ColumnReference{
					BaseNode: x,
					Parts:    []ast.Identifier{{BaseNode: x, Name: "x"}},
				},
				Query: &ast.SelectStatement{
					BaseNode: node(queryStart, queryEnd),
					Items:    []ast.SelectItem{{BaseNode: literal.BaseNode, Expr: literal}},
				},
				Negated: tt.negated,
			}
			if got, want := predicate.Span(), node(start, queryEnd+1).Span(); got != want {
				t.Errorf("IN predicate span = %+v, want %+v", got, want)
			}
			if got, want := predicate.Query.Span(), node(queryStart, queryEnd).Span(); got != want {
				t.Errorf("inner query span = %+v, want %+v", got, want)
			}
		})
	}
}
