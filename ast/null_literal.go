package ast

type NullLiteral struct {
	BaseNode
}

func (*NullLiteral) expressionNode() {}
