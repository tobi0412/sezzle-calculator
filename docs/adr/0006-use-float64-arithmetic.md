# ADR 0006: Use float64 arithmetic

- Status: Accepted
- Date: 2026-12-13

## Context

The calculator needs consistent numeric semantics for operands, evaluation,
results, and tests. The interview compared standard floating-point arithmetic,
decimal arithmetic with an explicit precision policy, and exact fractions.

The user selected standard floating-point arithmetic for its simplicity.

## Decision

Use Go's `float64` for numeric values and arithmetic evaluation. Approximate
binary floating-point arithmetic is an explicit product choice. Do not introduce
a decimal or rational arithmetic implementation for the current scope.

Treat presentation formatting as a separate concern from arithmetic semantics.
The subsequent [ADR 0007](0007-separate-result-value-from-display.md) selects
JSON numbers for finite results, display rounding to at most 12 significant
digits, and retention of the full numeric value for subsequent calculations.

## Consequences

Decimal inputs are not necessarily exactly representable. For example,
evaluating `0.1 + 0.2` using float64 operands can produce
`0.30000000000000004`. Formatting that result as `0.3` would change its display,
not make the underlying calculation exact.

Tests must reflect the chosen floating-point semantics rather than assume exact
real-number arithmetic. Numeric comparison rules and specific edge cases remain
part of the forthcoming test strategy.

## Open details

- Remaining contract details and display formatting edge cases. Result/error
  envelopes are selected in [ADR 0013](0013-calculation-http-contract.md).
- Copy behavior and exact encoding of retained results into subsequent expressions.
- [ADR 0030](0030-normalize-zero-in-success-responses.md) defines zero serialization and presentation.
- Public error mappings and resource limits.

[ADR 0012](0012-finite-results-and-standard-underflow.md) rejects zero divisors,
literal overflow, and non-finite intermediate results while accepting standard
float64 underflow, including rounding to zero.

Numeric literal syntax is selected in [ADR 0009](0009-strict-decimal-literals.md),
with leading-zero and whitespace rules in
[ADR 0010](0010-single-unary-sign-and-token-spacing.md).
