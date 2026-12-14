# ADR 0008: Use standard precedence and explicit multiplication

- Status: Accepted
- Date: 2026-12-13

## Context

Full expressions require consistent grouping rules. The interview proposed
standard precedence for the supported operators and compared explicit
multiplication with accepting adjacent expressions as multiplication.

The user confirmed explicit multiplication and the proposed precedence rules.

## Decision

- Parentheses explicitly control grouping.
- Unary `+` and `-` bind above multiplication and division but below `^`.
- Binary `*` and `/` share precedence, above binary `+` and `-`.
- Binary operators at the same precedence associate left to right.
- Multiplication requires `*`. Adjacent operands or parenthesized expressions
  do not imply multiplication. Reject missing operators rather than inserting
  them automatically, and report a useful syntax error.

## Examples

| Expression | Behavior |
| --- | --- |
| `2 + 3 * 4` | Result `14`. |
| `(2 + 3) * 4` | Result `20`. |
| `8 / 4 * 2` | Groups as `(8 / 4) * 2`; result `4`. |
| `10 - 3 - 2` | Groups as `(10 - 3) - 2`; result `5`. |
| `2 * -3` | Unary negation applies to `3`; result `-6`. |
| `-(2 + 3)` | Negation applies to the grouped sum; result `-5`. |
| `2 * (3 + 4)` | Result `14`. |
| `2(3 + 4)` | Syntax error: multiplication is not implicit. |
| `(2 + 3)(4 + 5)` | Syntax error: multiplication is not implicit. |
| `6 / 2(1 + 2)` | Syntax error: multiplication is not implicit. |

## Consequences

Parsing must encode these rules in the expression tree. Evaluation must preserve
that grouping; reassociating operations can change float64 results even when
the rewritten expression would be equivalent in exact arithmetic.

These examples define observable behavior to protect with tests. They do not
select a parser algorithm or require a separate test for each internal function.

[ADR 0038](0038-power-precedence-and-grouping.md) added exponentiation.
The parser groups `-2^2` as `-(2^2)` and accepts signed exponents such as `2^-2`.

## Related decisions and implementation

[ADR 0009](0009-strict-decimal-literals.md) and [ADR 0010](0010-single-unary-sign-and-token-spacing.md) define literals and token spacing.
