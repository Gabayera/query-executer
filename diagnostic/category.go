package diagnostic

type Category int

const (
	Unknown Category = iota
	Lexical
	Syntax
)
