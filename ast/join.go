package ast

type JoinKind int

const (
	JoinInvalid JoinKind = iota
	JoinInner
	JoinLeft
	JoinRight
	JoinFull
	JoinCross
)

type Join struct {
	BaseNode
	Kind  JoinKind
	Left  TableExpression
	Right TableExpression
	On    Expression
	Using []Identifier
}

func (*Join) tableExpressionNode() {}
