package ast

type DerivedTable struct {
	BaseNode
	Query *SelectStatement
	Alias *Identifier
}

func (*DerivedTable) tableExpressionNode() {}
