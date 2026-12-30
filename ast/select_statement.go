package ast

type SelectStatement struct {
	BaseNode
	Distinct bool
	Items    []SelectItem
	From     []TableExpression
	Where    Expression
	OrderBy  []OrderByItem
	Offset *OffsetClause
	FetchFirst *FetchFirstClause
}

func (*SelectStatement) statementNode() {}
