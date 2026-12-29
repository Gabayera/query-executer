package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestBetweenPredicate(t *testing.T) {
	span := func(start, end int) token.Span {
		return token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}
	}
	x := ast.BaseNode{SourceSpan: span(7, 8)}
	for _, tt := range []struct {
		sql         string
		lowerOffset int
		negated     bool
	}{
		{sql: "x BETWEEN 1 AND 10", lowerOffset: 17},
		{sql: "x NOT BETWEEN 1 AND 10", lowerOffset: 21, negated: true},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			end := 7 + len(tt.sql)
			want := span(7, end)
			var expr ast.Expression = &ast.BetweenPredicate{
				BaseNode: ast.BaseNode{SourceSpan: want},
				Operand: &ast.ColumnReference{
					BaseNode: x,
					Parts:    []ast.Identifier{{BaseNode: x, Name: "x"}},
				},
				Lower: &ast.NumberLiteral{
					BaseNode: ast.BaseNode{SourceSpan: span(tt.lowerOffset, tt.lowerOffset+1)},
					Text:     "1",
				},
				Upper: &ast.NumberLiteral{
					BaseNode: ast.BaseNode{SourceSpan: span(end-2, end)},
					Text:     "10",
				},
				Negated: tt.negated,
			}
			if got := expr.Span(); got != want {
				t.Errorf("Span() = %+v, want %+v", got, want)
			}
		})
	}
}
