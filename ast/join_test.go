package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

func TestJoinKind(t *testing.T) {
	var zero ast.JoinKind
	if zero != ast.JoinInvalid {
		t.Errorf("zero value = %v, want JoinInvalid", zero)
	}
	seen := map[ast.JoinKind]bool{zero: true}
	for _, kind := range []ast.JoinKind{ast.JoinInner, ast.JoinLeft, ast.JoinRight, ast.JoinFull, ast.JoinCross} {
		if seen[kind] {
			t.Errorf("join kind %v is reused", kind)
		}
		seen[kind] = true
	}
}

func TestJoin(t *testing.T) {
	// Offsets are relative to the start of SELECT * FROM <join>.
	node := func(start, end int) ast.BaseNode {
		return ast.BaseNode{SourceSpan: token.Span{
			Start: token.Position{Offset: start, Line: 1, Column: start + 1},
			End:   token.Position{Offset: end, Line: 1, Column: end + 1},
		}}
	}
	table := func(name string, start int) *ast.TableReference {
		base := node(start, start+len(name))
		return &ast.TableReference{
			BaseNode: base,
			Parts:    []ast.Identifier{{BaseNode: base, Name: name}},
		}
	}
	const start = len("SELECT * FROM ")
	for _, tt := range []struct {
		sql        string
		kind       ast.JoinKind
		rightStart int
		on         ast.Expression
		using      []ast.Identifier
	}{
		{
			sql:        "a LEFT JOIN b ON TRUE",
			kind:       ast.JoinLeft,
			rightStart: start + len("a LEFT JOIN "),
			on:         &ast.BooleanLiteral{BaseNode: node(31, 35), Value: true},
		},
		{
			sql:        "a JOIN b USING (id)",
			kind:       ast.JoinInner,
			rightStart: start + len("a JOIN "),
			using:      []ast.Identifier{{BaseNode: node(30, 32), Name: "id"}},
		},
		{
			sql:        "a CROSS JOIN b",
			kind:       ast.JoinCross,
			rightStart: start + len("a CROSS JOIN "),
		},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			base := node(start, start+len(tt.sql))
			var join ast.TableExpression = &ast.Join{
				BaseNode: base,
				Kind:     tt.kind,
				Left:     table("a", start),
				Right:    table("b", tt.rightStart),
				On:       tt.on,
				Using:    tt.using,
			}
			if got := join.Span(); got != base.Span() {
				t.Errorf("Span() = %+v, want %+v", got, base.Span())
			}
		})
	}
}
