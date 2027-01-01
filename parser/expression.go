package parser

import (
	"strings"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

// parseExpression parses an expression with the given minimum infix binding power.
func (p *Parser) parseExpression(minPower int) (ast.Expression, error) {
	left, err := p.parsePrefix()
	if err != nil {
		return nil, err
	}

	for {
		next, err := p.peek(0)
		if err != nil {
			return nil, err
		}
		leftPower, rightPower, ok := infixBindingPower(next.Type)
		if !ok || leftPower < minPower {
			return left, nil
		}

		var operator ast.BinaryOperator
		switch next.Type {
		case token.Plus:
			operator = ast.BinaryAdd
		case token.Minus:
			operator = ast.BinarySubtract
		case token.Star:
			operator = ast.BinaryMultiply
		case token.Slash:
			operator = ast.BinaryDivide
		default:
			return left, nil
		}

		if _, err := p.advance(); err != nil {
			return nil, err
		}
		right, err := p.parseExpression(rightPower)
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpression{
			BaseNode: ast.BaseNode{SourceSpan: token.Span{
				Start: left.Span().Start,
				End:   right.Span().End,
			}},
			Operator: operator,
			Left:     left,
			Right:    right,
		}
	}
}

// parsePrefix parses a primary expression or a prefix operator and its operand.
func (p *Parser) parsePrefix() (ast.Expression, error) {
	next, err := p.peek(0)
	if err != nil {
		return nil, err
	}
	power, ok := prefixBindingPower(next.Type)
	if !ok {
		if next.Type == token.Identifier || next.Type == token.QuotedIdentifier {
			column, err := p.parseColumnReference()
			if err != nil {
				return nil, err
			}
			return column, nil
		}
		return p.parseLiteral(next)
	}

	prefix, err := p.advance()
	if err != nil {
		return nil, err
	}

	var operator ast.UnaryOperator
	switch prefix.Type {
	case token.Plus:
		operator = ast.UnaryPlus
	case token.Minus:
		operator = ast.UnaryMinus
	case token.Not:
		operator = ast.UnaryNot
	}

	operand, err := p.parseExpression(power)
	if err != nil {
		return nil, err
	}
	return &ast.UnaryExpression{
		BaseNode: ast.BaseNode{SourceSpan: token.Span{
			Start: prefix.Span.Start,
			End:   operand.Span().End,
		}},
		Operator: operator,
		Operand:  operand,
	}, nil
}

// parseLiteral parses the token already inspected by parsePrefix.
func (p *Parser) parseLiteral(next token.Token) (ast.Expression, error) {
	base := ast.BaseNode{SourceSpan: next.Span}
	var literal ast.Expression
	switch next.Type {
	case token.Number:
		literal = &ast.NumberLiteral{BaseNode: base, Text: next.Lexeme}
	case token.String:
		// The lexer preserves both delimiters and validates doubled quotes.
		text := next.Lexeme[1 : len(next.Lexeme)-1]
		literal = &ast.StringLiteral{BaseNode: base, Value: strings.ReplaceAll(text, "''", "'")}
	case token.True, token.False:
		literal = &ast.BooleanLiteral{BaseNode: base, Value: next.Type == token.True}
	case token.Null:
		literal = &ast.NullLiteral{BaseNode: base}
	default:
		return nil, syntaxError(next, "", token.Number, token.String, token.True, token.False, token.Null,
			token.Identifier, token.QuotedIdentifier)
	}

	if _, err := p.advance(); err != nil {
		return nil, err
	}
	return literal, nil
}
