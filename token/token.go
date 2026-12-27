package token

// Token records a token kind, its exact source text, and its source range.
// The zero value represents an unset token.
type Token struct {
	Type   Type
	Lexeme string
	Span   Span
}
