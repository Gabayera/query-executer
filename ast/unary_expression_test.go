package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestUnaryExpression(t *testing.T) {
	start := token.Position{Offset: 7, Line: 1, Column: 8}
	for _, tt := range []struct {
		name     string
		operator ast.UnaryOperator
		operand  ast.Expression
	}{
		{
			name:     "negative number",
			operator: ast.UnaryMinus,
			operand: &ast.NumberLiteral{
				BaseNode: ast.BaseNode{SourceSpan: token.Span{
					Start: token.Position{Offset: 8, Line: 1, Column: 9},
					End:   token.Position{Offset: 9, Line: 1, Column: 10},
				}},
				Text: "1",
			},
		},
		{
			name:     "logical negation",
			operator: ast.UnaryNot,
			operand: &ast.BooleanLiteral{
				BaseNode: ast.BaseNode{SourceSpan: token.Span{
					Start: token.Position{Offset: 11, Line: 1, Column: 12},
					End:   token.Position{Offset: 16, Line: 1, Column: 17},
				}},
				Value: false,
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			span := token.Span{Start: start, End: tt.operand.Span().End}
			var expr ast.Expression = &ast.UnaryExpression{
				BaseNode: ast.BaseNode{SourceSpan: span},
				Operator: tt.operator,
				Operand:  tt.operand,
			}
			if got := expr.Span(); got != span {
				t.Errorf("Span() = %+v, want %+v", got, span)
			}
		})
	}
}
