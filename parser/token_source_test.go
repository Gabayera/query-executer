package parser_test

import (
	"testing"

	"example.com/query-executer/lexer"
	"example.com/query-executer/parser"
	"example.com/query-executer/token"
)

type eofTokenSource struct{}

func (eofTokenSource) NextToken() (token.Token, error) {
	return token.Token{Type: token.EOF}, nil
}

var _ parser.TokenSource = eofTokenSource{}

func TestTokenSource(t *testing.T) {
	var source parser.TokenSource = lexer.New("SeLeCt")
	got, err := source.NextToken()
	if err != nil {
		t.Fatalf("NextToken() returned an error: %v", err)
	}
	want := token.Token{
		Type:   token.Select,
		Lexeme: "SeLeCt",
		Span: token.Span{
			Start: token.StartPosition(),
			End:   token.Position{Offset: 6, Line: 1, Column: 7},
		},
	}
	if got != want {
		t.Errorf("NextToken() = %+v, want %+v", got, want)
	}
}
