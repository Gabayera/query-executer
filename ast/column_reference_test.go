package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestColumnReference(t *testing.T) {
	start := token.Position{Offset: 7, Line: 1, Column: 8}
	idSpan := token.Span{Start: start, End: token.Position{Offset: 9, Line: 1, Column: 10}}
	qualifierSpan := token.Span{Start: start, End: token.Position{Offset: 8, Line: 1, Column: 9}}
	quotedSpan := token.Span{
		Start: token.Position{Offset: 9, Line: 1, Column: 10},
		End:   token.Position{Offset: 14, Line: 1, Column: 13},
	}
	for _, tt := range []struct {
		name  string
		parts []ast.Identifier
		span  token.Span
	}{
		{
			name:  "unqualified id",
			parts: []ast.Identifier{{BaseNode: ast.BaseNode{SourceSpan: idSpan}, Name: "id"}},
			span:  idSpan,
		},
		{
			name: `qualified t."名"`,
			parts: []ast.Identifier{
				{BaseNode: ast.BaseNode{SourceSpan: qualifierSpan}, Name: "t"},
				{BaseNode: ast.BaseNode{SourceSpan: quotedSpan}, Name: "名", Quoted: true},
			},
			span: token.Span{Start: start, End: quotedSpan.End},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var expr ast.Expression = &ast.ColumnReference{
				BaseNode: ast.BaseNode{SourceSpan: tt.span},
				Parts:    tt.parts,
			}
			if got := expr.Span(); got != tt.span {
				t.Errorf("Span() = %+v, want %+v", got, tt.span)
			}
		})
	}
}
