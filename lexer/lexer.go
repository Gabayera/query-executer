package lexer

import (
	"strconv"
	"unicode/utf8"

	"example.com/query-executer/diagnostic"
	"example.com/query-executer/token"
)

// Lexer holds the SQL input and the current scanning position.
type Lexer struct {
	input    string
	position token.Position
}

// New returns a lexer positioned at the start of input.
func New(input string) *Lexer {
	return &Lexer{
		input:    input,
		position: token.StartPosition(),
	}
}

// NextToken returns the next SQL token or a lexical error.
func (l *Lexer) NextToken() (token.Token, error) {
	if err := l.skipTrivia(); err != nil {
		return token.Token{}, err
	}
	r, width := l.currentRune()
	if width == 0 {
		return l.eofToken(), nil
	}
	if err := l.checkUTF8(); err != nil {
		return token.Token{}, err
	}

	switch {
	case isIdentifierStart(r):
		return l.scanIdentifier(), nil
	case r == '"':
		return l.scanQuoted(r, token.QuotedIdentifier, "unterminated quoted identifier")
	case r == '\'':
		return l.scanQuoted(r, token.String, "unterminated string literal")
	case isASCIIDigit(r):
		return l.scanNumber()
	case r == '.':
		if next, _ := l.peekRune(); isASCIIDigit(next) {
			return l.scanNumber()
		}
	}
	return l.scanSymbol(r, width)
}

func (l *Lexer) tokenFrom(start token.Position, kind token.Type) token.Token {
	end := l.position
	return token.Token{
		Type:   kind,
		Lexeme: l.input[start.Offset:end.Offset],
		Span:   token.Span{Start: start, End: end},
	}
}

func lexicalError(start, end token.Position, message string) *diagnostic.Error {
	return &diagnostic.Error{
		Category: diagnostic.Lexical,
		Message:  message,
		Span:     token.Span{Start: start, End: end},
	}
}

// unexpectedRune reports a non-newline rune without consuming it.
func (l *Lexer) unexpectedRune(r rune, width int) *diagnostic.Error {
	start := l.position
	end := start
	end.Offset += width
	end.Column++
	return lexicalError(start, end, "unexpected character "+strconv.QuoteRune(r))
}

// currentRune decodes the rune under the cursor without advancing it.
// A zero width indicates end of input.
func (l *Lexer) currentRune() (rune, int) {
	offset := l.position.Offset
	if offset == len(l.input) {
		return 0, 0
	}
	return utf8.DecodeRuneInString(l.input[offset:])
}

func (l *Lexer) peekRune() (rune, int) {
	_, width := l.currentRune()
	if width == 0 {
		return 0, 0
	}
	offset := l.position.Offset + width
	if offset == len(l.input) {
		return 0, 0
	}
	return utf8.DecodeRuneInString(l.input[offset:])
}

func (l *Lexer) advanceRune() (rune, int) {
	r, width := l.currentRune()
	if width == 0 {
		return 0, 0
	}

	l.position.Offset += width
	if r == '\n' {
		l.position.Line++
		l.position.Column = 1
	} else {
		l.position.Column++
	}
	return r, width
}

// checkUTF8 reports a malformed byte at the cursor without consuming it.
func (l *Lexer) checkUTF8() error {
	r, width := l.currentRune()
	if r != utf8.RuneError || width != 1 {
		return nil
	}

	start := l.position
	end := start
	end.Offset++
	end.Column++
	return lexicalError(start, end, "invalid UTF-8 encoding")
}

// eofToken marks the cursor at the end of the input.
func (l *Lexer) eofToken() token.Token {
	return token.Token{
		Type: token.EOF,
		Span: token.Span{Start: l.position, End: l.position},
	}
}

// skipWhitespace consumes consecutive ASCII whitespace at the cursor.
func (l *Lexer) skipWhitespace() {
	for {
		r, _ := l.currentRune()
		switch r {
		case ' ', '\t', '\n', '\r', '\f', '\v':
			l.advanceRune()
		default:
			return
		}
	}
}
