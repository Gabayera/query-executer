package lexer

import "example.com/query-executer/token"

func (l *Lexer) scanSymbol(r rune, width int) (token.Token, error) {
	start := l.position
	var kind token.Type
	consumeNext := false
	switch r {
	case '(':
		kind = token.LeftParen
	case ')':
		kind = token.RightParen
	case ',':
		kind = token.Comma
	case '.':
		kind = token.Dot
	case ';':
		kind = token.Semicolon
	case '+':
		kind = token.Plus
	case '-':
		kind = token.Minus
	case '*':
		kind = token.Star
	case '/':
		kind = token.Slash
	case '=':
		kind = token.Equal
	case '<':
		kind = token.Less
		switch next, _ := l.peekRune(); next {
		case '=':
			kind, consumeNext = token.LessEqual, true
		case '>':
			kind, consumeNext = token.NotEqual, true
		}
	case '>':
		kind = token.Greater
		if next, _ := l.peekRune(); next == '=' {
			kind, consumeNext = token.GreaterEqual, true
		}
	case '!':
		if next, _ := l.peekRune(); next != '=' {
			return token.Token{}, l.unexpectedRune(r, width)
		}
		kind, consumeNext = token.NotEqual, true
	default:
		return token.Token{}, l.unexpectedRune(r, width)
	}

	l.advanceRune()
	if consumeNext {
		l.advanceRune()
	}
	return l.tokenFrom(start, kind), nil
}
