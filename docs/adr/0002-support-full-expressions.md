# ADR 0002: Support full arithmetic expressions

- Status: Accepted
- Date: 2026-12-13

## Context

The brief requires addition, subtraction, multiplication, and division. The
user proposed expression evaluation as well as individual operation endpoints.
The interview first considered full expression input versus restricting input
to one operation at a time.

## Decision

Support full arithmetic expressions, including simple calculations such as
`2 + 3` and calculations combining operations and parentheses, such as
`2 + 3 * (4 - 1)`.

The user confirmed: "Let’s go with full expressions."

## Consequences

- Expression evaluation can serve both simple and compound calculations.
- Parsing and evaluation semantics must be specified and tested.
- An expression endpoint can cover the required arithmetic. The subsequent
  [ADR 0003](0003-use-one-calculation-api.md) selects this as the sole calculation
  API and excludes separate operation endpoints from the current scope.
- Full expressions do not imply arbitrary programming-language syntax or support
  for optional operations.

## Open details

[ADR 0004](0004-core-arithmetic-and-extension-goal.md) subsequently accepts
unary signs and defers the optional operations.
[ADR 0008](0008-precedence-and-explicit-multiplication.md) defines precedence
and associativity and requires explicit multiplication.
[ADR 0009](0009-strict-decimal-literals.md) selects strict decimal and scientific
literals. [ADR 0010](0010-single-unary-sign-and-token-spacing.md) defines
whitespace, leading zeros, and single unary signs. Numeric edge cases,
validation, resource limits, and frontend input behavior remain open.
[ADR 0006](0006-use-float64-arithmetic.md) selects float64 arithmetic. This
decision does not select a parser implementation, API route, or UI layout.
