package lexer

import (
	"unicode"

	"example.com/query-executer/token"
)

func isIdentifierStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentifierContinue(r rune) bool {
	return isIdentifierStart(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

func (l *Lexer) scanIdentifier() token.Token {
	start := l.position
	l.advanceRune()
	for r, _ := l.currentRune(); isIdentifierContinue(r); r, _ = l.currentRune() {
		l.advanceRune()
	}

	tok := l.tokenFrom(start, token.Identifier)
	tok.Type = token.LookupKeyword(tok.Lexeme)
	return tok
}
