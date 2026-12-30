package parser

import (
	"errors"
	"testing"

	"example.com/query-executer/diagnostic"
	"example.com/query-executer/token"
)

func TestExpectReturnsAndConsumesMatchingToken(t *testing.T) {
	first := token.Token{
		Type:   token.Select,
		Lexeme: "SeLeCt",
		Span: token.Span{
			Start: token.StartPosition(),
			End:   token.Position{Offset: 6, Line: 1, Column: 7},
		},
	}
	second := token.Token{Type: token.Number, Lexeme: "1"}
	source := &scriptedTokenSource{tokens: []token.Token{first, second}}
	p := New(source)
	if got, err := p.expect(token.Select); got != first || err != nil {
		t.Fatalf("expect(SELECT) = (%+v, %v), want (%+v, nil)", got, err, first)
	}
	if source.calls != 1 {
		t.Fatalf("source calls after expect = %d, want 1", source.calls)
	}
	if got, err := p.peek(0); got != second || err != nil {
		t.Errorf("peek(0) = (%+v, %v), want (%+v, nil)", got, err, second)
	}
}

func TestExpectReportsMismatch(t *testing.T) {
	start := token.StartPosition()
	for _, unexpected := range []token.Token{
		{
			Type:   token.Number,
			Lexeme: "1",
			Span:   token.Span{Start: start, End: token.Position{Offset: 1, Line: 1, Column: 2}},
		},
		{Type: token.EOF, Span: token.Span{Start: start, End: start}},
	} {
		t.Run(unexpected.Type.String(), func(t *testing.T) {
			source := &scriptedTokenSource{tokens: []token.Token{unexpected}}
			p := New(source)
			got, err := p.expect(token.Select)
			var diag *diagnostic.Error
			if got != (token.Token{}) || !errors.As(err, &diag) {
				t.Fatalf("expect(SELECT) = (%+v, %v), want a zero token and a diagnostic", got, err)
			}
			if diag.Category != diagnostic.Syntax || diag.Span != unexpected.Span {
				t.Errorf("diagnostic category and span = (%v, %+v), want (%v, %+v)",
					diag.Category, diag.Span, diagnostic.Syntax, unexpected.Span)
			}
			if diag.Message != "" {
				t.Errorf("diagnostic message = %q, want an empty message", diag.Message)
			}
			if diag.Unexpected == nil || *diag.Unexpected != unexpected {
				t.Errorf("unexpected token = %+v, want %+v", diag.Unexpected, unexpected)
			}
			if len(diag.Expected) != 1 || diag.Expected[0] != token.Select {
				t.Errorf("expected kinds = %v, want [SELECT]", diag.Expected)
			}
			if got, err := p.peek(0); got != unexpected || err != nil {
				t.Errorf("peek(0) = (%+v, %v), want (%+v, nil)", got, err, unexpected)
			}
			if source.calls != 1 {
				t.Errorf("source calls = %d, want 1", source.calls)
			}
		})
	}
}

func TestExpectPropagatesSourceError(t *testing.T) {
	wantErr := errors.New("token source failed")
	p := New(&scriptedTokenSource{err: wantErr})
	if got, err := p.expect(token.Select); got != (token.Token{}) || err != wantErr {
		t.Errorf("expect(SELECT) = (%+v, %v), want a zero token and the source error", got, err)
	}
}
