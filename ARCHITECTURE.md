# Architecture

## Scope

Parse a standard SQL subset into an AST represented by Go structs, interfaces,
pointers, and slices. The scope ends at AST construction. Schema validation,
semantic analysis, optimization, planning, execution, database connectivity, AST
serialization, and PostgreSQL-specific syntax are outside the initial scope.

## Packages

| Package | Responsibility | Allowed internal dependencies |
| --- | --- | --- |
| `token` | Typed token kinds using `iota`, keyword lookup, lexemes, positions, and spans | None |
| `diagnostic` | Structured lexical and syntax errors | `token` |
| `lexer` | Handwritten UTF-8 scanner with lazy token delivery | `token`, `diagnostic` |
| `ast` | Statement, expression, and table nodes | `token` |
| `parser` | Recursive descent for statements and clauses, Pratt parsing for expressions | `token`, `ast`, `diagnostic` |
| `sqlparser` (module root) | Public parsing entry point | `lexer`, `parser`, `ast` |

The parser owns the small `TokenSource` interface and uses a small lookahead
buffer. The lexer will expose `New(input string) *Lexer` and
`(*Lexer).NextToken() (token.Token, error)`. These contracts let parser tests
supply token streams directly and keep the AST independent of the scanner.

## Data and errors

A position has a zero-based byte offset and one-based line and column numbers.
Columns count Unicode code points. A span includes its start and excludes its
end. Tokens preserve original lexemes, and numeric AST nodes preserve the source
text to retain precision.

Nodes share locations through an embedded `BaseNode`. Marker methods distinguish
statement, expression, and table expression interfaces. Use typed AST operators
separate from lexical token kinds. Use native Go values in structural AST tests.

Diagnostics implement Go's `error` interface and report a category, message,
and span. Syntax diagnostics can also report the unexpected token and expected
token kinds. Parsing stops at the first error.

## Parsing contract

The eventual entry point, `Parse(query string) (ast.Statement, error)`, parses one
complete statement, accepts an optional trailing semicolon, and validates that all
input was consumed. The implementation uses the Go standard library and
handwritten scanning and parsing.

Pratt binding strength increases from `OR` to `AND`, `NOT`, comparisons and
predicates, additive operators, multiplicative operators, unary signs, and
primary expressions or calls. Handle associativity explicitly. Give specialized
predicates such as `BETWEEN`, `NOT IN`, and `IS NOT NULL` dedicated grammar rules.
