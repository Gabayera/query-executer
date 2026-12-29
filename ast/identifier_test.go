package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestIdentifier(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		quoted bool
		end    token.Position
	}{
		{
			name:  "unquoted mixed case",
			value: "MiXeD",
			end:   token.Position{Offset: 12, Line: 1, Column: 13},
		},
		{
			name:   "quoted Unicode with a decoded quote",
			value:  `a"β`,
			quoted: true,
			end:    token.Position{Offset: 14, Line: 1, Column: 14},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := token.Span{
				Start: token.Position{Offset: 7, Line: 1, Column: 8},
				End:   tt.end,
			}
			identifier := ast.Identifier{
				BaseNode: ast.BaseNode{SourceSpan: want},
				Name:     tt.value,
				Quoted:   tt.quoted,
			}
			var node ast.Node = identifier
			if got := node.Span(); got != want {
				t.Errorf("Span() = %+v, want %+v", got, want)
			}
		})
	}
}
