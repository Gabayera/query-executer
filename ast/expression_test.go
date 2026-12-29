package ast

import (
	"testing"

	"example.com/query-executer/token"
)

type testExpression struct{ BaseNode }

func (testExpression) expressionNode() {}

func TestExpressionSpan(t *testing.T) {
	want := token.Span{
		Start: token.Position{Offset: 7, Line: 1, Column: 8},
		End:   token.Position{Offset: 10, Line: 1, Column: 11},
	}
	var expr Expression = testExpression{BaseNode: BaseNode{SourceSpan: want}}
	var node Node = expr
	if got := node.Span(); got != want {
		t.Errorf("Span() = %+v, want %+v", got, want)
	}
}

func TestExpressionRequiresMarker(t *testing.T) {
	for _, node := range []Node{BaseNode{}, testStatement{}} {
		if _, ok := node.(Expression); ok {
			t.Errorf("%T satisfies Expression without an expressionNode method", node)
		}
	}
}
