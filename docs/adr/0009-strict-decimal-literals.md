# ADR 0009: Accept strict base-10 literals with scientific notation

- Status: Accepted
- Date: 2026-12-13

## Context

The expression language needs a numeric input policy consistent with float64
arithmetic and reuse of full API results. The interview compared decimal
shorthand such as `.5` and `5.` with requiring digits on both sides of a decimal
point. Both alternatives included scientific notation and excluded other bases,
digit separators, and non-finite literal names.

The user selected the stricter decimal policy.

## Decision

- Accept base-10 integer literals and decimal literals.
- If a decimal point is present, require digits on both sides. Accept `0.5`
  and `5.0`; reject `.5` and `5.`.
- Accept an optional scientific exponent introduced by `e` or `E`, followed
  by an optional `+` or `-` and at least one exponent digit.
- The significand of a scientific literal follows the same strict decimal
  rules. Accept `1e-3`, `2E+6`, and `1.25e2`; reject `.5e2` and `5.e2`.
- Reject commas, digit separators, hexadecimal forms, `NaN`, `Infinity`, and
  incomplete literals such as `1e` and `1e+`.
- Keep syntactic validity separate from numeric range validation. This decision
  does not establish overflow or underflow behavior.

## Consequences

A leading `+` or `-` uses the unary operation already accepted in the domain
model. A sign within the exponent belongs to the numeric literal: `1e-3` is a
single number, not subtraction.

Scientific notation supports concise reuse of small and large retained results.
Reused values must still preserve the full float64 value as required by ADR 0007.

Number conversion must respect this language's syntax; the accepted expression
language must not silently expand to every input a conversion library accepts.

## Open details

[ADR 0010](0010-single-unary-sign-and-token-spacing.md) subsequently defines
leading zeros, whitespace, and single unary signs.
[ADR 0012](0012-finite-results-and-standard-underflow.md) defines overflow and
underflow behavior. Exact error reporting, literal length limits, and the
remaining frontend input behavior are undecided. The exact frontend encoding
of retained results also remains to be specified.
