# Project Progress

## Current Status

- Phase 1 — Token foundation complete.
- Phase 2 — Diagnostics.
- Active task — Task 2.4, Source-aware error reporting. Tests are ready and awaiting production implementation.
- Next task awaiting authorization — Phase 3, Task 3.1, Lexer state.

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

## In Progress

- [ ] 2.4 Source-aware error reporting.

See [Roadmap](ROADMAP.md) for subsequent phases.

## Verification

- Task 2.4 baseline — Location tests require `Error()` to render the start line
  and column of a valid span.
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

- The parser uses a handwritten UTF-8 lexer, a lazy token stream, recursive
  descent for statements, and Pratt parsing for expressions. The AST uses native
  Go types. See [Architecture](ARCHITECTURE.md).
- `example.com/query-executer` is provisional. The workspace has no usable Git
  metadata to establish a canonical path.
- The initial Go baseline matches the installed Go 1.27.0 toolchain. Compatibility
  with earlier versions has not been evaluated.
