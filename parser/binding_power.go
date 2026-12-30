package parser

import "example.com/query-executer/token"

const (
	bindingOr             = 10
	bindingAnd            = 20
	bindingNot            = 30
	bindingComparison     = 40
	bindingAddition       = 50
	bindingMultiplication = 60
	bindingUnarySign      = 70
)

// prefixBindingPower returns the minimum binding power for a prefix operand.
func prefixBindingPower(kind token.Type) (power int, ok bool) {
	switch kind {
	case token.Not:
		return bindingNot, true
	case token.Plus, token.Minus:
		return bindingUnarySign, true
	default:
		return 0, false
	}
}

// infixBindingPower returns the left and right binding powers for an infix token.
func infixBindingPower(kind token.Type) (left, right int, ok bool) {
	switch kind {
	case token.Or:
		left = bindingOr
	case token.And:
		left = bindingAnd
	case token.Equal, token.NotEqual, token.Less, token.LessEqual, token.Greater, token.GreaterEqual,
		token.Is, token.Like, token.In, token.Between:
		left = bindingComparison
	case token.Plus, token.Minus:
		left = bindingAddition
	case token.Star, token.Slash:
		left = bindingMultiplication
	default:
		return 0, 0, false
	}
	return left, left + 1, true
}
