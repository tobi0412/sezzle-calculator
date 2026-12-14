# ADR 0041: Preserve exact fractions within a calculation

Accepted on 2026-12-14. Supersedes the arithmetic choice in
[ADR 0006](0006-use-float64-arithmetic.md). The public Go signature, JSON
number format and [range checks](0012-finite-results-and-standard-underflow.md)
stay in place.

## Why

Binary floating-point addition gave `0.30000000000000004` for `0.1+0.2`.
Rounding the display leaves a residual in `0.1+0.2-0.3`. Keeping fractions
within one expression fixes both cases without choosing a fixed number of
decimal places or discarding small nonzero results.

## Decision

The [parser](../../backend/calculator/parser.go) validates each literal's
float64 range and keeps its decimal value as a Go `big.Rat`. The
[evaluator](../../backend/calculator/calculator.go) keeps a float64
approximation alongside each fraction. Overflow fails at the step where
it occurs. Values that underflow to zero become zero for subsequent steps.

- Use fractions for signs, addition, subtraction, multiplication, division
  and percentages, including the intermediate amount of a relative adjustment.
- For a nonnegative square root, check both parts of the reduced fraction.
  If both are perfect squares, use their integer roots. Otherwise use
  `math.Sqrt`.
- Check whether the evaluated exponent is an integer on the fraction itself.
  A negative base requires an integer exponent. For a negative integer
  exponent, invert the base after checking for zero.
- Raise the numerator and denominator separately when the absolute exponent
  times the larger of their bit lengths is at most 16,384. This conservative
  estimate bounds allocations for each power. For larger integer powers,
  use `math.Pow` on the absolute base and restore the sign using the exact
  exponent's parity. Fractional powers use `math.Pow`.
- Convert an approximate root or power back to a fraction using its shortest
  round-trip decimal. Subsequent exact steps cannot recover lost precision.

## Consequences

`sqrt(4/9)*3` returns `2` and `0.1^2-0.01` returns `0`. An irrational root
can leave a small residual in `sqrt(2)^2-2`. There is no near-zero cutoff.

The API returns the final float64 as a JSON number. In one request,
`1/3*3` returns `1`. Across requests, continuing from `1/3` submits
`0.3333333333333333*3` and returns `0.9999999999999999`. Both display as
`1` under [ADR 0007](0007-separate-result-value-from-display.md).

[Calculator tests](../../backend/calculator/calculator_test.go) cover exact
and approximate paths, large exponents, domain errors and range boundaries.
