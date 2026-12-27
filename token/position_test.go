package token

import "testing"

func TestPositionStart(t *testing.T) {
	want := Position{Offset: 0, Line: 1, Column: 1}
	if got := StartPosition(); got != want {
		t.Errorf("StartPosition() = %+v, want %+v", got, want)
	}
}

func TestPositionIsValid(t *testing.T) {
	tests := []struct {
		name string
		pos  Position
		want bool
	}{
		{name: "start", pos: Position{Offset: 0, Line: 1, Column: 1}, want: true},
		{name: "after multibyte rune", pos: Position{Offset: 2, Line: 1, Column: 2}, want: true},
		{name: "start of second line", pos: Position{Offset: 3, Line: 2, Column: 1}, want: true},
		{name: "zero value", pos: Position{}, want: false},
		{name: "negative offset", pos: Position{Offset: -1, Line: 1, Column: 2}, want: false},
		{name: "zero line", pos: Position{Offset: 3, Line: 0, Column: 2}, want: false},
		{name: "negative line", pos: Position{Offset: 3, Line: -1, Column: 2}, want: false},
		{name: "zero column", pos: Position{Offset: 3, Line: 2, Column: 0}, want: false},
		{name: "negative column", pos: Position{Offset: 3, Line: 2, Column: -1}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.pos.IsValid(); got != tt.want {
				t.Errorf("Position%+v.IsValid() = %t, want %t", tt.pos, got, tt.want)
			}
		})
	}
}

func TestSpanIsValid(t *testing.T) {
	first := Position{Offset: 0, Line: 1, Column: 1}
	afterRune := Position{Offset: 2, Line: 1, Column: 2}
	nextLine := Position{Offset: 3, Line: 2, Column: 1}
	invalidColumn := Position{Offset: 4, Line: 2, Column: 0}
	invalidLine := Position{Offset: 1, Line: 0, Column: 1}

	tests := []struct {
		name string
		span Span
		want bool
	}{
		{name: "multibyte rune", span: Span{Start: first, End: afterRune}, want: true},
		{name: "crosses a newline", span: Span{Start: afterRune, End: nextLine}, want: true},
		{name: "empty at input start", span: Span{Start: first, End: first}, want: true},
		{name: "empty at a later point", span: Span{Start: nextLine, End: nextLine}, want: true},
		{name: "reversed offsets", span: Span{Start: nextLine, End: afterRune}, want: false},
		{name: "invalid start with ordered offsets", span: Span{Start: invalidLine, End: nextLine}, want: false},
		{name: "invalid end with ordered offsets", span: Span{Start: afterRune, End: invalidColumn}, want: false},
		{name: "zero value", span: Span{}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.span.IsValid(); got != tt.want {
				t.Errorf("Span%+v.IsValid() = %t, want %t", tt.span, got, tt.want)
			}
		})
	}
}
