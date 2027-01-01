package parser

import (
	"errors"
	"reflect"
	"testing"

	"example.com/query-executer/ast"
	"example.com/query-executer/diagnostic"
	"example.com/query-executer/lexer"
	"example.com/query-executer/token"
)

func TestParseExpressionColumnReference(t *testing.T) {
	at := func(offset, column int) token.Position {
		return token.Position{Offset: offset, Line: 1, Column: column}
	}
	identifier := func(name string, quoted bool, start, end token.Position) ast.Identifier {
		return ast.Identifier{
			BaseNode: ast.BaseNode{SourceSpan: token.Span{Start: start, End: end}},
			Name:     name,
			Quoted:   quoted,
		}
	}
	column := func(parts ...ast.Identifier) *ast.ColumnReference {
		return &ast.ColumnReference{
			BaseNode: ast.BaseNode{SourceSpan: token.Span{Start: parts[0].Span().Start, End: parts[len(parts)-1].Span().End}},
			Parts:    parts,
		}
	}

	for _, tt := range []struct {
		sql  string
		want ast.Expression
		next token.Type
	}{
		{"ItemID", column(identifier("ItemID", false, at(0, 1), at(6, 7))), token.EOF},
		{`S."名"."a""b",`, column(
			identifier("S", false, at(0, 1), at(1, 2)),
			identifier("名", true, at(2, 3), at(7, 6)),
			identifier(`a"b`, true, at(8, 7), at(14, 13)),
		), token.Comma},
		{`"FROM" . "a.b")`, column(
			identifier("FROM", true, at(0, 1), at(6, 7)),
			identifier("a.b", true, at(9, 10), at(14, 15)),
		), token.RightParen},
		{"t.x + 2", &ast.BinaryExpression{
			BaseNode: ast.BaseNode{SourceSpan: token.Span{Start: at(0, 1), End: at(7, 8)}},
			Operator: ast.BinaryAdd,
			Left: column(identifier("t", false, at(0, 1), at(1, 2)),
				identifier("x", false, at(2, 3), at(3, 4))),
			Right: &ast.NumberLiteral{
				BaseNode: ast.BaseNode{SourceSpan: token.Span{Start: at(6, 7), End: at(7, 8)}},
				Text:     "2",
			},
		}, token.EOF},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			p := New(lexer.New(tt.sql))
			got, err := p.parseExpression(0)
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("parseExpression(0) = (%#v, %v), want %#v", got, err, tt.want)
			}
			if next, err := p.peek(0); err != nil || next.Type != tt.next {
				t.Errorf("peek(0) = (%+v, %v), want %v", next, err, tt.next)
			}
		})
	}
}

func TestParseExpressionColumnReferenceErrors(t *testing.T) {
	for _, tt := range []struct {
		sql        string
		unexpected token.Type
		start, end int
		lexical    bool
	}{
		{sql: "t.", unexpected: token.EOF, start: 2, end: 2},
		{sql: "t..col", unexpected: token.Dot, start: 2, end: 3},
		{sql: "t.FROM", unexpected: token.From, start: 2, end: 6},
		{sql: "t.\"oops", start: 2, end: 7, lexical: true},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			got, err := New(lexer.New(tt.sql)).parseExpression(0)
			var diag *diagnostic.Error
			if got != nil || !errors.As(err, &diag) || diag == nil {
				t.Fatalf("parseExpression(0) = (%#v, %v), want no expression and a diagnostic", got, err)
			}
			if diag.Span.Start.Offset != tt.start || diag.Span.End.Offset != tt.end {
				t.Errorf("diagnostic span = %+v, want offsets %d through %d", diag.Span, tt.start, tt.end)
			}
			if tt.lexical {
				if diag.Category != diagnostic.Lexical {
					t.Errorf("diagnostic category = %v, want lexical", diag.Category)
				}
				return
			}
			if diag.Category != diagnostic.Syntax || diag.Unexpected == nil || diag.Unexpected.Type != tt.unexpected {
				t.Errorf("diagnostic = %+v, want unexpected %v", diag, tt.unexpected)
			}
			want := []token.Type{token.Identifier, token.QuotedIdentifier}
			if !reflect.DeepEqual(diag.Expected, want) {
				t.Errorf("expected token kinds = %v, want %v", diag.Expected, want)
			}
		})
	}
}
