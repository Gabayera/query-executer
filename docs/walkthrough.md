# From SQL text to an expression tree

Follow this expression through the tokenizer, parser and AST constructors
implemented through Task 9.5. The [architecture guide](architecture.md)
describes the surrounding packages.

```sql
-t."名" + 2 * 3
```

The expression contains a qualified column, a unary minus and two binary
operators. The quoted name also shows why the scanner tracks both bytes
and character columns. We will see why the result groups as
`(-t."名") + (2 * 3)`.

## 1. Initialize the tokenizer

The input is a Go string. This snippet shows how a test in package
`parser` starts the trace. The expression method is private to that package.

```go
input := `-t."名" + 2 * 3`
source := lexer.New(input)
p := New(source)
expr, err := p.parseExpression(0)
```

[lexer.New](../lexer/lexer.go) stores the string and calls
`token.StartPosition()`. The cursor starts at byte 0, line 1, column 1.
[New](../parser/parser.go) stores the source and leaves the parser buffer
empty. The first call to `NextToken` happens inside the parser's first
`peek(0)`. The table below collects the calls in order so you can inspect
the tokenizer separately. Running a separate token loop on the same source
before parsing would leave it at EOF.

## 2. Generate tokens on demand

Each `NextToken()` begins with [skipTrivia](../lexer/comment.go), which
calls `skipWhitespace` and checks for comment openers. Then `currentRune`
reads the rune and its byte width. Width zero leads to `eofToken`.
Otherwise `checkUTF8` checks the encoding and the lexer chooses a scanner.
Each scanner uses `advanceRune` to move and `tokenFrom` to capture the
original spelling and span.

All positions are on line 1. Both ranges below exclude the end. The
right-hand column records the function that finishes each request.

| Call | Kind | Lexeme | Byte range | Column range | Scanner |
| ---: | --- | --- | --- | --- | --- |
| 1 | Minus | `-` | [0, 1) | [1, 2) | scanSymbol |
| 2 | Identifier | `t` | [1, 2) | [2, 3) | scanIdentifier |
| 3 | Dot | `.` | [2, 3) | [3, 4) | scanSymbol |
| 4 | QuotedIdentifier | `"名"` | [3, 8) | [4, 7) | scanQuoted |
| 5 | Plus | `+` | [9, 10) | [8, 9) | scanSymbol |
| 6 | Number | `2` | [11, 12) | [10, 11) | scanNumber |
| 7 | Star | `*` | [13, 14) | [12, 13) | scanSymbol |
| 8 | Number | `3` | [15, 16) | [14, 15) | scanNumber |
| 9 | EOF | empty | [16, 16) | [15, 15) | eofToken |

### What happens inside each scan?

1. **Minus.** `skipTrivia` sees a dash and uses `peekRune` to look for a
   second dash. It sees `t`, so [scanSymbol](../lexer/operator.go) consumes
   one dash. The parser will decide its grammatical role.
2. **Name.** `isIdentifierStart('t')` succeeds. [scanIdentifier](../lexer/identifier.go)
   consumes the letter. `isIdentifierContinue('.')` fails, leaving the dot
   for the next call. `token.LookupKeyword("t")` finds no keyword and
   returns `token.Identifier`.
3. **Dot.** `NextToken` peeks past the dot. The next rune is a double
   quote, so the dot goes to `scanSymbol`. A digit here would instead
   start a decimal such as `.5`.
4. **Quoted name.** [scanQuoted](../lexer/literal.go) consumes the opening
   quote, checks the text with `checkTextRune` and advances over `名`.
   The next quote closes the name because another quote does not follow.
   The two delimiters occupy one byte each and `名` occupies three.
   The cursor moves five bytes and three columns. The lexeme still contains
   both quotes.
5. **Plus.** `skipWhitespace` moves past the space at byte 8. `scanSymbol`
   emits `Plus` starting at byte 9.
6. **First number.** After the next space, `isASCIIDigit` selects
   `scanNumber`. Its `skipDigits` loop consumes `2`. The following space
   ends the number because there is no decimal point or exponent.
7. **Star.** The lexer skips the space and `scanSymbol` emits `Star`.
8. **Second number.** The lexer skips the last space. `scanNumber` consumes
   `3` and reaches byte 16.
9. **End.** `currentRune` returns width zero. The EOF token has an empty
   lexeme and starts and ends at byte 16.

## 3. Parse the tokens and construct nodes

Keep the [Pratt loop](../parser/expression.go) and
[binding powers](../parser/binding_power.go) open while following the calls.
Each invocation owns its own `left` variable. All invocations share one
parser and one unread-token buffer.

### Step A — Enter the outer expression

`parseExpression(0)` calls `parsePrefix()`, which calls `peek(0)`. The
buffer is empty, so the parser requests token 1. `prefixBindingPower(Minus)`
returns `(70, true)`. `advance()` retrieves the buffered minus through
`peek(0)` and removes it. The parser maps it to `ast.UnaryMinus` and calls
`parseExpression(70)` for the operand. The unary node must wait for its child.

### Step B — Build the column reference

1. The inner `parsePrefix` peeks at token 2, `t`. It has no prefix power.
   The identifier branch calls [parseColumnReference](../parser/identifier.go).
