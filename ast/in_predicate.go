package ast

type InPredicate struct {
	BaseNode
	Operand Expression
	Values  []Expression
	Negated bool
}

func (*InPredicate) expressionNode() {}
