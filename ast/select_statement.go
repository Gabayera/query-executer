package ast

type SelectStatement struct {
	BaseNode
	Distinct   bool
	Items      []SelectItem
	From       []TableExpression
	Where      Expression
	OrderBy    []OrderByItem
	Offset     *OffsetClause
	FetchFirst *FetchFirstClause
	GroupBy    []Expression
	Having     Expression
}

func (*SelectStatement) statementNode() {}
