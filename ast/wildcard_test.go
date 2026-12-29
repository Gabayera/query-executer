package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestWildcard(t *testing.T) {
	start := token.Position{Offset: 7, Line: 1, Column: 8}
	for _, tt := range []struct {
		name      string
		qualifier []ast.Identifier
		end       token.Position
	}{
		{name: "*", end: token.Position{Offset: 8, Line: 1, Column: 9}},
		{
			name: `"t".*`,
			qualifier: []ast.Identifier{{
				BaseNode: ast.BaseNode{SourceSpan: token.Span{
					Start: start,
					End:   token.Position{Offset: 10, Line: 1, Column: 11},
				}},
				Name:   "t",
				Quoted: true,
			}},
			end: token.Position{Offset: 12, Line: 1, Column: 13},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			span := token.Span{Start: start, End: tt.end}
			var expr ast.Expression = &ast.Wildcard{
				BaseNode:  ast.BaseNode{SourceSpan: span},
				Qualifier: tt.qualifier,
			}
			if got := expr.Span(); got != span {
				t.Errorf("Span() = %+v, want %+v", got, span)
			}
		})
	}
}
