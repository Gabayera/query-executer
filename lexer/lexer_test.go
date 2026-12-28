package lexer

import (
	"errors"
	"testing"
	"unicode/utf8"

	"example.com/query-executer/diagnostic"
	"example.com/query-executer/token"
)

func TestLexerState(t *testing.T) {
	const input = "é\nSELECT"
	cursor := token.Position{Offset: 3, Line: 2, Column: 1}
	l := Lexer{input: input, position: cursor}

	var _ *string = &l.input
	var _ *token.Position = &l.position

	if got := l.input[l.position.Offset:]; got != "SELECT" {
		t.Errorf("input at cursor = %q, want SELECT", got)
	}
}

func TestLexerZeroState(t *testing.T) {
	var l Lexer
	if l.input != "" || l.position.IsValid() {
		t.Errorf("zero Lexer has input %q and cursor %+v, want empty input and an unset cursor", l.input, l.position)
	}
}

func TestNew(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty"},
		{name: "ASCII", input: "SELECT 1"},
		{name: "leading whitespace and Unicode", input: "\t\né"},
		{name: "invalid UTF-8 bytes preserved", input: "\xffSELECT"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			if l == nil {
				t.Fatal("New returned nil")
			}
			if l.input != tt.input {
				t.Errorf("input = %q, want %q", l.input, tt.input)
			}
			if want := token.StartPosition(); l.position != want {
				t.Errorf("position = %+v, want %+v", l.position, want)
			}
		})
	}
}

func TestNewCreatesIndependentLexers(t *testing.T) {
	first := New("SELECT 1")
	second := New("SELECT 1")
	if first == second {
		t.Fatal("New returned the same lexer for two calls")
	}
}

func TestCurrentRune(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		offset int
		want   rune
		width  int
	}{
		{name: "ASCII", input: "SELECT", want: 'S', width: 1},
		{name: "multibyte at cursor", input: "aé", offset: 1, want: 'é', width: 2},
		{name: "four-byte rune", input: "🙂", want: '🙂', width: 4},
		{name: "NUL", input: "\x00A", want: '\x00', width: 1},
		{name: "empty input"},
		{name: "end of nonempty input", input: "é", offset: 2},
		{name: "invalid UTF-8 byte", input: "\xff", want: utf8.RuneError, width: 1},
		{name: "literal replacement character", input: "�", want: utf8.RuneError, width: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			l.position.Offset = tt.offset
			before := l.position

			got, width := l.currentRune()
			if got != tt.want || width != tt.width {
				t.Errorf("currentRune() = (%U, %d), want (%U, %d)", got, width, tt.want, tt.width)
			}
			if l.position != before {
				t.Errorf("currentRune moved the cursor from %+v to %+v", before, l.position)
			}
		})
	}
}

func TestPeekRune(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		offset int
		want   rune
		width  int
	}{
		{name: "operator continuation", input: "<=", want: '=', width: 1},
		{name: "multibyte next rune", input: "a🙂", want: '🙂', width: 4},
		{name: "multibyte current rune at nonzero offset", input: "aéβ", offset: 1, want: 'β', width: 2},
		{name: "NUL next rune", input: "a\x00", want: '\x00', width: 1},
		{name: "malformed next byte", input: "a\xff", want: utf8.RuneError, width: 1},
		{name: "literal replacement character next", input: "a�", want: utf8.RuneError, width: 3},
		{name: "malformed current byte", input: "\xffa", want: 'a', width: 1},
		{name: "current rune is last", input: "é"},
		{name: "cursor at EOF", input: "é", offset: 2},
		{name: "empty input"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			l.position.Offset = tt.offset
			before := l.position

			got, width := l.peekRune()
			if got != tt.want || width != tt.width {
				t.Errorf("peekRune() = (%U, %d), want (%U, %d)", got, width, tt.want, tt.width)
			}
			if l.position != before {
				t.Errorf("peekRune moved the cursor from %+v to %+v", before, l.position)
			}
		})
	}
}

func TestAdvanceRune(t *testing.T) {
	l := New("Aé🙂\x00")
	steps := []struct {
		want   rune
		width  int
		offset int
	}{
		{want: 'A', width: 1, offset: 1},
		{want: 'é', width: 2, offset: 3},
		{want: '🙂', width: 4, offset: 7},
		{want: '\x00', width: 1, offset: 8},
	}

	for i, step := range steps {
		got, width := l.advanceRune()
		if got != step.want || width != step.width {
			t.Errorf("step %d: advanceRune() = (%U, %d), want (%U, %d)", i, got, width, step.want, step.width)
		}
		if l.position.Offset != step.offset {
			t.Errorf("step %d: byte offset = %d, want %d", i, l.position.Offset, step.offset)
		}
	}
	checkAdvanceAtEOF(t, l)
}

func TestAdvanceRuneOnEmptyInput(t *testing.T) {
	checkAdvanceAtEOF(t, New(""))
}

func TestEOFToken(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  token.Position
	}{
		{name: "empty", want: token.Position{Offset: 0, Line: 1, Column: 1}},
		{name: "Unicode and NUL", input: "é\x00", want: token.Position{Offset: 3, Line: 1, Column: 3}},
		{name: "trailing newline", input: "é\n", want: token.Position{Offset: 3, Line: 2, Column: 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			for range tt.input {
				l.advanceRune()
			}
			want := token.Token{
				Type: token.EOF,
				Span: token.Span{Start: tt.want, End: tt.want},
			}
			for range 2 {
				if got := l.eofToken(); got != want {
					t.Errorf("eofToken() = %+v, want %+v", got, want)
				}
				if l.position != tt.want {
					t.Fatalf("eofToken moved the cursor to %+v, want %+v", l.position, tt.want)
				}
			}
		})
	}
}

