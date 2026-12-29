package ast

type LikePredicate struct {
	BaseNode
	Operand Expression
	Pattern Expression
	Negated bool
}

func (*LikePredicate) expressionNode() {}
