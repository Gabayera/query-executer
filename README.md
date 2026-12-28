# Query Executer

This project builds a SQL parser from scratch in Go. The parser will convert one
SQL statement into a typed abstract syntax tree (AST). The first milestone is a
standard SQL subset centered on `SELECT`. PostgreSQL support is a future extension.

The tokenizer is available now. Construct it with `lexer.New(query)` and call
`NextToken()` until it returns `token.EOF` or a lexical error.

## Getting started

Install Go 1.27.0 or later. The module path `example.com/query-executer` is
provisional until the canonical repository path is known. The project currently
uses only the Go standard library.

Run `go list -m` from the root to verify the module. Once Go packages are present,
run `go test ./...` for tests, `go vet ./...` for static checks, and
`go build ./...` to compile the packages. There is no runnable program in Phase 0.

## Project guide

- [Architecture](ARCHITECTURE.md) defines package responsibilities and parser contracts.
- [Roadmap](ROADMAP.md) lists the phases in order.
- [Progress](PROGRESS.md) records the current task and verification results.
- [Repository guidelines](AGENTS.md) describe contributions and testing.
