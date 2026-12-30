package parser

import (
	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

// parseExpression parses a numeric or arithmetic expression at minPower.
func (p *Parser) parseExpression(minPower int) (ast.Expression, error) {
	number, err := p.expect(token.Number)
	if err != nil {
		return nil, err
	}
	var left ast.Expression = &ast.NumberLiteral{
		BaseNode: ast.BaseNode{SourceSpan: number.Span},
		Text:     number.Lexeme,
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
