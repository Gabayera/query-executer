package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestNullLiteral(t *testing.T) {
	span := token.Span{
		Start: token.Position{Offset: 7, Line: 1, Column: 8},
		End:   token.Position{Offset: 11, Line: 1, Column: 12},
	}
	var expr ast.Expression = &ast.NullLiteral{BaseNode: ast.BaseNode{SourceSpan: span}}
	if got := expr.Span(); got != span {
		t.Errorf("Span() = %+v, want %+v", got, span)
	}
}
