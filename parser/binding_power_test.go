package parser

import (
	"testing"

	"example.com/query-executer/token"
)

func TestInfixBindingPower(t *testing.T) {
	for _, tt := range []struct {
		left  int
		kinds []token.Type
	}{
		{left: 10, kinds: []token.Type{token.Or}},
		{left: 20, kinds: []token.Type{token.And}},
		{left: 40, kinds: []token.Type{
			token.Equal, token.NotEqual, token.Less, token.LessEqual, token.Greater, token.GreaterEqual,
			token.Is, token.Like, token.In, token.Between,
		}},
		{left: 50, kinds: []token.Type{token.Plus, token.Minus}},
		{left: 60, kinds: []token.Type{token.Star, token.Slash}},
	} {
		for _, kind := range tt.kinds {
			left, right, ok := infixBindingPower(kind)
			if left != tt.left || right != tt.left+1 || !ok {
				t.Errorf("infixBindingPower(%v) = (%d, %d, %t), want (%d, %d, true)",
					kind, left, right, ok, tt.left, tt.left+1)
			}
		}
	}
	for _, kind := range []token.Type{token.Not, token.Comma, token.RightParen, token.From, token.EOF} {
		if left, right, ok := infixBindingPower(kind); left != 0 || right != 0 || ok {
			t.Errorf("infixBindingPower(%v) = (%d, %d, %t), want (0, 0, false)", kind, left, right, ok)
		}
	}
}

func TestPrefixBindingPower(t *testing.T) {
	for _, tt := range []struct {
		kind  token.Type
		power int
		ok    bool
	}{
		{kind: token.Not, power: 30, ok: true},
		{kind: token.Plus, power: 70, ok: true},
		{kind: token.Minus, power: 70, ok: true},
		{kind: token.Identifier},
		{kind: token.LeftParen},
		{kind: token.Star},
		{kind: token.EOF},
	} {
		if power, ok := prefixBindingPower(tt.kind); power != tt.power || ok != tt.ok {
			t.Errorf("prefixBindingPower(%v) = (%d, %t), want (%d, %t)", tt.kind, power, ok, tt.power, tt.ok)
		}
	}
}
