package parser

import (
	"errors"
	"testing"

	"example.com/query-executer/token"
)

func TestAdvanceConsumesOneToken(t *testing.T) {
	first := token.Token{Type: token.Select, Lexeme: "SELECT"}
	second := token.Token{Type: token.Number, Lexeme: "1"}
	source := &scriptedTokenSource{tokens: []token.Token{first, second}}
	p := New(source)
	for i, want := range source.tokens {
		got, err := p.advance()
		if got != want || err != nil {
			t.Fatalf("advance() = (%+v, %v), want (%+v, nil)", got, err, want)
		}
		if source.calls != i+1 {
			t.Fatalf("source calls after advance = %d, want %d", source.calls, i+1)
		}
	}
}

func TestAdvancePreservesLookahead(t *testing.T) {
	first := token.Token{Type: token.Select, Lexeme: "SELECT"}
	second := token.Token{Type: token.Number, Lexeme: "1"}
	source := &scriptedTokenSource{tokens: []token.Token{first, second}}
	p := New(source)
	if got, err := p.peek(1); got != second || err != nil {
		t.Fatalf("peek(1) = (%+v, %v), want (%+v, nil)", got, err, second)
	}
	if got, err := p.advance(); got != first || err != nil {
		t.Fatalf("advance() = (%+v, %v), want (%+v, nil)", got, err, first)
	}
	if got, err := p.peek(0); got != second || err != nil {
		t.Fatalf("peek(0) = (%+v, %v), want (%+v, nil)", got, err, second)
	}
	if source.calls != 2 {
		t.Errorf("source calls = %d, want 2", source.calls)
	}
}

func TestAdvanceRetainsEOF(t *testing.T) {
	pos := token.StartPosition()
	eof := token.Token{Type: token.EOF, Span: token.Span{Start: pos, End: pos}}
	source := &scriptedTokenSource{tokens: []token.Token{eof}}
	p := New(source)
	for i := 0; i < 2; i++ {
		if got, err := p.advance(); got != eof || err != nil {
			t.Fatalf("advance() = (%+v, %v), want (%+v, nil)", got, err, eof)
		}
	}
	if source.calls != 1 {
		t.Errorf("source calls = %d, want 1", source.calls)
	}
}

func TestAdvancePropagatesSourceError(t *testing.T) {
	wantErr := errors.New("token source failed")
	source := &scriptedTokenSource{err: wantErr}
	p := New(source)
	if got, err := p.advance(); got != (token.Token{}) || err != wantErr {
		t.Fatalf("advance() = (%+v, %v), want a zero token and the source error", got, err)
	}
	if p.buffered != 0 || source.calls != 1 {
		t.Errorf("after error, buffered = %d and source calls = %d, want 0 and 1", p.buffered, source.calls)
	}
}
