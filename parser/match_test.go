package parser

import (
	"errors"
	"testing"

	"example.com/query-executer/token"
)

func TestMatchConsumesOnlyMatchingToken(t *testing.T) {
	first := token.Token{Type: token.As, Lexeme: "AS"}
	second := token.Token{Type: token.Identifier, Lexeme: "label"}
	source := &scriptedTokenSource{tokens: []token.Token{first, second}}
	p := New(source)
	if got, err := p.match(token.Identifier); got || err != nil {
		t.Fatalf("match(Identifier) = (%t, %v), want (false, nil)", got, err)
	}
	if got, err := p.match(token.As); !got || err != nil {
		t.Fatalf("match(As) = (%t, %v), want (true, nil)", got, err)
	}
	if source.calls != 1 {
		t.Fatalf("source calls after matching AS = %d, want 1", source.calls)
	}
	if got, err := p.peek(0); got != second || err != nil {
		t.Errorf("peek(0) = (%+v, %v), want (%+v, nil)", got, err, second)
	}
}

func TestMatchRetainsEOF(t *testing.T) {
	source := &scriptedTokenSource{tokens: []token.Token{{Type: token.EOF}}}
	p := New(source)
	for i := 0; i < 2; i++ {
		if got, err := p.match(token.EOF); !got || err != nil {
			t.Fatalf("match(EOF) = (%t, %v), want (true, nil)", got, err)
		}
	}
	if source.calls != 1 {
		t.Errorf("source calls = %d, want 1", source.calls)
	}
}

func TestMatchPropagatesSourceError(t *testing.T) {
	wantErr := errors.New("token source failed")
	source := &scriptedTokenSource{err: wantErr}
	p := New(source)
	if got, err := p.match(token.As); got || err != wantErr {
		t.Errorf("match(As) = (%t, %v), want (false, %v)", got, err, wantErr)
	}
	if source.calls != 1 {
		t.Errorf("source calls = %d, want 1", source.calls)
	}
}
