# Project Progress

## Current Status

- Phase 1 — Token foundation complete.
- Phase 2 — Diagnostics complete.
- Phase 3 — Lexer foundation complete.
- Phase 4 — Lexer implementation complete.
- Phase 5 — AST foundation implemented and tested. Formatting is pending in
  `ast/operator.go`.
- Phase 6 — Expression AST implemented and tested. Formatting follow-ups are
  listed below.
- Phase 7 — Statement AST implemented and tested. Formatting follow-ups are
  listed below.
- Phase 8 — Parser foundation complete.
- Phase 9 — Pratt expression parser.
- Task 9.3 — Prefix and infix rules complete.
- Task 9.4 — Remaining literal categories complete.
- Task 9.5 — Identifiers and column references complete.

## Completed

- [x] 0.1 Inspect the existing repository.
- [x] 0.2 Establish the Go module.
- [x] 0.3 Establish project documentation.
- [x] 0.4 Establish testing conventions.
- [x] 0.5 Establish the progress tracker.
- [x] 1.1 Source positions.
- [x] 1.2 Source spans.
- [x] 1.3 Token type enumeration.
- [x] 1.4 Human-readable token names.
- [x] 1.5 Token structure.
- [x] 1.6 SQL keyword registry.
- [x] 1.7 Keyword lookup.
- [x] 2.1 Error categories.
- [x] 2.2 Structured error representation.
- [x] 2.3 Error formatting.
- [x] 2.4 Source-aware error reporting.
- [x] 3.1 Lexer state.
- [x] 3.2 Lexer initialization.
- [x] 3.3 Current character access.
- [x] 3.4 Character lookahead.
- [x] 3.5 Character advancement.
- [x] 3.6 UTF-8 handling.
- [x] 3.7 Position tracking.
- [x] 3.8 End-of-input handling.
- [x] 3.9 Whitespace handling.
- [x] 3.10 Basic token generation.
- [x] 4.1 Unquoted identifiers.
- [x] 4.2 Keywords.
- [x] 4.3 Quoted identifiers.
- [x] 4.4 Integer literals.
- [x] 4.5 Decimal literals.
- [x] 4.6 Scientific notation.
- [x] 4.7 String literals.
- [x] 4.8 Escaped quotes.
- [x] 4.9 Arithmetic operators.
- [x] 4.10 Comparison operators.
- [x] 4.11 Delimiters.
- [x] 4.12 Single-line comments.
- [x] 4.13 Block comments.
- [x] 4.14 Invalid input handling.
- [x] 4.15 Lexer integration.
- [x] 5.1 Base node.
- [x] 5.2 Node interface.
- [x] 5.3 Statement interface.
- [x] 5.4 Expression interface.
- [x] 5.5 Table expression interface.
- [x] 5.6 Identifier node.
- [x] 5.7 Operator kinds (formatting follow-up below).
- [x] 6.1 Numeric literal.
- [x] 6.2 String literal (formatting follow-up below).
- [x] 6.3 Boolean literal.
- [x] 6.4 NULL literal.
- [x] 6.5 Column reference (formatting follow-up below).
- [x] 6.6 Unary expression.
- [x] 6.7 Binary expression.
- [x] 6.8 Function call (formatting follow-up below).
- [x] 6.9 Wildcard.
- [x] 6.10 NULL predicate.
- [x] 6.11 BETWEEN predicate.
- [x] 6.12 IN predicate (value lists).
- [x] 6.13 LIKE predicate.
- [x] 7.1 Select item.
- [x] 7.2 Named table reference.
- [x] 7.3 Basic SELECT statement.
- [x] 7.4 ORDER BY.
- [x] 7.5 Row limiting.
- [x] 7.6 Joins.
- [x] 7.7 Derived table.
- [x] 7.8 EXISTS predicate.
- [x] 7.9 IN subquery.
- [x] 7.10 Scalar subquery (formatting follow-up below).
- [x] 7.11 GROUP BY and HAVING.
- [x] 8.1 Token source.
- [x] 8.2 Parser state.
- [x] 8.3 Parser initialization.
- [x] 8.4 Token lookahead.
- [x] 8.5 Token advancement.
- [x] 8.6 Token checking.
- [x] 8.7 Token matching.
- [x] 8.8 Token expectations.
- [x] 8.9 Syntax errors.
- [x] 9.1 Binding powers.
- [x] 9.2 Expression precedence.
- [x] 9.3 Prefix and infix rules.
- [x] 9.4 Remaining literal categories.
- [x] 9.5 Identifiers and column references.

See [Roadmap](ROADMAP.md) for subsequent phases.

## Verification

- Task 9.5 — Focused column reference and prefix error tests,
  `go test -count=1 ./...`, `go vet ./...`, and `go build ./...` passed.
  The formatting check reported only existing AST follow-ups.
- Task 9.4 — Focused literal and prefix error tests, `go test -count=1 ./...`,
  `go vet ./...`, and `go build ./...` passed. The formatting check reported
  only existing AST follow-ups.
