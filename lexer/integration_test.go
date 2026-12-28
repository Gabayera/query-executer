package lexer_test

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"example.com/query-executer/diagnostic"
	"example.com/query-executer/lexer"
	"example.com/query-executer/token"
)

func TestTokenStream(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		kinds   []token.Type
		lexemes []string
	}{
		{
			name:  "query with comments and quoting",
			input: " \r\n-- header 🙂\nSeLeCt \"a\"\"β\", 'it''s\nok' /* outer /* nested */ done */ FROM t;",
			kinds: []token.Type{token.Select, token.QuotedIdentifier, token.Comma, token.String,
				token.From, token.Identifier, token.Semicolon},
			lexemes: []string{"SeLeCt", `"a""β"`, ",", "'it''s\nok'", "FROM", "t", ";"},
		},
		{
			name:  "keywords and identifier boundaries",
			input: `NULL False SELECT_1 ſelect ın "SELECT" "�"`,
			kinds: []token.Type{token.Null, token.False, token.Identifier, token.Identifier,
				token.Identifier, token.QuotedIdentifier, token.QuotedIdentifier},
			lexemes: []string{"NULL", "False", "SELECT_1", "ſelect", "ın", `"SELECT"`, `"�"`},
		},
		{
			name:  "numeric forms and separate signs",
			input: "0 0042 1.25 .5 5. 1e2 2E+03 .5e-2 -3 +4 a.b",
			kinds: []token.Type{token.Number, token.Number, token.Number, token.Number,
				token.Number, token.Number, token.Number, token.Number, token.Minus, token.Number,
				token.Plus, token.Number, token.Identifier, token.Dot, token.Identifier},
			lexemes: []string{"0", "0042", "1.25", ".5", "5.", "1e2", "2E+03", ".5e-2", "-", "3", "+", "4", "a", ".", "b"},
		},
		{
			name:  "operators and comment boundaries",
			input: "+ - * / = <> != < <= > >=/* skip */(-- line\n,.) ;",
			kinds: []token.Type{token.Plus, token.Minus, token.Star, token.Slash, token.Equal,
				token.NotEqual, token.NotEqual, token.Less, token.LessEqual, token.Greater, token.GreaterEqual,
				token.LeftParen, token.Comma, token.Dot, token.RightParen, token.Semicolon},
			lexemes: []string{"+", "-", "*", "/", "=", "<>", "!=", "<", "<=", ">", ">=", "(", ",", ".", ")", ";"},
		},
		{
			name:  "comments without tokens",
			input: "/**/ /* /* nested */ */ -- trailing",
		},
		{
			name:    "empty string and comment markers inside quotes",
			input:   `'' "/*x*/" '--y' '\n'`,
			kinds:   []token.Type{token.String, token.QuotedIdentifier, token.String, token.String},
			lexemes: []string{"''", `"/*x*/"`, "'--y'", `'\n'`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := lexer.New(tt.input)
			offset := 0
			for i, lexeme := range tt.lexemes {
				index := strings.Index(tt.input[offset:], lexeme)
				if index < 0 {
					t.Fatalf("test lexeme %q missing from remaining input", lexeme)
				}
				start := offset + index
				offset = start + len(lexeme)
				requireNextToken(t, l, token.Token{
					Type: tt.kinds[i], Lexeme: lexeme,
					Span: token.Span{Start: sourcePosition(tt.input, start), End: sourcePosition(tt.input, offset)},
				})
			}
			end := sourcePosition(tt.input, len(tt.input))
			eof := token.Token{Type: token.EOF, Span: token.Span{Start: end, End: end}}
			requireNextToken(t, l, eof)
			requireNextToken(t, l, eof)
		})
	}
}

func TestTokenStreamErrors(t *testing.T) {
	tests := []struct {
		name, input, message string
		start, end           int
	}{
		{"bare exclamation", " !", "unexpected character '!'", 1, 2},
		{"missing exponent digits", "1e+", "expected digits in numeric exponent", 1, 3},
		{"bad exponent before delimiter", "1.2E-;", "expected digits in numeric exponent", 3, 5},
		{"unterminated string", "'a''", "unterminated string literal", 0, 4},
		{"unterminated identifier", "\n\"λ", "unterminated quoted identifier", 1, 4},
		{"unterminated nested comment", "/* /* */", "unterminated block comment", 0, 8},
		{"malformed UTF-8 in string", "'λ\xff'", "invalid UTF-8 encoding", 3, 4},
		{"malformed UTF-8 in comment", "--\xff", "invalid UTF-8 encoding", 2, 3},
		{"NUL in block comment", "/*\x00*/", `unexpected character '\x00'`, 2, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := lexer.New(tt.input).NextToken()
			var issue *diagnostic.Error
			if got != (token.Token{}) || !errors.As(err, &issue) || issue == nil {
				t.Fatalf("NextToken() = (%+v, %v), want a zero token and *diagnostic.Error", got, err)
			}
			want := token.Span{Start: sourcePosition(tt.input, tt.start), End: sourcePosition(tt.input, tt.end)}
			if issue.Category != diagnostic.Lexical || issue.Message != tt.message || issue.Span != want {
				t.Errorf("diagnostic = %#v, want lexical error %q at %+v", issue, tt.message, want)
			}
		})
	}
}

func requireNextToken(t *testing.T, l *lexer.Lexer, want token.Token) {
	t.Helper()
	got, err := l.NextToken()
	if err != nil || got != want {
		t.Fatalf("NextToken() = (%+v, %v), want (%+v, nil)", got, err, want)
	}
}

func sourcePosition(input string, offset int) token.Position {
	prefix := input[:offset]
	lineStart := strings.LastIndexByte(prefix, '\n') + 1
	return token.Position{
		Offset: offset,
		Line:   strings.Count(prefix, "\n") + 1,
		Column: utf8.RuneCountInString(prefix[lineStart:]) + 1,
	}
}
