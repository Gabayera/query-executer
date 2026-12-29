package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestBaseNodeSpan(t *testing.T) {
	tests := []struct {
		name string
		span token.Span
	}{
		{
			name: "multibyte range across lines",
			span: token.Span{
				Start: token.Position{Offset: 4, Line: 1, Column: 4},
				End:   token.Position{Offset: 9, Line: 2, Column: 2},
			},
		},
		{
			name: "zero-width range at input start",
			span: token.Span{Start: token.StartPosition(), End: token.StartPosition()},
		},
		{name: "unset range"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := ast.BaseNode{SourceSpan: tt.span}
			if got := node.Span(); got != tt.span {
				t.Errorf("Span() = %+v, want %+v", got, tt.span)
			}
		})
	}
}

func TestEmbeddedBaseNodePromotesSpan(t *testing.T) {
	type exampleNode struct{ ast.BaseNode }

	want := token.Span{
		Start: token.StartPosition(),
		End:   token.Position{Offset: 2, Line: 1, Column: 2},
	}
	var node interface{ Span() token.Span } = exampleNode{
		BaseNode: ast.BaseNode{SourceSpan: want},
	}
	if got := node.Span(); got != want {
		t.Errorf("embedded Span() = %+v, want %+v", got, want)
	}
}

type spanOnlyNode struct{ span token.Span }

func (n spanOnlyNode) Span() token.Span { return n.span }

func TestNodeSpan(t *testing.T) {
	want := token.Span{
		Start: token.StartPosition(),
		End:   token.Position{Offset: 3, Line: 1, Column: 4},
	}
	nodes := []ast.Node{
		ast.BaseNode{SourceSpan: want},
		spanOnlyNode{span: want},
	}

	for _, node := range nodes {
		if got := node.Span(); got != want {
			t.Errorf("%T.Span() = %+v, want %+v", node, got, want)
		}
	}
}
