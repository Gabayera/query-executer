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

func TestParseExpressionPrefixBinding(t *testing.T) {
	position := func(offset int) token.Position {
		return token.Position{Offset: offset, Line: 1, Column: offset + 1}
	}
	number := func(text string, start int) ast.Expression {
		return &ast.NumberLiteral{
			BaseNode: ast.BaseNode{SourceSpan: token.Span{Start: position(start), End: position(start + len(text))}},
			Text:     text,
		}
	}
	unary := func(operator ast.UnaryOperator, start int, operand ast.Expression) ast.Expression {
		return &ast.UnaryExpression{
			BaseNode: ast.BaseNode{SourceSpan: token.Span{Start: position(start), End: operand.Span().End}},
			Operator: operator,
			Operand:  operand,
		}
	}
	binary := func(operator ast.BinaryOperator, left, right ast.Expression) ast.Expression {
		return &ast.BinaryExpression{
			BaseNode: ast.BaseNode{SourceSpan: token.Span{Start: left.Span().Start, End: right.Span().End}},
			Operator: operator,
			Left:     left,
			Right:    right,
		}
	}

	for _, tt := range []struct {
		sql  string
		want ast.Expression
		next token.Type
	}{
		{"-2 * +3", binary(ast.BinaryMultiply, unary(ast.UnaryMinus, 0, number("2", 1)),
			unary(ast.UnaryPlus, 5, number("3", 6))), token.EOF},
		{"- -2", unary(ast.UnaryMinus, 0, unary(ast.UnaryMinus, 2, number("2", 3))), token.EOF},
		{"NOT 1 + 2, 3", unary(ast.UnaryNot, 0, binary(ast.BinaryAdd, number("1", 4), number("2", 8))), token.Comma},
		{"8 - -3 - 2", binary(ast.BinarySubtract,
			binary(ast.BinarySubtract, number("8", 0), unary(ast.UnaryMinus, 4, number("3", 5))),
			number("2", 9)), token.EOF},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			p := New(lexer.New(tt.sql))
			got, err := p.parseExpression(0)
			if err != nil {
				t.Fatalf("parseExpression(0) returned an error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseExpression(0) = %+v, want %+v", got, tt.want)
			}
			if next, err := p.peek(0); err != nil || next.Type != tt.next {
				t.Errorf("peek(0) = (%+v, %v), want %v", next, err, tt.next)
			}
		})
	}
}

func TestParseExpressionPrefixErrors(t *testing.T) {
	for _, tt := range []struct {
		sql        string
		lexical    bool
		unexpected token.Type
		start, end int
	}{
		{sql: "NOT -", unexpected: token.EOF, start: 5, end: 5},
		{sql: "+ *", unexpected: token.Star, start: 2, end: 3},
		{sql: "- @", lexical: true, start: 2, end: 3},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			got, err := New(lexer.New(tt.sql)).parseExpression(0)
			var diag *diagnostic.Error
			if got != nil || !errors.As(err, &diag) || diag == nil {
				t.Fatalf("parseExpression(0) = (%+v, %v), want no expression and a diagnostic", got, err)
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
			wantExpected := []token.Type{token.Number, token.String, token.True, token.False, token.Null, token.Identifier, token.QuotedIdentifier}
			if !reflect.DeepEqual(diag.Expected, wantExpected) {
				t.Errorf("expected token kinds = %v, want %v", diag.Expected, wantExpected)
			}
		})
	}
}
