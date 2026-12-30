package parser

import (
	"errors"
	"testing"

	"example.com/query-executer/token"
)

func TestCheckLeavesTokenUnread(t *testing.T) {
	first := token.Token{Type: token.Select, Lexeme: "SeLeCt"}
	source := &scriptedTokenSource{tokens: []token.Token{first, {Type: token.EOF}}}
	p := New(source)
	for _, tt := range []struct {
		kind token.Type
		want bool
	}{
		{kind: token.Identifier, want: false},
		{kind: token.Select, want: true},
		{kind: token.Select, want: true},
	} {
		got, err := p.check(tt.kind)
		if got != tt.want || err != nil {
			t.Fatalf("check(%v) = (%t, %v), want (%t, nil)", tt.kind, got, err, tt.want)
		}
	}
	if got, err := p.advance(); got != first || err != nil {
		t.Fatalf("advance() = (%+v, %v), want (%+v, nil)", got, err, first)
	}
	if source.calls != 1 {
		t.Errorf("source calls = %d, want 1", source.calls)
	}
	if got, err := p.check(token.EOF); !got || err != nil {
		t.Errorf("check(EOF) = (%t, %v), want (true, nil)", got, err)
	}
}

func TestCheckPropagatesSourceError(t *testing.T) {
	wantErr := errors.New("token source failed")
	p := New(&scriptedTokenSource{err: wantErr})
	if got, err := p.check(token.Illegal); got || err != wantErr {
		t.Errorf("check(Illegal) = (%t, %v), want (false, %v)", got, err, wantErr)
	}
}
