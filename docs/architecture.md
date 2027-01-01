# SQL parser architecture

This guide describes the implementation through [Task 9.5](../PROGRESS.md).
For a call-by-call example, follow the [expression walkthrough](walkthrough.md).

The project converts SQL text into a typed Go abstract syntax tree (AST).
The working path today parses an expression. The lexer recognizes a broader
SQL vocabulary, and the AST already defines SELECT statements and clauses.
The [roadmap](../ROADMAP.md) schedules recursive-descent statement parsing
and the public `sqlparser.Parse(query string) (ast.Statement, error)` entry
point for later phases. The project scope ends at tree construction.

## 1. Data flow and package boundaries

```text
SQL string
    │ lexer.New(input)
    ▼
*lexer.Lexer  ── NextToken() ──► token.Token ──► *parser.Parser
    │                                             │
    │ lexical error                  syntax error │ parseExpression(0)
    └────────────► *diagnostic.Error ◄─────────────┤
                                                  ▼
                                            ast.Expression
```

The arrows show data flow. Control flows in the opposite direction when
the parser needs input. It calls the token source only when its lookahead
buffer lacks the requested token. It constructs nodes as grammar rules
succeed. There is no separate pass that translates a token slice into a tree.

| Package | Internal imports | Responsibility |
| --- | --- | --- |
| [token](../token/token.go) | None | Token kinds, source text, positions, spans and keyword classification |
| [diagnostic](../diagnostic/error.go) | token | Structured lexical and syntax errors, plus display formatting |
| [lexer](../lexer/lexer.go) | token, diagnostic | Decode UTF-8 and produce one token per request |
| [ast](../ast/node.go) | token | Represent syntax and retain its source locations |
| [parser](../parser/parser.go) | token, ast, diagnostic | Read tokens, enforce grammar and construct nodes |
| sqlparser (planned) | lexer, parser, ast | Connect the stages and validate one complete statement |

The parser declares its own [TokenSource](../parser/token_source.go).

```go
type TokenSource interface {
    NextToken() (token.Token, error)
}
```

Go checks this interface structurally. A `*lexer.Lexer` satisfies it through
its method set. Tests can supply a sequence of tokens or inject an error at
a specific read. Production parser code has no dependency on the lexer package.

## 2. Tokens and source coordinates

A [token.Token](../token/token.go) holds a `Type`, a `Lexeme` and a `Span`.
[Type](../token/type.go) is an integer type with `iota` constants. Its zero
value is `Illegal`. The distinct `EOF` kind marks normal completion.
`Type.String()` gives diagnostics a readable name. The lexeme preserves
spelling, so `!=` and `<>` share the kind `NotEqual` while retaining different text.

[Position and Span](../token/position.go) track two coordinate systems.

- `Offset` counts bytes from zero. The original source range is
  `input[span.Start.Offset:span.End.Offset]`.
- `Line` and `Column` start at one. A column counts a Unicode code point.
  A tab advances one column. LF increments the line and resets the column
  to one. In CRLF, only LF advances the line.
- Spans include the start and exclude the end. EOF has equal endpoints.
  `Span.IsValid()` checks valid positions and nondecreasing byte offsets.

A decoded name or string can be shorter than its spelling. Nodes retain
the token's original span so a diagnostic can still highlight the quotes.

## 3. Tokenizer

[lexer.New](../lexer/lexer.go) stores the input string and initializes the
cursor with `token.StartPosition()`. Scanning starts on the first call to
`(*Lexer).NextToken() (token.Token, error)`.

### Cursor operations

`currentRune` decodes the rune at the current byte offset with
`utf8.DecodeRuneInString`. Width zero signals EOF. `peekRune` decodes the
following rune without moving. `advanceRune` moves by the decoded byte width
and updates line and column. `checkUTF8` detects `utf8.RuneError` with width
one, so a valid encoded replacement character remains distinguishable from
a malformed byte. Inside quotes and comments, `checkTextRune` also rejects NUL.

### Dispatch for one token

1. [skipTrivia](../lexer/comment.go) alternates ASCII whitespace removal
   with comment handling. `skipLineComment` scans from `--` to LF or EOF.
   `skipBlockComment` counts nested openers and closers with an integer depth.
   Trivia advances the cursor without emitting tokens.
2. `NextToken` reads the current rune, handles EOF, checks UTF-8 and selects
   a scanner using the rules below.
3. The scanner remembers its starting position and consumes the token.
   `tokenFrom` slices the input using the start and current offsets and
   records both positions. `eofToken` produces an empty lexeme at the
   current position. Repeated EOF reads are stable.

| Starting input | Scanner | Decision |
| --- | --- | --- |
| Unicode letter or underscore | [scanIdentifier](../lexer/identifier.go) | Accept further letters, underscores, Unicode digits and combining marks. [LookupKeyword](../token/keyword.go) checks the complete ASCII spelling in uppercase. Non-ASCII names remain identifiers. |
| Single or double quote | [scanQuoted](../lexer/literal.go) | Single quotes delimit strings. Double quotes delimit identifiers. A doubled delimiter belongs to the contents. The lexer retains both delimiters and escape spelling. |
| ASCII digit or dot followed by a digit | [scanNumber](../lexer/literal.go) | Consume digits, an optional decimal point and an optional exponent. An exponent accepts a sign and requires digits. A leading arithmetic sign is a separate token. |
| Operators and delimiters | [scanSymbol](../lexer/operator.go) | Recognize punctuation and arithmetic symbols. Look ahead for two-character comparison operators. A dot outside a number can separate name components. |

## 4. Parser state and grammar

