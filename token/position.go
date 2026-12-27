package token

type Position struct {
	Offset int
	Line   int
	Column int
}

func StartPosition() Position {
	return Position{
		Offset: 0,
		Line:   1,
		Column: 1,
	}
}

func (p Position) IsValid() bool {
	return p.Offset >= 0 && p.Line > 0 && p.Column > 0
}

// Span covers the input from Start (inclusive) to End (exclusive).
type Span struct {
	Start Position
	End   Position
}

// IsValid reports whether both endpoints are valid and ordered by byte offset.
func (s Span) IsValid() bool {
	return s.Start.IsValid() && s.End.IsValid() && s.Start.Offset <= s.End.Offset
}
