package ast

type ScalarSubquery struct {
	BaseNode
	Query *SelectStatement
}

func (*ScalarSubquery) expressionNode() {}