- Task 9.3 — Focused prefix tests, `go test -count=1 ./...`, `go vet ./...`,
  and `go build ./...` passed. The formatting check reported only existing
  AST follow-ups.
- Task 9.2 — The focused precedence and binding-power tests, `go test ./...`,
  and `go vet ./...` passed. The formatting check reported only existing AST
  follow-ups.
- Task 9.1 — The focused binding-power tests, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only existing AST follow-ups.
- Task 8.9 — The focused syntax error and expectation tests, `go test ./...`,
  and `go vet ./...` passed after fixing the diagnostic message. The formatting
  check reported only existing AST follow-ups.
- Task 8.8 — The focused expectation tests, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only existing AST follow-ups.
- Task 8.7 — The focused matching, checking, advancement, and lookahead tests,
  `go test ./...`, and `go vet ./...` passed. The formatting check reported only
  existing AST follow-ups.
- Task 8.6 — The focused checking, advancement, and lookahead tests,
  `go test ./...`, and `go vet ./...` passed. The formatting check reported only
  existing AST follow-ups.
- Task 8.5 — The focused advancement and lookahead tests, `go test ./...`, and
  `go vet ./...` passed. The formatting check reported only existing AST follow-ups.
- Task 8.4 — The focused lookahead tests, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only existing AST follow-ups.
- Task 8.3 — The focused initialization and state tests, `go test ./...`, and
  `go vet ./...` passed. The formatting check reported only existing AST follow-ups.
- Task 8.2 — The focused parser state test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only existing AST follow-ups.
- Task 8.1 — The focused token source test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only existing AST follow-ups.
- Task 7.11 — The focused grouping test, `go test ./...`, and `go vet ./...`
  passed. The formatting check confirmed `ast/select_statement.go` is formatted
  and reported only the other existing follow-ups.
- Task 7.10 — The focused scalar subquery test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported a missing final newline in
  `ast/scalar_subquery.go` and the existing follow-ups.
- Task 7.9 — The focused IN tests, `go test ./...`, and `go vet ./...` passed.
  The formatting check reported only the existing follow-ups.
- Task 7.8 — The focused EXISTS predicate test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only the existing follow-ups.
- Task 7.7 — The focused derived table test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only the existing follow-ups.
- Task 7.6 — The focused join tests, `go test ./...`, and `go vet ./...` passed
  after adding the marker method body. The formatting check reported only the
  existing follow-ups.
- Task 7.5 — The focused row limiting test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported field alignment in
  `ast/select_statement.go` and the existing follow-ups.
- Task 7.4 — The focused ORDER BY tests, `go test ./...`, and `go vet ./...`
  passed with the corrected sort constants. After formatting
  `ast/select_statement.go`, the formatting check reported only the existing
  follow-ups in other files.
- Task 7.3 — The focused SELECT statement test, `go test ./...`, and
  `go vet ./...` passed. The formatting check reported field alignment in
  `ast/select_statement.go` and the existing follow-ups.
- Task 7.2 — The focused table reference test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only the existing follow-ups.
- Task 7.1 — The focused select item test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only the existing follow-ups.
- Task 6.13 — The focused LIKE predicate test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only the existing follow-ups.
- Task 6.12 — The focused IN predicate test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only the existing follow-ups.
- Task 6.11 — The focused BETWEEN predicate test, `go test ./...`, and
  `go vet ./...` passed. The formatting check reported only the existing
  follow-ups.
- Task 6.10 — The focused NULL predicate test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only the existing follow-ups.
- Task 6.9 — The focused wildcard test, `go test ./...`, and `go vet ./...`
  passed after correcting the exported type name. The formatting check reported
  only the existing follow-ups.
- Task 6.8 — The focused function call test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported a missing final newline in
  `ast/function_call.go` and the existing follow-ups.
- Task 6.7 — The focused binary expression test, `go test ./...`, and
  `go vet ./...` passed. The formatting check reported only the existing
  follow-ups.
- Task 6.6 — The focused unary expression test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only the existing follow-ups.
- Task 6.5 — The focused column reference test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported trailing whitespace in
  `ast/column_reference.go` and the existing follow-ups.
- Task 6.4 — The focused NULL literal test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only the existing `ast/operator.go`
  and `ast/string_literal.go` follow-ups.
- Task 6.3 — The focused boolean literal test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only the existing `ast/operator.go`
  and `ast/string_literal.go` follow-ups.
- Task 6.2 — The focused string literal test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported a missing final newline in
  `ast/string_literal.go` and the existing `ast/operator.go` follow-up.
- Task 6.1 — The focused numeric literal test, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported only the existing `ast/operator.go`
  follow-up.
- Task 5.7 — The focused operator tests, `go test ./...`, and `go vet ./...`
  passed. The formatting check reported trailing whitespace on the package
  declaration and a missing final newline in `ast/operator.go`.
- Task 5.6 — The focused identifier test, `go test ./...`, and `go vet ./...`
  passed. `gofmt -l .` reported no differences.
- Task 5.5 — The focused table expression tests, `go test ./...`, and
  `go vet ./...` passed. `gofmt -l .` reported no differences.
