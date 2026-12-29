package ast 

type ColumnReference struct {
	BaseNode
	Parts []Identifier
}

func (*ColumnReference) expressionNode() {}
