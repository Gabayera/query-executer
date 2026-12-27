package diagnostic_test

import (
	"testing"

	"example.com/query-executer/diagnostic"
)

func TestCategoryZeroValue(t *testing.T) {
	var zero diagnostic.Category
	if zero != diagnostic.Unknown {
		t.Errorf("zero Category = %d, want Unknown (%d)", zero, diagnostic.Unknown)
	}
}

func TestCategoriesAreDistinct(t *testing.T) {
	if diagnostic.Lexical == diagnostic.Unknown ||
		diagnostic.Syntax == diagnostic.Unknown ||
		diagnostic.Lexical == diagnostic.Syntax {
		t.Errorf("categories must be distinct: Unknown=%d, Lexical=%d, Syntax=%d",
			diagnostic.Unknown, diagnostic.Lexical, diagnostic.Syntax)
	}
}