- Task 5.4 — The focused expression tests, `go test ./...`, and `go vet ./...`
  passed. `gofmt -l .` reported no differences.
- Task 5.3 — The focused statement tests, `go test ./...`, and `go vet ./...`
  passed. `gofmt -l .` reported no differences.
- Task 5.2 — The focused AST tests, `go test ./...`, and `go vet ./...` passed.
  `gofmt -l .` reported no differences.
- Task 5.1 — `go test ./...` and `go vet ./...` passed before the interface test
  was added. The formatting check reported a trailing blank line in `ast/node.go`.
- Phase 4 final — `go test -count=1 -cover ./...`, `go vet ./...`, and
  `go build ./...` passed. Lexer statement coverage was 99.4%.
  `gofmt -l lexer diagnostic token` reported no differences.
- Phase 3 final — `go test ./...` and `go vet ./...` passed, and formatting checks
  reported no differences before the identifier tests were added.
- Task 3.9 — `go test ./...` and `go vet ./...` passed, and formatting checks
  reported no differences before the token generation tests were added.
- Task 3.8 — `go test ./...` and `go vet ./...` passed, and formatting checks
  reported no differences before the whitespace tests were added.
- Task 3.7 — `go test ./...` and `go vet ./...` passed, and formatting checks
  reported no differences before the EOF token tests were added.
- Task 3.6 — `go test ./...` and `go vet ./...` passed, and formatting checks
  reported no differences before the position tests were added.
- Task 3.5 — Fixed the advance return width and restored non-mutating
  lookahead. `go test ./...`, `go vet ./...`, and formatting checks passed
  before the UTF-8 tests were added.
- Task 3.4 — The corrected lookahead passed `go test ./...`, `go vet ./...`,
  and formatting checks before the advancement tests were added.
- Task 3.3 — `go test ./...` and `go vet ./...` passed, and
  `gofmt -l lexer diagnostic token` reported no differences. Added doc
  comments for `Lexer` and `New` and fixed the trailing blank line.
- Task 3.2 — `go test ./...` and `go vet ./...` passed before the character
  access tests were added. `lexer/lexer.go` still has a trailing blank line
  and needs doc comments for `Lexer` and `New`.
- Task 3.1 — `go test ./...` and `go vet ./...` passed before the initialization
  tests were added. `lexer/lexer.go` still has trailing blank lines and needs
  a doc comment for `Lexer`.
- Phase 2 final — `go test ./...` and `go vet ./...` passed before the lexer
  state tests were added. `gofmt -l diagnostic token` reported no differences.
- Task 2.3 — `go test ./...` and `go vet ./...` passed before the location tests
  were added. `gofmt -l diagnostic token` reported no differences.
- Task 2.2 — `go test ./...` and `go vet ./...` passed before the formatting
  tests were added. `gofmt -l diagnostic token` reported no differences.
- Task 2.1 — `go test ./...` and `go vet ./...` passed before the representation
  tests were added. `gofmt -l diagnostic token` reported no differences.
- Phase 1 final — `go test ./...` and `go vet ./...` passed before the Phase 2
  tests were added. `gofmt -l token` reported no differences.
- Task 1.6 — `go test ./...` and `go vet ./...` passed before the lookup tests
  were added. The registry implementation and tests passed the formatting check.
- Task 1.5 — `go test ./...` and `go vet ./...` passed. The Phase 1 closeout
  added the `Token` doc comment and fixed formatting.
- Task 1.4 — `go test ./...` and `go vet ./...` passed. `gofmt -l token`
  reported no formatting differences.
- Task 1.3 — `go test ./...` and `go vet ./...` passed. `gofmt -l token`
  reported no formatting differences.
- Task 1.2 — `go test ./...` and `go vet ./...` passed before the enumeration
  tests were added. `gofmt -l` reported no position or span formatting differences.
- Task 1.1 — `go test ./...` and `go vet ./...` passed. `gofmt -l` reported
  no differences in the position implementation or tests.
- `go list -m` verified the active module. Its Go directive is `1.27.0`.
- `go build ./...` exited successfully with a warning that no packages matched.
- `go test ./...` and `go vet ./...` exited with no packages to check. No tests
  ran in Phase 0.

## Decisions and Open Items

- Format `ast/scalar_subquery.go` to add a final newline.
- Format `ast/function_call.go` to add a final newline.
- Format `ast/column_reference.go` to remove trailing whitespace from the package
  declaration.
- Format `ast/string_literal.go` to add a final newline.
- Format `ast/operator.go` to remove trailing whitespace from the package
  declaration and add a final newline.
- The parser uses a handwritten UTF-8 lexer, a lazy token stream, recursive
  descent for statements, and Pratt parsing for expressions. The AST uses native
  Go types. See [Architecture](ARCHITECTURE.md).
- `example.com/query-executer` is provisional. The workspace has no usable Git
  metadata to establish a canonical path.
- The initial Go baseline matches the installed Go 1.27.0 toolchain. Compatibility
  with earlier versions has not been evaluated.
