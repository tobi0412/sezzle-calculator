# ADR 0020: Use a tokenizer and Pratt parser

- Status: Accepted
- Date: 2026-12-13

## Context

The calculator has an explicit expression grammar, private expression trees,
and a single Calculate entry point. The interview compared recursive descent
organized by precedence level with Pratt parsing using precedence values and
prefix/infix handling. The user selected Pratt parsing.

## Decision

- Use a small tokenizer and Pratt parser inside the calculator package.
- Tokens identify the recognized syntax and retain the source information
  needed for zero-based UTF-8 syntax-error positions. Tokenization must not
  remove whitespace in a way that merges separate numeric tokens.
- Use prefix handling for numeric literals, grouped expressions, and unary
  signs and roots, postfix handling for percent, and infix handling for binary operations. Precedence values govern
  which operations bind together.
- Construct the accepted private Number, Unary, and Binary expression forms.
  Parsing does not compute arithmetic results or emit executable application
  code.
- Encode left associativity for the current binary operators, with `*` and `/`
  binding above binary `+` and `-`. A leading sign binds below `^` and above `*` and `/`.
  The postfix percent binds above `^`.
- Preserve the single-unary-sign rule explicitly. A general Pratt prefix
  mechanism must not accidentally admit direct chains such as `--3` or `+-3`.
  Parenthesized `-(-3)` and binary-minus-followed-by-unary-minus `2--3` remain valid.
- Treat exponent signs within scientific number tokens according to the literal
  grammar; they are not binary or unary operator tokens.
- Enforce parentheses depth during parsing and require complete input consumption
  before Calculate calls evaluation. Trailing tokens are syntax failures.
- Retain the finite literal conversion and standard underflow policies, and
  preserve the accepted validation-stage order.

## Consequences

Precedence metadata and prefix/infix handling remain private implementation
details. Choosing Pratt parsing does not introduce runtime operator registration,
per-operation service objects, or arithmetic callbacks in the parser.

New operators can be added with local token, precedence, parsing, and evaluation
dispatch changes after their semantics are agreed. Existing expression behavior
remains protected by tests; the parser choice does not change the extension
guarantee or public Calculate signature.

Tests must cover binding and associativity, unary restrictions, grouping,
complete-input consumption, syntax byte positions, and the boundary cases for
nesting and long flat chains.

The technique is described in the author's
[Pratt-parsing chapter](https://github.com/munificent/craftinginterpreters/blob/master/book/compiling-expressions.md).
The calculator's accepted grammar and AST/evaluation separation govern our use
of the technique, independently of that chapter's language and code generation.

## Related decisions and implementation

The [parser](../../backend/calculator/parser.go) stores token byte ranges and builds private nodes
for the [evaluator](../../backend/calculator/calculator.go).
