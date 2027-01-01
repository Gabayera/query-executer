package parser

import (
	"strings"

	"example.com/query-executer/ast"
	"example.com/query-executer/token"
)

// parseIdentifier consumes one unquoted or quoted name component.
func (p *Parser) parseIdentifier() (ast.Identifier, error) {
	next, err := p.peek(0)
	if err != nil {
		return ast.Identifier{}, err
	}

	id := ast.Identifier{BaseNode: ast.BaseNode{SourceSpan: next.Span}}
	switch next.Type {
	case token.Identifier:
		id.Name = next.Lexeme
	case token.QuotedIdentifier:
		id.Quoted = true
		id.Name = strings.ReplaceAll(next.Lexeme[1:len(next.Lexeme)-1], `""`, `"`)
	default:
		return ast.Identifier{}, syntaxError(next, "", token.Identifier, token.QuotedIdentifier)
	}

	if _, err := p.advance(); err != nil {
		return ast.Identifier{}, err
	}
	return id, nil
}

// parseColumnReference consumes an identifier followed by dot-separated components.
func (p *Parser) parseColumnReference() (*ast.ColumnReference, error) {
	first, err := p.parseIdentifier()
	if err != nil {
		return nil, err
	}
	parts := []ast.Identifier{first}
	for {
		dot, err := p.match(token.Dot)
		if err != nil {
			return nil, err
		}
		if !dot {
			break
		}

		part, err := p.parseIdentifier()
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}

	return &ast.ColumnReference{
		BaseNode: ast.BaseNode{SourceSpan: token.Span{
			Start: first.Span().Start,
			End:   parts[len(parts)-1].Span().End,
		}},
		Parts: parts,
	}, nil
}
