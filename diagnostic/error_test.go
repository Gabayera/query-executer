package diagnostic_test

import (
	"slices"
	"testing"

	"example.com/query-executer/diagnostic"
	"example.com/query-executer/token"
)

func TestErrorSyntaxDetails(t *testing.T) {
	span := token.Span{
		Start: token.Position{Offset: 7, Line: 1, Column: 8},
		End:   token.Position{Offset: 11, Line: 1, Column: 12},
	}
	unexpected := token.Token{Type: token.From, Lexeme: "FROM", Span: span}
	expected := []token.Type{token.Identifier, token.Star}
	issue := diagnostic.Error{
		Category:   diagnostic.Syntax,
		Message:    "expected a select item",
		Span:       span,
		Unexpected: &unexpected,
		Expected:   expected,
	}

	if issue.Category != diagnostic.Syntax || issue.Message != "expected a select item" || issue.Span != span {
		t.Errorf("syntax diagnostic lost its category, message, or span: %+v", issue)
	}
	if issue.Unexpected == nil || *issue.Unexpected != unexpected {
		t.Errorf("unexpected token = %v, want %+v", issue.Unexpected, unexpected)
	}
	if !slices.Equal(issue.Expected, expected) {
		t.Errorf("expected kinds = %v, want %v", issue.Expected, expected)
	}
}

func TestErrorZeroValue(t *testing.T) {
	var issue diagnostic.Error
	if issue.Category != diagnostic.Unknown || issue.Message != "" || issue.Span.IsValid() ||
		issue.Unexpected != nil || len(issue.Expected) != 0 {
		t.Errorf("zero Error should have an unknown category and no details: %+v", issue)
	}
}

func TestErrorFormatting(t *testing.T) {
	tests := []struct {
		name  string
		issue diagnostic.Error
		want  string
	}{
		{
			name:  "lexical message",
			issue: diagnostic.Error{Category: diagnostic.Lexical, Message: "unterminated string"},
			want:  "lexical error: unterminated string",
		},
		{
			name: "syntax details",
			issue: diagnostic.Error{
				Category:   diagnostic.Syntax,
				Message:    "missing select item",
				Unexpected: &token.Token{Type: token.From, Lexeme: "FrOm"},
				Expected:   []token.Type{token.Identifier, token.Star},
			},
			want: `syntax error: missing select item (unexpected FROM "FrOm", expected identifier or *)`,
		},
		{
			name: "unexpected EOF without lexeme",
			issue: diagnostic.Error{
				Category:   diagnostic.Syntax,
				Unexpected: &token.Token{Type: token.EOF},
			},
			want: "syntax error (unexpected end of input)",
		},
		{
			name: "expected token without unexpected token",
			issue: diagnostic.Error{
				Category: diagnostic.Syntax,
				Expected: []token.Type{token.Where},
			},
			want: "syntax error (expected WHERE)",
		},
		{
			name: "unexpected lexeme with newline",
			issue: diagnostic.Error{
				Category:   diagnostic.Syntax,
				Unexpected: &token.Token{Type: token.String, Lexeme: "'a\nb'"},
			},
			want: `syntax error (unexpected string literal "'a\nb'")`,
		},
		{
			name:  "unrecognized category",
			issue: diagnostic.Error{Category: diagnostic.Category(100), Message: "unclassified"},
			want:  "SQL error: unclassified",
		},
		{
			name: "zero value",
			want: "SQL error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var err error = &tt.issue
			if got := err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestErrorSourceLocation(t *testing.T) {
	tests := []struct {
		name  string
		issue diagnostic.Error
		want  string
	}{
		{
			name: "multiline range uses start coordinates",
			issue: diagnostic.Error{
				Category: diagnostic.Lexical,
				Message:  "unterminated string",
				Span: token.Span{
					Start: token.Position{Offset: 12, Line: 2, Column: 4},
					End:   token.Position{Offset: 21, Line: 3, Column: 2},
				},
			},
			want: "lexical error at line 2, column 4: unterminated string",
		},
		{
			name: "zero-width EOF span after a multibyte rune",
			issue: diagnostic.Error{
				Category:   diagnostic.Syntax,
				Unexpected: &token.Token{Type: token.EOF},
				Span: token.Span{
					Start: token.Position{Offset: 2, Line: 1, Column: 2},
					End:   token.Position{Offset: 2, Line: 1, Column: 2},
				},
			},
			want: "syntax error at line 1, column 2 (unexpected end of input)",
		},
		{
			name: "reversed span omits location",
			issue: diagnostic.Error{
				Category: diagnostic.Syntax,
				Message:  "missing expression",
				Span: token.Span{
					Start: token.Position{Offset: 6, Line: 1, Column: 7},
					End:   token.Position{Offset: 3, Line: 1, Column: 4},
				},
			},
			want: "syntax error: missing expression",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.issue.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}
