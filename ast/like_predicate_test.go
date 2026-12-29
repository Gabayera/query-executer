package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestLikePredicate(t *testing.T) {
	span := func(start, end int) token.Span {
		return token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}
	}
	x := ast.BaseNode{SourceSpan: span(7, 8)}
	const patternToken = "'a%'"
	for _, tt := range []struct {
		sql     string
		negated bool
	}{
		{sql: "x LIKE " + patternToken},
		{sql: "x NOT LIKE " + patternToken, negated: true},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			end := 7 + len(tt.sql)
			want := span(7, end)
			var expr ast.Expression = &ast.LikePredicate{
				BaseNode: ast.BaseNode{SourceSpan: want},
				Operand: &ast.ColumnReference{
					BaseNode: x,
					Parts:    []ast.Identifier{{BaseNode: x, Name: "x"}},
				},
				Pattern: &ast.StringLiteral{
					BaseNode: ast.BaseNode{SourceSpan: span(end-len(patternToken), end)},
					Value:    "a%",
				},
				Negated: tt.negated,
			}
			if got := expr.Span(); got != want {
				t.Errorf("Span() = %+v, want %+v", got, want)
			}
		})
	}
}
