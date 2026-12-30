package ast

type ExistsPredicate struct {
	BaseNode
	Query *SelectStatement
}

func (*ExistsPredicate) expressionNode() {}
