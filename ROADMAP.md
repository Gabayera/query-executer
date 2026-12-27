# Development Roadmap

Work on one task at a time. Review and verify each implementation before marking
its task complete. Begin the next task only with the maintainer's explicit
authorization.

| Phase | Scope |
| --- | --- |
| 0. Project initialization | 0.1 Inspect the repository, 0.2 establish the Go module, 0.3 write project docs, 0.4 establish testing conventions, 0.5 establish the progress tracker |
| 1. Token foundation | 1.1 Source positions, 1.2 source spans, 1.3 token kinds, 1.4 readable token names, 1.5 token structure, 1.6 keyword registry, 1.7 keyword lookup |
| 2. Diagnostics | Error categories, structured errors, formatting, and source-aware reporting |
| 3. Lexer foundation | Scanner state and initialization, character access and lookahead, advancement, UTF-8, positions, EOF, whitespace, and basic tokens |
| 4. Lexer implementation | Identifiers, keywords, quoted identifiers, numeric and string literals, escaped quotes, operators, delimiters, comments, invalid input, and integration |
| 5. AST foundation | Base node, node interfaces, identifiers, and operator kinds |
| 6. Expression AST | Literals, column references, unary and binary expressions, function calls, wildcards, and predicates |
| 7. Statement AST | Select items, table references, SELECT statements, ordering, row limiting, joins, and subqueries |
| 8. Parser foundation | Token source, parser state, initialization, lookahead, advancement, checking, matching, expectations, and syntax errors |
| 9. Pratt expression parser | Binding powers, precedence, prefix and infix rules, literals, identifiers, grouping, operators, calls, predicates, and integration tests |
| 10. Basic SELECT | Statement dispatch, select lists, wildcards, aliases, FROM, WHERE, DISTINCT, termination, and complete-input validation |
| 11. Extended SELECT | ORDER BY, GROUP BY, HAVING, OFFSET, FETCH FIRST, joins, JOIN USING, and subqueries |
| 12. Public API and integration | Public Parse function, end-to-end tests, invalid and complex SQL fixtures, fuzzing, benchmarks, and final reviews |

Phase 12 completes the initial standard SQL subset. PostgreSQL-specific syntax
and additional statement types can be planned after that milestone.
