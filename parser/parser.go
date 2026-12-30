package parser

import (
	"slices"

	"example.com/query-executer/diagnostic"
	"example.com/query-executer/token"
)

type Parser struct {
	source    TokenSource
	lookahead [2]token.Token
	buffered  int
}

func New(source TokenSource) *Parser {
	return &Parser{
		source: source,
	}
}

// peek returns the unread token at distance 0 or 1, or EOF if it comes sooner.
func (p *Parser) peek(distance int) (token.Token, error) {
	for p.buffered <= distance {
		if p.buffered > 0 {
			last := p.lookahead[p.buffered-1]
			if last.Type == token.EOF {
				return last, nil
			}
		}

		next, err := p.source.NextToken()
		if err != nil {
			return token.Token{}, err
		}
		p.lookahead[p.buffered] = next
		p.buffered++
	}
	return p.lookahead[distance], nil
}

// advance consumes the next unread token and leaves EOF buffered.
func (p *Parser) advance() (token.Token, error) {
	next, err := p.peek(0)
	if err != nil {
		return token.Token{}, err
	}
	if next.Type == token.EOF {
		return next, nil
	}

	if p.buffered == 2 {
		p.lookahead[0] = p.lookahead[1]
	}
	p.buffered--
	p.lookahead[p.buffered] = token.Token{}
	return next, nil
}

func (p *Parser) check(kind token.Type) (bool, error) {
	next, err := p.peek(0)
	if err != nil {
		return false, err
	}
	if kind == next.Type {
		return true, nil
	}
	return false, nil
}

func (p *Parser) match(kind token.Type) (bool, error) {
	typeCheck, err := p.check(kind)
	if err != nil {
		return false, err
	}
	if !typeCheck {
		return false, nil
	}
	_, err = p.advance()
	if err != nil {
		return false, err
	}
	return true, nil
}

// expect consumes a token of the requested kind or reports a syntax error.
func (p *Parser) expect(kind token.Type) (token.Token, error) {
	next, err := p.peek(0)
	if err != nil {
		return token.Token{}, err
	}
	if next.Type == kind {
		return p.advance()
	}
	return token.Token{}, syntaxError(next, "", kind)
}

func syntaxError(unexpected token.Token, message string, expected ...token.Type) *diagnostic.Error {
	return &diagnostic.Error{
		Category:   diagnostic.Syntax,
		Span:       unexpected.Span,
		Unexpected: &unexpected,
		Expected:   slices.Clone(expected),
		Message:    message,
	}
}
