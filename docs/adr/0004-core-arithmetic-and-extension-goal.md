# ADR 0004: Start with core arithmetic and preserve independent operations

- Status: Accepted
- Date: 2026-12-13

## Context

The expression language needs a defined initial scope. The brief requires four
arithmetic operations and makes exponentiation, square root, and percentage
optional. The user selected core arithmetic while asking for a domain model
that allows later additions without affecting other operations.

## Decision

- Support binary addition, subtraction, multiplication, and division using
  `+`, `-`, `*`, and `/`.
- Support parentheses and unary `+` and `-`, including expressions such as
  `-3`, `2 * -3`, and `-(2 + 3)`.
- Defer exponentiation, square root, and percentage.
- Model the domain with future operation additions in mind, aiming to keep
  unrelated arithmetic behavior and implementations independent.

## Consequences

The subsequent [ADR 0005](0005-separate-domain-responsibilities.md) translates
the extension goal into explicit expression types and responsibilities, allowing
local parser and dispatch changes. It does not require registration-only
extension.

Future operations can introduce syntax and semantic choices that involve the
whole expression language. For example, exponentiation needs precedence and
associativity rules; percentage can have context-free or context-dependent
meaning. These choices must be addressed when those operations are introduced.

The accepted domain model is in [domain-model.md](../domain-model.md). Concrete
Go definitions and the parser algorithm remain undecided.

## Open details

[ADR 0008](0008-precedence-and-explicit-multiplication.md) subsequently defines
precedence and associativity and requires explicit multiplication.
[ADR 0009](0009-strict-decimal-literals.md) selects strict decimal and scientific
literals. [ADR 0010](0010-single-unary-sign-and-token-spacing.md) defines single
unary signs, leading zeros, and whitespace. Numeric edge cases, detailed
validation, and frontend input behavior remain undecided.
[ADR 0006](0006-use-float64-arithmetic.md) subsequently selects float64 arithmetic.
