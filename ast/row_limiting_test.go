package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestSelectRowLimiting(t *testing.T) {
	node := func(start, end int) ast.BaseNode {
		return ast.BaseNode{SourceSpan: token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}}
	}
	const offsetStart = len("SELECT 1 ")
	const offsetEnd = offsetStart + len("OFFSET 0 ROWS")
	const fetchStart = offsetEnd + 1
	const fetchCountStart = fetchStart + len("FETCH FIRST ")
	for _, tt := range []struct {
		fetchSQL string
		count    *ast.NumberLiteral
	}{
		{fetchSQL: "FETCH FIRST ROW ONLY"},
		{
			fetchSQL: "FETCH FIRST 10 ROWS ONLY",
			count: &ast.NumberLiteral{
				BaseNode: node(fetchCountStart, fetchCountStart+2),
				Text:     "10",
			},
		},
	} {
		t.Run(tt.fetchSQL, func(t *testing.T) {
			end := fetchStart + len(tt.fetchSQL)
			stmt := ast.SelectStatement{
				BaseNode: node(0, end),
				Items: []ast.SelectItem{{
					BaseNode: node(7, 8),
					Expr:     &ast.NumberLiteral{BaseNode: node(7, 8), Text: "1"},
				}},
				Offset: &ast.OffsetClause{
					BaseNode: node(offsetStart, offsetEnd),
					Count:    &ast.NumberLiteral{BaseNode: node(offsetStart+7, offsetStart+8), Text: "0"},
				},
				FetchFirst: &ast.FetchFirstClause{BaseNode: node(fetchStart, end), Count: tt.count},
			}
			if got, want := stmt.Offset.Span(), node(offsetStart, offsetEnd).Span(); got != want {
				t.Errorf("OFFSET span = %+v, want %+v", got, want)
			}
			if got, want := stmt.FetchFirst.Span(), node(fetchStart, end).Span(); got != want {
				t.Errorf("FETCH FIRST span = %+v, want %+v", got, want)
			}
		})
	}
}
