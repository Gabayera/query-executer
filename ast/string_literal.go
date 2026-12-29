package ast

type StringLiteral struct {
	BaseNode
	Value string
}

func (*StringLiteral) expressionNode() {}