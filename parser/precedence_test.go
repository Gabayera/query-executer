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

func TestParseExpressionPrecedence(t *testing.T) {
	number := func(text string, offset int) ast.Expression {
		end := offset + len(text)
		return &ast.NumberLiteral{
			BaseNode: ast.BaseNode{SourceSpan: token.Span{
				Start: token.Position{Offset: offset, Line: 1, Column: offset + 1},
				End:   token.Position{Offset: end, Line: 1, Column: end + 1},
			}},
			Text: text,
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
	}{
		{sql: "1 + 2 * 3", want: binary(ast.BinaryAdd, number("1", 0),
			binary(ast.BinaryMultiply, number("2", 4), number("3", 8)))},
		{sql: "1 * 2 + 3", want: binary(ast.BinaryAdd,
			binary(ast.BinaryMultiply, number("1", 0), number("2", 4)), number("3", 8))},
		{sql: "8 - 3 - 2", want: binary(ast.BinarySubtract,
			binary(ast.BinarySubtract, number("8", 0), number("3", 4)), number("2", 8))},
		{sql: "8 / 4 * 2", want: binary(ast.BinaryMultiply,
			binary(ast.BinaryDivide, number("8", 0), number("4", 4)), number("2", 8))},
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
		})
	}
}

func TestParseExpressionLeavesNextTokenUnread(t *testing.T) {
	for _, tt := range []struct {
		sql      string
		minPower int
		wantNext token.Type
	}{
		{sql: "1 + 2, 3", wantNext: token.Comma},
		{sql: "1 + 2", minPower: bindingMultiplication, wantNext: token.Plus},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			p := New(lexer.New(tt.sql))
			if _, err := p.parseExpression(tt.minPower); err != nil {
				t.Fatalf("parseExpression(%d) returned an error: %v", tt.minPower, err)
			}
			if next, err := p.peek(0); err != nil || next.Type != tt.wantNext {
				t.Errorf("peek(0) = (%+v, %v), want a %v token", next, err, tt.wantNext)
			}
		})
	}
}

func TestParseExpressionReportsMissingOperand(t *testing.T) {
	p := New(lexer.New("1 +"))
	got, err := p.parseExpression(0)
	var diag *diagnostic.Error
	if got != nil || !errors.As(err, &diag) || diag == nil {
		t.Fatalf("parseExpression(0) = (%+v, %v), want no expression and a syntax diagnostic", got, err)
	}
	if diag.Category != diagnostic.Syntax || diag.Unexpected == nil || diag.Unexpected.Type != token.EOF {
		t.Errorf("diagnostic = %+v, want unexpected EOF", diag)
	}
}
