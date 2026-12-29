package ast

type FunctionCall struct {
	BaseNode
	Name Identifier
	Args []Expression
}

func (*FunctionCall) expressionNode() {}