# ADR 0012: Reject numeric failures and retain standard float64 underflow

- Status: Accepted
- Date: 2026-12-13

## Context

Float64 arithmetic needs explicit behavior for zero divisors, overflow,
non-finite values, and underflow. The interview proposed rejecting zero
divisors and non-finite conversions or intermediate results, then compared
standard underflow behavior with reporting underflow-to-zero as an error.

The user selected standard float64 behavior and requested that it be documented.

## Decision

- Reject division by exactly zero, including positive and negative zero.
- Do not use a tolerance or an arbitrary near-zero cutoff when checking a
  divisor. A small nonzero divisor is permitted, subject to the result remaining
  finite.
- Reject numeric literal conversion that overflows float64. Numeric values
  entering evaluation must be finite.
- Reject any arithmetic step that produces infinity or NaN. Do not wait until
  the final result to check for a non-finite value.
- Check float64 range for literals and arithmetic steps. When conversion
  underflows to zero, use zero in later steps. Otherwise retain the fraction
  for exact operations under [ADR 0041](0041-rational-arithmetic.md).
- Permit finite subnormal values under ordinary float64 semantics.
- Keep these rules in the calculation domain. The subsequent
  [ADR 0013](0013-calculation-http-contract.md) maps expected calculation failures
  to 422 Unprocessable Content and establishes the JSON error envelope.

## Examples

| Expression | Behavior |
| --- | --- |
| `1 / 0` | Division-by-zero error. |
| `1 / -0` | Division-by-zero error. |
| `1e309` | Numeric literal overflow error. |
| `1e308 * 1e308` | Non-finite arithmetic result; reject. |
| `(1e308 * 1e308) * 0` | Reject the overflowing multiplication before applying the final multiplication by zero. |
| `1e-400` | Conversion rounds to zero; accept. |
| `1e-300 * 1e-300` | Arithmetic rounds to zero; accept. |
| `1 / 1e-300` | Small nonzero divisor; a finite result is allowed. |
| `1 / (1e-300 * 1e-300)` | The denominator rounds to zero; report division by zero. |

## Consequences

Underflow can affect later operations, including turning a divisor
into zero. Tests must cover both accepted underflow and the resulting behavior
of dependent calculations.

Only finite values can become successful API results, consistent with the JSON
number representation selected in ADR 0007. Domain failures must be translated
to error responses rather than surfacing as JSON serialization failures.

[ADR 0030](0030-normalize-zero-in-success-responses.md) selects JSON `0` for both signs of zero. Both signs
of zero are treated identically by the division-by-zero check.

## Related decisions and implementation

The [API contract](../api-contract.md) lists limits and error codes. [ADR 0041](0041-rational-arithmetic.md) defines intermediate precision.
