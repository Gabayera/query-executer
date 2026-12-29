package ast 

type UnaryOperator int64

type BinaryOperator int64

const (
	UnaryInvalid UnaryOperator = iota
	UnaryPlus
	UnaryMinus
	UnaryNot
)

const (
	BinaryInvalid BinaryOperator = iota
	BinaryAdd
	BinarySubtract
	BinaryMultiply
	BinaryDivide
	BinaryEqual
	BinaryNotEqual
	BinaryLess
	BinaryLessEqual
	BinaryGreater
	BinaryGreaterEqual
	BinaryAnd
	BinaryOr
)