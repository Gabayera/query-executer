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
buffer. The lexer exposes `New(input string) *Lexer` and
`(*Lexer).NextToken() (token.Token, error)`. These contracts let parser tests
supply token streams directly and keep the AST independent of the scanner.

## Lexer contract

`NextToken` returns one token per call and skips ASCII whitespace, `--` line
comments, and nested `/* ... */` block comments. LF ends a line. CRLF counts
as one line break, and a tab counts as one column. Repeated calls at EOF return
the same token with an empty lexeme and a zero-width span.

- Unquoted identifiers begin with a Unicode letter or underscore. Subsequent
  runes may also be Unicode decimal digits or combining marks. Keyword matching
  folds ASCII case and preserves the original lexeme.
- Single quotes delimit strings and double quotes delimit identifiers. Doubling
  the delimiter escapes it. Lexemes retain the delimiters and escape spelling.
- Numeric literals use ASCII digits and allow a decimal point and a signed
  exponent. Both `.5` and `5.` are accepted. An exponent requires at least one
  digit, and leading arithmetic signs are separate tokens.
- The scanner recognizes the basic delimiters and arithmetic and comparison
  operators. Both `<>` and `!=` produce `NotEqual`, preserving their spelling.

On a lexical failure, `NextToken` returns a zero token and a structured
`*diagnostic.Error`. Malformed UTF-8 is reported at the offending byte.
Unterminated quotes and block comments span from the opening delimiter to EOF.

## Data and errors

A position has a zero-based byte offset and one-based line and column numbers.
Columns count Unicode code points. A span includes its start and excludes its
end. Tokens preserve original lexemes, and numeric AST nodes preserve the source
text to retain precision.

Nodes share locations through an embedded `BaseNode`. Marker methods distinguish
statement, expression, and table expression interfaces. An `Identifier` represents
one name component. Its `Name` preserves case and holds the decoded name, its
`Quoted` flag records whether the name was delimited, and its span covers the
original token. Use separate `UnaryOperator` and `BinaryOperator` types for AST
operators. The parser chooses the kind from the token and its grammatical role,
such as unary sign or binary addition for `+`. Use native Go values in structural
AST tests.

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
