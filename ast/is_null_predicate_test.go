package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestIsNullPredicate(t *testing.T) {
	start := token.Position{Offset: 7, Line: 1, Column: 8}
	operandNode := ast.BaseNode{SourceSpan: token.Span{
		Start: start,
		End:   token.Position{Offset: 8, Line: 1, Column: 9},
	}}
	for _, tt := range []struct {
		sql     string
		negated bool
	}{
		{sql: "x IS NULL"},
		{sql: "x IS NOT NULL", negated: true},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			span := token.Span{
				Start: start,
				End: token.Position{
					Offset: start.Offset + len(tt.sql),
					Line:   start.Line,
					Column: start.Column + len(tt.sql),
				},
			}
			var expr ast.Expression = &ast.IsNullPredicate{
				BaseNode: ast.BaseNode{SourceSpan: span},
				Operand: &ast.ColumnReference{
					BaseNode: operandNode,
					Parts:    []ast.Identifier{{BaseNode: operandNode, Name: "x"}},
				},
				Negated: tt.negated,
			}
			if got := expr.Span(); got != span {
				t.Errorf("Span() = %+v, want %+v", got, span)
			}
		})
	}
}
