package ast

import "example.com/query-executer/token"

type BaseNode struct {
	SourceSpan token.Span
}

type Identifier struct {
	BaseNode
	Name   string
	Quoted bool
}

type Node interface {
	Span() token.Span
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

type TableExpression interface {
	Node
	tableExpressionNode()
}

func (n BaseNode) Span() token.Span {
	return n.SourceSpan
}
