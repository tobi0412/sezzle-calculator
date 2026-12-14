# ADR 0006: Use float64 arithmetic

- Status: Superseded by [ADR 0041](0041-rational-arithmetic.md).
- Date: 2026-12-13

## Context

The calculator needs consistent numeric semantics for operands, evaluation,
results, and tests. The interview compared standard floating-point arithmetic,
decimal arithmetic with an explicit precision policy, and exact fractions.

The user selected standard floating-point arithmetic for its simplicity.

## Original decision

The original evaluator used Go's `float64` throughout for simplicity.
The current evaluator keeps exact fractions for supported operations.

Treat presentation formatting as a separate concern from arithmetic semantics.
The subsequent [ADR 0007](0007-separate-result-value-from-display.md) selects
JSON numbers for finite results, display rounding to at most 12 significant
digits, and retention of the full numeric value for subsequent calculations.

## Consequences

Decimal inputs are not necessarily exactly representable. For example,
evaluating `0.1 + 0.2` using float64 operands can produce
`0.30000000000000004`. Formatting that result as `0.3` would change its display,
not make the underlying calculation exact.

## Related decisions and implementation

Use [ADR 0041](0041-rational-arithmetic.md) for current behavior and [ADR 0007](0007-separate-result-value-from-display.md) for display rounding.
