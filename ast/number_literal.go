package ast

// NumberLiteral represents a number using its exact SQL token text.
type NumberLiteral struct {
	BaseNode
	Text string
}

func (*NumberLiteral) expressionNode() {}
