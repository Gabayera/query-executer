package ast

import "example.com/query-executer/token"

type BaseNode struct {
	SourceSpan token.Span
}

func (n BaseNode) Span() token.Span {
	return n.SourceSpan
}

