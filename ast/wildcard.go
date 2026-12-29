package ast

// Wildcard represents an asterisk with an optional qualifier.
type Wildcard struct {
	BaseNode
	Qualifier []Identifier
}

func (*Wildcard) expressionNode() {}
