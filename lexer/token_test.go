package lexer

import (
	"errors"
	"testing"

	"example.com/query-executer/diagnostic"
	"example.com/query-executer/token"
)

func TestNextTokenDelimitersAndEOF(t *testing.T) {
	l := New(" \n(,.) ;\t")
	tests := []struct {
		kind       token.Type
		lexeme     string
		start, end int
	}{
		{token.LeftParen, "(", 2, 3},
		{token.Comma, ",", 3, 4},
		{token.Dot, ".", 4, 5},
		{token.RightParen, ")", 5, 6},
		{token.Semicolon, ";", 7, 8},
		{token.EOF, "", 9, 9},
		{token.EOF, "", 9, 9},
	}

	for _, tt := range tests {
		want := token.Token{
			Type:   tt.kind,
			Lexeme: tt.lexeme,
			Span: token.Span{
				Start: token.Position{Offset: tt.start, Line: 2, Column: tt.start - 1},
				End:   token.Position{Offset: tt.end, Line: 2, Column: tt.end - 1},
			},
		}
		got, err := l.NextToken()
		if err != nil || got != want {
			t.Fatalf("NextToken() = (%+v, %v), want (%+v, nil)", got, err, want)
		}
	}
}

func TestNextTokenLexicalErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		width   int
		message string
	}{
		{"unsupported multibyte rune", "🙂", 4, "unexpected character '🙂'"},
		{"NUL", "\x00", 1, `unexpected character '\x00'`},
		{"malformed UTF-8", "\xff", 1, "invalid UTF-8 encoding"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New("(\n" + tt.input)
			if first, err := l.NextToken(); err != nil || first.Type != token.LeftParen {
				t.Fatalf("first NextToken() = (%+v, %v), want a left parenthesis", first, err)
			}

			got, err := l.NextToken()
			if got != (token.Token{}) {
				t.Errorf("token on error = %+v, want a zero token", got)
			}
			var issue *diagnostic.Error
			if !errors.As(err, &issue) || issue == nil {
				t.Fatalf("NextToken() error = %v, want *diagnostic.Error", err)
			}
			start := token.Position{Offset: 2, Line: 2, Column: 1}
			want := token.Span{
				Start: start,
				End:   token.Position{Offset: 2 + tt.width, Line: 2, Column: 2},
			}
			if issue.Category != diagnostic.Lexical || issue.Message != tt.message || issue.Span != want {
				t.Errorf("diagnostic = %#v, want lexical error %q at %+v", issue, tt.message, want)
			}
			if l.position != start {
				t.Errorf("cursor after error = %+v, want %+v", l.position, start)
			}
		})
	}
}
