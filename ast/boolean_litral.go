package ast

type BooleanLiteral struct {
	BaseNode
	Value bool
}

func (*BooleanLiteral) expressionNode() {}
