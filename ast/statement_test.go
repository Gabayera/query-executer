package ast

import (
	"testing"

	"example.com/query-executer/token"
)

type testStatement struct{ BaseNode }

func (testStatement) statementNode() {}

func TestStatementSpan(t *testing.T) {
	want := token.Span{
		Start: token.StartPosition(),
		End:   token.Position{Offset: 8, Line: 1, Column: 9},
	}
	var stmt Statement = testStatement{BaseNode: BaseNode{SourceSpan: want}}
	var node Node = stmt
	if got := node.Span(); got != want {
		t.Errorf("Span() = %+v, want %+v", got, want)
	}
}

func TestStatementRequiresMarker(t *testing.T) {
	var node Node = BaseNode{}
	if _, ok := node.(Statement); ok {
		t.Error("BaseNode satisfies Statement without a statementNode method")
	}
}
