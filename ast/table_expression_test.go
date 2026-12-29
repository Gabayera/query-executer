package ast

import (
	"testing"

	"example.com/query-executer/token"
)

type testTableExpression struct{ BaseNode }

func (testTableExpression) tableExpressionNode() {}

func TestTableExpressionSpan(t *testing.T) {
	want := token.Span{
		Start: token.Position{Offset: 14, Line: 1, Column: 15},
		End:   token.Position{Offset: 20, Line: 1, Column: 21},
	}
	var table TableExpression = testTableExpression{BaseNode: BaseNode{SourceSpan: want}}
	var node Node = table
	if got := node.Span(); got != want {
		t.Errorf("Span() = %+v, want %+v", got, want)
	}
}

func TestTableExpressionRequiresMarker(t *testing.T) {
	for _, node := range []Node{BaseNode{}, testStatement{}, testExpression{}} {
		if _, ok := node.(TableExpression); ok {
			t.Errorf("%T satisfies TableExpression without a tableExpressionNode method", node)
		}
	}
}
