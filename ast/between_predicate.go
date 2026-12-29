package ast

// BetweenPredicate represents a BETWEEN or NOT BETWEEN range test.
type BetweenPredicate struct {
	BaseNode
	Operand Expression
	Lower   Expression
	Upper   Expression
	Negated bool
}

func (*BetweenPredicate) expressionNode() {}
