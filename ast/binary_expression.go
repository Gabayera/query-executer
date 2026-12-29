package ast

type BinaryExpression struct {
	BaseNode
	Operator BinaryOperator
	Left     Expression
	Right    Expression
}

func (*BinaryExpression) expressionNode() {}
