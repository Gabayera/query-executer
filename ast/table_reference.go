package ast

type TableReference struct {
	BaseNode
	Parts []Identifier
	Alias *Identifier
}

func (*TableReference) tableExpressionNode() {}
