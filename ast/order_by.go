package ast

type SortDirection int

const (
	SortDefault SortDirection = iota
	SortAscending
	SortDescending
)

type OrderByItem struct {
	BaseNode
	Expr      Expression
	Direction SortDirection
}
