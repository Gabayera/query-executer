# Repository Guidelines

## Project Structure

Query Executer is a Go learning project that parses a standard SQL subset into a
typed AST. Introduce the `token/`, `diagnostic/`, `lexer/`, `ast/`, and
`parser/` packages as their tasks begin. The root package will expose
`sqlparser.Parse`. Keep tests beside their packages and reusable SQL fixtures in
`testdata/valid/` and `testdata/invalid/`. See [Architecture](ARCHITECTURE.md)
for dependency rules.

## Development Commands

Use the Go version declared in `go.mod`. Run commands from the module root.

- `go list -m` verifies the active module.
- `go build ./...` compiles the packages once they exist.
- `go test ./...` runs all package tests. Use `go test ./token -run TestPosition`
  to focus on position tests once that package and test exist.
- `go vet ./...` checks packages for common mistakes.
- `gofmt -l .` lists files with formatting differences without editing them.

## Coding Style and Tests

Follow `gofmt` and idiomatic Go naming. Export identifiers needed by other
packages and keep implementation details private.

Use the standard `testing` package and name tests `TestXxx` in `*_test.go` files.
Prefer table-driven tests with descriptive subtest names when cases share an
assertion pattern. Cover normal, boundary, invalid, and Unicode inputs where
relevant. Verify source positions and compare ASTs using native Go values and type
assertions. Add regression cases for confirmed bugs. There is no numeric coverage
threshold.

## Collaboration

Read [Architecture](ARCHITECTURE.md), [Roadmap](ROADMAP.md), and
[Progress](PROGRESS.md) when resuming work. The maintainer writes, fixes, and
formats all production Go code. The assistant defines contracts, explains
algorithms, writes tests and documentation, and reviews implementations. The
assistant may check production formatting without changing files. Complete and
verify the current task, update progress, and wait for explicit authorization
before starting the next task.

## Commits and Pull Requests

Use short, imperative commit subjects such as `Define source positions`. Explain
the change in the pull request, link any related issue, and report checks and
their results. Include a small SQL example when parser behavior changes.
