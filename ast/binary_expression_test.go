package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestBinaryExpression(t *testing.T) {
	// This represents 5 - -2 in SELECT 5 - -2.
	leftSpan := token.Span{
		Start: token.Position{Offset: 7, Line: 1, Column: 8},
		End:   token.Position{Offset: 8, Line: 1, Column: 9},
	}
	rightSpan := token.Span{
		Start: token.Position{Offset: 11, Line: 1, Column: 12},
		End:   token.Position{Offset: 13, Line: 1, Column: 14},
	}
	left := &ast.NumberLiteral{BaseNode: ast.BaseNode{SourceSpan: leftSpan}, Text: "5"}
	right := &ast.UnaryExpression{
		BaseNode: ast.BaseNode{SourceSpan: rightSpan},
		Operator: ast.UnaryMinus,
		Operand: &ast.NumberLiteral{
			BaseNode: ast.BaseNode{SourceSpan: token.Span{
				Start: token.Position{Offset: 12, Line: 1, Column: 13},
				End:   rightSpan.End,
			}},
			Text: "2",
		},
	}
	span := token.Span{Start: leftSpan.Start, End: rightSpan.End}
	var expr ast.Expression = &ast.BinaryExpression{
		BaseNode: ast.BaseNode{SourceSpan: span},
		Operator: ast.BinarySubtract,
		Left:     left,
		Right:    right,
	}
	if got := expr.Span(); got != span {
		t.Errorf("Span() = %+v, want %+v", got, span)
	}
}
