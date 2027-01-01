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

func TestParseExpressionLiterals(t *testing.T) {
	node := func(start, end token.Position) ast.BaseNode {
		return ast.BaseNode{SourceSpan: token.Span{Start: start, End: end}}
	}
	at := func(offset, column int) token.Position {
		return token.Position{Offset: offset, Line: 1, Column: column}
	}

	for _, tt := range []struct {
		sql  string
		want ast.Expression
		next token.Type
	}{
		{"TrUe,", &ast.BooleanLiteral{BaseNode: node(at(0, 1), at(4, 5)), Value: true}, token.Comma},
		{"fAlSe", &ast.BooleanLiteral{BaseNode: node(at(0, 1), at(5, 6)), Value: false}, token.EOF},
		{"NuLl)", &ast.NullLiteral{BaseNode: node(at(0, 1), at(4, 5))}, token.RightParen},
		{"''", &ast.StringLiteral{BaseNode: node(at(0, 1), at(2, 3)), Value: ""}, token.EOF},
		{"''''''", &ast.StringLiteral{BaseNode: node(at(0, 1), at(6, 7)), Value: "''"}, token.EOF},
		{"'café''s';", &ast.StringLiteral{BaseNode: node(at(0, 1), at(10, 10)), Value: "café's"}, token.Semicolon},
		{"'a\\nb'", &ast.StringLiteral{BaseNode: node(at(0, 1), at(6, 7)), Value: "a\\nb"}, token.EOF},
		{"001.0E-2", &ast.NumberLiteral{BaseNode: node(at(0, 1), at(8, 9)), Text: "001.0E-2"}, token.EOF},
		{"NOT FALSE", &ast.UnaryExpression{
			BaseNode: node(at(0, 1), at(9, 10)),
			Operator: ast.UnaryNot,
			Operand:  &ast.BooleanLiteral{BaseNode: node(at(4, 5), at(9, 10)), Value: false},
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

func TestParseExpressionUnterminatedString(t *testing.T) {
	const sql = "NOT 'oops"
	_, err := lexer.New("'oops").NextToken()
	var lexical *diagnostic.Error
	if !errors.As(err, &lexical) || lexical.Category != diagnostic.Lexical {
		t.Fatalf("lexer returned %v, want a lexical diagnostic", err)
	}

	got, err := New(lexer.New(sql)).parseExpression(0)
	var diag *diagnostic.Error
	if got != nil || !errors.As(err, &diag) || diag == nil {
		t.Fatalf("parseExpression(0) = (%#v, %v), want a lexical diagnostic", got, err)
	}
	if diag.Category != diagnostic.Lexical || diag.Message != lexical.Message ||
		diag.Span.Start.Offset != 4 || diag.Span.End.Offset != len(sql) {
		t.Errorf("diagnostic = %#v, want lexer message %q and span from 4 to %d", diag, lexical.Message, len(sql))
	}
}
