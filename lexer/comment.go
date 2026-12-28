package lexer

func (l *Lexer) skipTrivia() error {
	for {
		l.skipWhitespace()
		r, _ := l.currentRune()
		switch r {
		case '-':
			if next, _ := l.peekRune(); next != '-' {
				return nil
			}
			if err := l.skipLineComment(); err != nil {
				return err
			}
		case '/':
			if next, _ := l.peekRune(); next != '*' {
				return nil
			}
			if err := l.skipBlockComment(); err != nil {
				return err
			}
		default:
			return nil
		}
	}
}

func (l *Lexer) skipLineComment() error {
	l.advanceRune()
	l.advanceRune()
	for {
		r, width := l.currentRune()
		if width == 0 || r == '\n' {
			return nil
		}
		if err := l.checkTextRune(r, width); err != nil {
			return err
		}
		l.advanceRune()
	}
}

func (l *Lexer) skipBlockComment() error {
	start := l.position
	l.advanceRune()
	l.advanceRune()
	for depth := 1; depth > 0; {
		r, width := l.currentRune()
		if width == 0 {
			return lexicalError(start, l.position, "unterminated block comment")
		}
		if err := l.checkTextRune(r, width); err != nil {
			return err
		}
		switch r {
		case '/':
			if next, _ := l.peekRune(); next == '*' {
				l.advanceRune()
				depth++
			}
		case '*':
			if next, _ := l.peekRune(); next == '/' {
				l.advanceRune()
				depth--
			}
		}
		l.advanceRune()
	}
	return nil
}
