package ast

type UnaryExpression struct {
	BaseNode
	Operator UnaryOperator
	Operand  Expression
}

func (*UnaryExpression) expressionNode() {}
