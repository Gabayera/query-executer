package ast

type IsNullPredicate struct {
	BaseNode
	Operand Expression
	Negated bool
}

func (*IsNullPredicate) expressionNode() {}
