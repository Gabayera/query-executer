package token

import "strconv"

// Type identifies the kind of a SQL token.
type Type int

const (
	Illegal Type = iota
	EOF

	Identifier
	QuotedIdentifier
	Number
	String

	Plus
	Minus
	Star
	Slash

	Equal
	NotEqual
	Less
	LessEqual
	Greater
	GreaterEqual

	Comma
	Dot
	Semicolon
	LeftParen
	RightParen

	Select
	Distinct
	As
	From
	Where
	Group
	By
	Having
	Order
	Asc
	Desc

	Offset
	Fetch
	First
	Row
	Rows
	Only

	Join
	Inner
	Left
	Right
	Full
	Outer
	Cross
	On
	Using

	And
	Or
	Not
	True
	False
	Null
	Is
	Like
	In
	Between
	Exists
)

var typeNames = [...]string{
	Illegal:          "illegal token",
	EOF:              "end of input",
	Identifier:       "identifier",
	QuotedIdentifier: "quoted identifier",
	Number:           "number",
	String:           "string literal",

	Plus:  "+",
	Minus: "-",
	Star:  "*",
	Slash: "/",

	Equal:        "=",
	NotEqual:     "<>",
	Less:         "<",
	LessEqual:    "<=",
	Greater:      ">",
	GreaterEqual: ">=",

	Comma:      ",",
	Dot:        ".",
	Semicolon:  ";",
	LeftParen:  "(",
	RightParen: ")",

	Select:   "SELECT",
	Distinct: "DISTINCT",
	As:       "AS",
	From:     "FROM",
	Where:    "WHERE",
	Group:    "GROUP",
	By:       "BY",
	Having:   "HAVING",
	Order:    "ORDER",
	Asc:      "ASC",
	Desc:     "DESC",

	Offset: "OFFSET",
	Fetch:  "FETCH",
	First:  "FIRST",
	Row:    "ROW",
	Rows:   "ROWS",
	Only:   "ONLY",

	Join:  "JOIN",
	Inner: "INNER",
	Left:  "LEFT",
	Right: "RIGHT",
	Full:  "FULL",
	Outer: "OUTER",
	Cross: "CROSS",
	On:    "ON",
	Using: "USING",

	And:     "AND",
	Or:      "OR",
	Not:     "NOT",
	True:    "TRUE",
	False:   "FALSE",
	Null:    "NULL",
	Is:      "IS",
	Like:    "LIKE",
	In:      "IN",
	Between: "BETWEEN",
	Exists:  "EXISTS",
}

// String returns the token kind's display name for diagnostics.
func (t Type) String() string {
	if t >= 0 && int(t) < len(typeNames) && typeNames[t] != "" {
		return typeNames[t]
	}
	return "unknown token (" + strconv.Itoa(int(t)) + ")"
}
