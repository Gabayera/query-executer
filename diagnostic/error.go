package diagnostic

import (
	"fmt"
	"strconv"
	"strings"

	"example.com/query-executer/token"
)

// Error holds a SQL diagnostic and any available token details.
type Error struct {
	Category   Category
	Message    string
	Span       token.Span
	Unexpected *token.Token
	Expected   []token.Type
}

// Error returns a readable description of the diagnostic.
func (e *Error) Error() string {
	text := "SQL error"
	switch e.Category {
	case Lexical:
		text = "lexical error"
	case Syntax:
		text = "syntax error"
	}
	if e.Span.IsValid() {
		start := e.Span.Start
		text += fmt.Sprintf(" at line %d, column %d", start.Line, start.Column)
	}
	if e.Message != "" {
		text += ": " + e.Message
	}

	var details []string
	if e.Unexpected != nil {
		detail := "unexpected " + e.Unexpected.Type.String()
		if e.Unexpected.Lexeme != "" {
			detail += " " + strconv.Quote(e.Unexpected.Lexeme)
		}
		details = append(details, detail)
	}
	if len(e.Expected) > 0 {
		names := make([]string, len(e.Expected))
		for i, kind := range e.Expected {
			names[i] = kind.String()
		}
		details = append(details, "expected "+strings.Join(names, " or "))
	}
	if len(details) > 0 {
		text += " (" + strings.Join(details, ", ") + ")"
	}
	return text
}
