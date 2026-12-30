package ast

type OffsetClause struct {
	BaseNode
	Count *NumberLiteral
}

type FetchFirstClause struct {
	BaseNode
	Count *NumberLiteral
}
