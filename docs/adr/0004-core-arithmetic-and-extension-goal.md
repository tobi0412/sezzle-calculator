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
- The first milestone covered core arithmetic. Later decisions added
  [percentages](0037-relative-percentages.md), [powers](0038-power-precedence-and-grouping.md)
  and [roots](0039-square-root-entry.md).
- Model the domain with future operation additions in mind, aiming to keep
  unrelated arithmetic behavior and implementations independent.

## Consequences

The subsequent [ADR 0005](0005-separate-domain-responsibilities.md) translates
the extension goal into explicit expression types and responsibilities, allowing
local parser and dispatch changes. It does not require registration-only
extension.

The [domain model](../domain-model.md) records the combined precedence rules.

## Related decisions and implementation

[ADR 0020](0020-tokenizer-and-pratt-parser.md) describes the parser. [ADR 0041](0041-rational-arithmetic.md) defines numeric precision.