[parser.New](../parser/parser.go) stores the source. The initial buffer is
empty. The fixed array `lookahead [2]token.Token` and integer `buffered`
describe up to two unread tokens. A lexer cursor can be ahead of the parser
because looking at a token reads it from the source before consuming it.

| Operation | Effect on the unread stream |
| --- | --- |
| `peek(0)`, `peek(1)` | Fill the requested slot lazily. Return an earlier EOF if encountered. Keep the token buffered. |
| `advance()` | Return the first token, shift a second token forward if present, and clear the vacated slot. Keep EOF buffered. |
| `check(kind)` | Compare the first token's type without consuming it. |
| `match(kind)` | Use `check` and consume only on success. A mismatch returns false. |
| `expect(kind)` | Consume a required token or report a syntax error at the unread token. |

### Pratt expression parsing

[parseExpression(minPower)](../parser/expression.go) builds a left operand
with `parsePrefix`, then repeatedly inspects the next token. It returns the
current tree when the token has no infix rule, its left power is below
`minPower`, or the operator lacks an implemented infix handler. The stopping
token stays unread. An expression caller can therefore handle a following
comma or closing parenthesis. Successful expression parsing alone does
not establish that all input was consumed.

| Operator | Power | Current handler |
| --- | ---: | --- |
| OR | 10 | Binding table only |
| AND | 20 | Binding table only |
| Prefix NOT | 30 | Unary expression |
| Comparisons, IS, LIKE, IN, BETWEEN | 40 | Binding table only |
| Infix + and - | 50 | Addition and subtraction |
| Infix * and / | 60 | Multiplication and division |
| Prefix + and - | 70 | Unary signs |

[Binding powers](../parser/binding_power.go) govern how much input each
recursive call may consume. For an arithmetic infix operator of power
`L`, the parser consumes it and parses the right operand at `L + 1`.
In `8 - 3 - 2` the first right operand has a minimum of 51. The second
minus has power 50, so control returns to the outer loop. It builds
`(8 - 3) - 2`. A multiplication at 60 would have stayed inside that call.

`parsePrefix` chooses one of three paths.

- **Unary operator.** Consume the operator, map it to an `ast.UnaryOperator`,
  and parse its operand at the prefix power. Each nested prefix consumes
  a token before recurring. The same minus token denotes subtraction when
  it appears after a left operand.
- **Name.** [parseColumnReference](../parser/identifier.go) reads one
  `parseIdentifier` result followed by zero or more dot-and-name pairs.
  Each dot commits the parser to another name. Quoted components preserve
  case, lose one pair of delimiters and decode doubled double quotes.
- **Literal.** `parseLiteral` uses the peeked token to build a numeric,
  string, Boolean or NULL node and advances once. It preserves numeric
  text, decodes doubled single quotes in strings and uses the keyword kind
  for Booleans. An unsupported start produces a syntax diagnostic.

## 5. AST representation

[BaseNode](../ast/node.go) embeds a source span in each concrete node
through its `SourceSpan` field. Its value-receiver `Span()` method is
promoted by embedding. The `Node` interface requires that method.
`Expression`, `Statement` and `TableExpression` each add a private marker
method implemented on the corresponding concrete pointer types. This lets
Go check the category of a child when a parent is constructed.

| Node | Data and span construction |
| --- | --- |
| NumberLiteral, StringLiteral, BooleanLiteral, NullLiteral | One original token span. Numbers store `Text`, strings and Booleans store `Value`, and NULL is represented by the node type. |
| [ColumnReference](../ast/column_reference.go) | `Parts []Identifier` stores ordered name values, each with its own span, `Name` and `Quoted`. The reference covers the first start through the last end. |
| [UnaryExpression](../ast/unary_expression.go) | `Operator` and `Operand`. The span begins at the prefix token and ends at the operand's end. |
| [BinaryExpression](../ast/binary_expression.go) | `Left`, `Operator` and `Right`. The span extends from the left child's start through the right child's end. |

[Operator types](../ast/operator.go) distinguish grammatical roles such as
`UnaryMinus` and `BinarySubtract`. The AST records the expression's structure.
For example, the result of parsing `2 * 3` retains both literals and a
multiplication node.

### Types available for later grammar rules

- [SelectStatement](../ast/select_statement.go) contains `Distinct`, a list
  of select items, table expressions, filtering, grouping, ordering and
  optional row limits. A select item pairs an expression with an optional
  `*Identifier` alias.
- Named tables, derived tables and [joins](../ast/join.go) implement
  `TableExpression`. A join stores its kind, left and right sources, an
  `On` expression and a `Using` identifier slice.
- Function calls and wildcards have dedicated types. Predicates store
  grammar-specific children, such as lower and upper bounds for BETWEEN.
  [InPredicate](../ast/in_predicate.go) can hold a value list or a query.
  Derived tables, scalar subqueries and EXISTS also refer to SELECT nodes.

These types define what the tree can represent. The expression handlers
in section 4 describe what the current parser can construct from text.

## 6. Failure behavior and resource use

A [diagnostic.Error](../diagnostic/error.go) carries a category, message
and span. Lexical errors originate in the scanner. The parser passes source
errors up the call stack. `syntaxError` records the unexpected token and
clones the expected kinds with `slices.Clone`. `Error()` renders the start
line and column when valid, followed by available message and token details.
Parsing stops at the first error. A failed expression returns a nil interface.

For the current grammar, scanning and parsing take linear time in the
consumed input size. The lexer retains the input string, and token lexemes
can share its backing storage. The lookahead buffer has constant capacity.
The AST grows with the number of nodes and name components. Recursive
prefix chains also use stack space proportional to their nesting depth.
