package ast

type SelectItem struct {
	BaseNode
	Expr  Expression
	Alias *Identifier
}
