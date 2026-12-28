package lexer

import "example.com/query-executer/token"

func isASCIIDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func (l *Lexer) skipDigits() {
	for r, _ := l.currentRune(); isASCIIDigit(r); r, _ = l.currentRune() {
		l.advanceRune()
	}
}

func (l *Lexer) scanNumber() (token.Token, error) {
	start := l.position
	l.skipDigits()
	if r, _ := l.currentRune(); r == '.' {
		l.advanceRune()
		l.skipDigits()
	}
	if r, _ := l.currentRune(); r == 'e' || r == 'E' {
		exponent := l.position
		l.advanceRune()
		if sign, _ := l.currentRune(); sign == '+' || sign == '-' {
			l.advanceRune()
		}
		if r, _ := l.currentRune(); !isASCIIDigit(r) {
			if err := l.checkUTF8(); err != nil {
				return token.Token{}, err
			}
			return token.Token{}, lexicalError(exponent, l.position, "expected digits in numeric exponent")
		}
		l.skipDigits()
	}
	return l.tokenFrom(start, token.Number), nil
}

func (l *Lexer) scanQuoted(quote rune, kind token.Type, unterminated string) (token.Token, error) {
	start := l.position
	l.advanceRune()
	for {
		r, width := l.currentRune()
		if width == 0 {
			return token.Token{}, lexicalError(start, l.position, unterminated)
		}
		if err := l.checkTextRune(r, width); err != nil {
			return token.Token{}, err
		}

		l.advanceRune()
		if r == quote {
			next, _ := l.currentRune()
			if next != quote {
				return l.tokenFrom(start, kind), nil
			}
			l.advanceRune()
		}
	}
}

// checkTextRune validates the current non-EOF rune inside a quote or comment.
func (l *Lexer) checkTextRune(r rune, width int) error {
	if r == 0 {
		return l.unexpectedRune(r, width)
	}
	return l.checkUTF8()
}
