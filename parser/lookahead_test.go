package parser

import (
	"errors"
	"testing"

	"example.com/query-executer/token"
)

type scriptedTokenSource struct {
	tokens []token.Token
	err    error
	calls  int
}

func (s *scriptedTokenSource) NextToken() (token.Token, error) {
	i := s.calls
	s.calls++
	if i < len(s.tokens) {
		return s.tokens[i], nil
	}
	return token.Token{}, s.err
}

func TestPeekBuffersTokens(t *testing.T) {
	first := token.Token{Type: token.Select, Lexeme: "SELECT"}
	second := token.Token{Type: token.Identifier, Lexeme: "name"}
	source := &scriptedTokenSource{tokens: []token.Token{first, second}}
	p := New(source)

	for _, step := range []struct {
		distance int
		want     token.Token
		calls    int
	}{
		{distance: 0, want: first, calls: 1},
		{distance: 0, want: first, calls: 1},
		{distance: 1, want: second, calls: 2},
		{distance: 0, want: first, calls: 2},
		{distance: 1, want: second, calls: 2},
	} {
		got, err := p.peek(step.distance)
		if err != nil || got != step.want {
			t.Fatalf("peek(%d) = (%+v, %v), want (%+v, nil)", step.distance, got, err, step.want)
		}
		if source.calls != step.calls {
			t.Fatalf("peek(%d) left %d source calls, want %d", step.distance, source.calls, step.calls)
		}
	}
}

func TestPeekReusesEOF(t *testing.T) {
	pos := token.StartPosition()
	eof := token.Token{Type: token.EOF, Span: token.Span{Start: pos, End: pos}}
	source := &scriptedTokenSource{tokens: []token.Token{eof}}
	p := New(source)
	for _, distance := range []int{1, 0, 1} {
		got, err := p.peek(distance)
		if err != nil || got != eof {
			t.Fatalf("peek(%d) = (%+v, %v), want (%+v, nil)", distance, got, err, eof)
		}
	}
	if source.calls != 1 {
		t.Errorf("source calls = %d, want 1", source.calls)
	}
}

func TestPeekPropagatesSourceError(t *testing.T) {
	first := token.Token{Type: token.Select, Lexeme: "SELECT"}
	wantErr := errors.New("token source failed")
	source := &scriptedTokenSource{tokens: []token.Token{first}, err: wantErr}
	p := New(source)
	if got, err := p.peek(1); got != (token.Token{}) || err != wantErr {
		t.Fatalf("peek(1) = (%+v, %v), want a zero token and the source error", got, err)
	}
	if got, err := p.peek(0); got != first || err != nil {
		t.Fatalf("peek(0) = (%+v, %v), want (%+v, nil)", got, err, first)
	}
	if source.calls != 2 {
		t.Errorf("source calls = %d, want 2", source.calls)
	}
}