func TestSkipWhitespace(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		advance   int
		want      token.Position
		remainder string
	}{
		{
			name:      "ASCII whitespace before a token",
			input:     " \t\r\n\f\vSELECT 1",
			want:      token.Position{Offset: 6, Line: 2, Column: 3},
			remainder: "SELECT 1",
		},
		{
			name:      "starts at the current cursor",
			input:     "é  x",
			advance:   1,
			want:      token.Position{Offset: 4, Line: 1, Column: 4},
			remainder: "x",
		},
		{name: "whitespace only", input: "\t \n", want: token.Position{Offset: 3, Line: 2, Column: 1}},
		{name: "empty", want: token.StartPosition()},
		{name: "nonbreaking space", input: "\u00a0", want: token.StartPosition(), remainder: "\u00a0"},
		{name: "NUL", input: "\x00", want: token.StartPosition(), remainder: "\x00"},
		{
			name:      "malformed byte after whitespace",
			input:     " \xff ",
			want:      token.Position{Offset: 1, Line: 1, Column: 2},
			remainder: "\xff ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			for range tt.advance {
				l.advanceRune()
			}
			for range 2 {
				l.skipWhitespace()
				if got := l.position; got != tt.want {
					t.Fatalf("position after skipWhitespace() = %+v, want %+v", got, tt.want)
				}
				if got := l.input[l.position.Offset:]; got != tt.remainder {
					t.Errorf("remaining input = %q, want %q", got, tt.remainder)
				}
			}
		})
	}
}

func TestAdvanceRuneTracksPosition(t *testing.T) {
	l := New("é\t\r\n🙂\n")
	positions := []token.Position{
		{Offset: 2, Line: 1, Column: 2},
		{Offset: 3, Line: 1, Column: 3},
		{Offset: 4, Line: 1, Column: 4},
		{Offset: 5, Line: 2, Column: 1},
		{Offset: 9, Line: 2, Column: 2},
		{Offset: 10, Line: 3, Column: 1},
	}

	for i, want := range positions {
		l.advanceRune()
		if got := l.position; got != want {
			t.Errorf("position after step %d = %+v, want %+v", i+1, got, want)
		}
	}
	checkAdvanceAtEOF(t, l)
}

func TestCheckUTF8UsesTrackedPosition(t *testing.T) {
	l := New("é\n🙂\xff")
	for range 3 {
		l.advanceRune()
	}

	var issue *diagnostic.Error
	err := l.checkUTF8()
	if !errors.As(err, &issue) || issue == nil {
		t.Fatalf("checkUTF8() = %v, want *diagnostic.Error", err)
	}
	want := token.Span{
		Start: token.Position{Offset: 7, Line: 2, Column: 2},
		End:   token.Position{Offset: 8, Line: 2, Column: 3},
	}
	if issue.Span != want {
		t.Errorf("diagnostic span = %+v, want %+v", issue.Span, want)
	}
}

func checkAdvanceAtEOF(t *testing.T, l *Lexer) {
	t.Helper()
	before := l.position
	for range 2 {
		if got, width := l.advanceRune(); got != 0 || width != 0 {
			t.Errorf("advanceRune() at EOF = (%U, %d), want (0, 0)", got, width)
		}
		if l.position != before {
			t.Fatalf("advanceRune moved the cursor at EOF from %+v to %+v", before, l.position)
		}
	}
}

func TestCheckUTF8(t *testing.T) {
	tests := []struct {
		name  string
		input string
		start token.Position
		end   token.Position
	}{
		{name: "empty input", start: token.StartPosition()},
		{name: "ASCII", input: "A", start: token.StartPosition()},
		{name: "multibyte rune", input: "🙂", start: token.StartPosition()},
		{name: "literal replacement character", input: "�", start: token.StartPosition()},
		{name: "ignores malformed bytes beyond the cursor", input: "a\xff", start: token.StartPosition()},
		{
			name:  "invalid byte after Unicode and newline",
			input: "é\n \xff",
			start: token.Position{Offset: 4, Line: 2, Column: 2},
			end:   token.Position{Offset: 5, Line: 2, Column: 3},
		},
		{
			name:  "truncated sequence reports the first byte",
			input: "\xe2\x82",
			start: token.StartPosition(),
			end:   token.Position{Offset: 1, Line: 1, Column: 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			l.position = tt.start

			err := l.checkUTF8()
			if l.position != tt.start {
				t.Errorf("checkUTF8 moved the cursor from %+v to %+v", tt.start, l.position)
			}
			if !tt.end.IsValid() {
				if err != nil {
					t.Errorf("checkUTF8() = %v, want nil", err)
				}
				return
			}

			var issue *diagnostic.Error
			if !errors.As(err, &issue) || issue == nil {
				t.Fatalf("checkUTF8() = %v, want *diagnostic.Error", err)
			}
			if issue.Category != diagnostic.Lexical || issue.Message != "invalid UTF-8 encoding" {
				t.Errorf("diagnostic category and message = %v, %q", issue.Category, issue.Message)
			}
			if want := (token.Span{Start: tt.start, End: tt.end}); issue.Span != want {
				t.Errorf("diagnostic span = %+v, want %+v", issue.Span, want)
			}
		})
	}
}
