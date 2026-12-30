package ast

type InPredicate struct {
	BaseNode
	Operand Expression
	Values  []Expression
	Negated bool
	Query   *SelectStatement
}

func (*InPredicate) expressionNode() {}
