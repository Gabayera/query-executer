package parser

import (
	"testing"

	"example.com/query-executer/token"
)

func TestParserState(t *testing.T) {
	var p Parser
	var source TokenSource = p.source
	if source != nil {
		t.Error("zero-value parser has a token source")
	}
	if p.buffered != 0 {
		t.Errorf("buffered = %d, want 0", p.buffered)
	}
	if p.lookahead != ([2]token.Token{}) {
		t.Errorf("lookahead = %+v, want two empty token slots", p.lookahead)
	}
}

type countingTokenSource struct {
	calls int
}

func (s *countingTokenSource) NextToken() (token.Token, error) {
	s.calls++
	return token.Token{Type: token.EOF}, nil
}

func TestNewParser(t *testing.T) {
	source := &countingTokenSource{}
	var p *Parser = New(source)
	if p == nil {
		t.Fatal("New() returned nil")
	}
	if p.source != source {
		t.Error("New() did not retain the supplied token source")
	}
	if p.buffered != 0 {
		t.Errorf("buffered = %d, want 0", p.buffered)
	}
	if source.calls != 0 {
		t.Errorf("New() called NextToken() %d times, want 0", source.calls)
	}
}