2. `parseIdentifier` peeks again. This reads the buffered `t` without
   calling the lexer. It stores `Name = "t"`, keeps `Quoted = false`,
   copies the token span and consumes the token with `advance`.
3. `match(token.Dot)` calls `check`, which peeks at token 3. The match
   succeeds and consumes the dot. Another identifier is now required.
4. `parseIdentifier` reads token 4. It removes the outer quotes and uses
   `strings.ReplaceAll` to decode any doubled quotes. It records
   `Name = "名"`, `Quoted = true` and the original span [3, 8).
5. The next `match(token.Dot)` reads token 5, `+`. The mismatch leaves
   the plus buffered. The parser builds a `*ast.ColumnReference` with
   two ordered parts and span [1, 8).

At this point the lexer cursor is at byte 10, just after the plus. The
parser's next unread token starts at byte 9. This is how lookahead lets
one rule inspect a boundary and another rule consume it.

### Step C — Finish unary minus

The loop in `parseExpression(70)` inspects the buffered plus.
`infixBindingPower(Plus)` returns left power 50 and right power 51.
Since 50 is below 70, the call returns the column reference with the
plus still unread. The outer `parsePrefix` now constructs
`UnaryExpression{Operator: UnaryMinus, Operand: column}` spanning [0, 8).

### Step D — Parse the right side of addition

The outer loop sees the same plus with a minimum power of 0. It consumes
the plus, selects `ast.BinaryAdd` and calls `parseExpression(51)`.

- Token 6 is a number. `parsePrefix` delegates to `parseLiteral`, which
  creates a `*ast.NumberLiteral` with `Text = "2"` and span [11, 12),
  then consumes the token. This becomes the local left operand.
- Token 7 is a star with powers 60 and 61. Since 60 meets the minimum
  of 51, this call consumes the star and calls `parseExpression(61)`.
- Token 8 becomes a number node with `Text = "3"` and span [15, 16).
  The loop peeks at token 9. EOF has no infix power, so the call returns
  the number and leaves EOF buffered.

### Step E — Finish the tree

The call at 51 now has both operands. It constructs a multiplication
node covering [11, 16). Its next peek finds the buffered EOF, so it returns
the product. The call at 0 uses that product as the right child of addition.
It also sees EOF and returns the root. The parser requested EOF only once.

| Call | First operand | Reason for returning | Result |
| --- | --- | --- | --- |
| `parseExpression(70)` | Column | Plus has power 50 | Column |
| `parseExpression(61)` | 3 | EOF | Number 3 |
| `parseExpression(51)` | 2 | EOF after multiplication | Product |
| `parseExpression(0)` | Negated column | EOF after addition | Sum |

## 4. Inspect the resulting AST

The tree below shows the Go node types, fields and half-open byte ranges.
The parser has already built these nodes by the time the outer call returns.

```text
BinaryExpression  BinaryAdd                              [0, 16)
├── Left      UnaryExpression  UnaryMinus                 [0, 8)
│   └── Operand   ColumnReference                          [1, 8)
│       ├── Parts[0]   Identifier  Name="t"  Quoted=false  [1, 2)
│       └── Parts[1]   Identifier  Name="名" Quoted=true   [3, 8)
└── Right     BinaryExpression  BinaryMultiply            [11, 16)
    ├── Left      NumberLiteral  Text="2"                 [11, 12)
    └── Right     NumberLiteral  Text="3"                 [15, 16)
```

The root's `Span()` comes from its embedded `BaseNode`. Its start comes
from the unary node and its end from the product. Slicing the input by
the product's span yields `2 * 3`, including the spaces that the tokenizer
skipped. The name parts are values in a slice. The expression children
are interfaces holding pointers to concrete nodes.

## 5. Follow a failure

Remove the final space and digit to get `-t."名" + 2 *`. The star still
starts a recursive call at 61. This time `parsePrefix` sees EOF where
an operand must begin. `parseLiteral` takes its default branch and calls
`syntaxError`. The error propagates through the calls at 61, 51 and 0.
The caller receives a nil expression and this diagnostic.

```text
syntax error at line 1, column 13 (unexpected end of input, expected number or string literal or TRUE or FALSE or NULL or identifier or quoted identifier)
```

EOF is valid after a completed operand and invalid where a new one is
required. Its byte offset here is 14. The column is 13 because the input
has 12 code points, including the three-byte character `名`.

## 6. Reproduce the trace

To inspect the exact example, use this optional test in a temporary
`parser/trace_test.go` file. Run `go test ./parser -run '^TestTrace$' -v`.
In a debugger, step into `peek` and watch `p.buffered` and `p.lookahead[0]`.
Inspect `minPower` in each `parseExpression` stack frame.

```go
package parser

import (
    "testing"

    "example.com/query-executer/lexer"
)

func TestTrace(t *testing.T) {
    p := New(lexer.New(`-t."名" + 2 * 3`))
    expr, err := p.parseExpression(0)
    if err != nil {
        t.Fatal(err)
    }
    t.Logf("root %T, span %+v", expr, expr.Span())
}
```

The existing tests cover the same rules. Run them from the project root.

```sh
go test ./lexer
go test ./parser -run '^TestParseExpression(ColumnReference|Prefix|Precedence|ReportsMissingOperand)' -v
go test ./ast -run '^TestColumnReference$' -v
```
