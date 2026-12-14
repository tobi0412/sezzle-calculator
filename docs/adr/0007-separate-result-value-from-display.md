# ADR 0007: Round result display while retaining the full value

- Status: Accepted
- Date: 2026-12-13

## Context

[ADR 0006](0006-use-float64-arithmetic.md) selects approximate float64
arithmetic. The interview compared displaying the returned numeric value
directly with rounding the display for readability.

The user selected a display of up to 12 significant digits, with formatting
separate from calculation and the full API result retained for subsequent
operations.

## Decision

- Return finite calculation results as JSON numbers preserving the evaluated
  float64 value, with a single zero representation under [ADR 0030](0030-normalize-zero-in-success-responses.md). The subsequent
  [ADR 0013](0013-calculation-http-contract.md) selects `{"result":number}`.
- Format the UI result to at most 12 significant digits for readability.
  Significant digits are not the same as decimal places.
- Retain the full numeric API result separately from its displayed text.
- Use the retained value for subsequent calculations. Do not parse the rounded
  display text to recover a calculation value.
- Keep formatting separate from arithmetic. Neither evaluation nor intermediate
  arithmetic receives additional decimal rounding for presentation; ordinary
  float64 rounding still applies.
- Subsequent calculations continue to use the backend expression API. Encoding
  a retained result into a new expression must preserve its numeric value.

## Consequences

The API result of `0.1 + 0.2` can be `0.30000000000000004` while the UI displays
`0.3`. The retained value remains `0.30000000000000004`.

For example, `1 / 3` displays as `0.333333333333`. Multiplying the retained
float64 result by `3` yields `1`; multiplying the displayed decimal value by
`3` produces a different result. This distinction must be protected by tests.

Formatting is presentation behavior, not an arithmetic rule or a responsibility
of the HTTP adapter. A retained value is only as precise as the selected
float64 model; keeping it does not provide exact real-number arithmetic.

## Open details

- The remaining error contract, following
  [ADR 0013](0013-calculation-http-contract.md) and the strict request validation
  in [ADR 0014](0014-strict-json-request-validation.md).
- [ADR 0031](0031-display-notation-thresholds.md) sets the notation thresholds and
  [ADR 0032](0032-display-rounding-ties.md) defines tie handling. See the
  [working defaults](../design-defaults.md) for trailing zeros and result encoding.
- Whether and how a copy action is offered, and what it copies.
- [ADR 0028](0028-calculator-style-result-continuation.md) selects
  calculator-style continuation with visible expressions and parenthesized
  negative retained values. Concrete edit triggers and unary-minus, parentheses,
  and paste behavior remain open.
- The exact numeric encoding of retained results into subsequent expressions,
  including scientific notation. The main numeric literal syntax is
  selected in [ADR 0009](0009-strict-decimal-literals.md).
- Public reporting of numeric failures. Their behavior is defined in
  [ADR 0012](0012-finite-results-and-standard-underflow.md).
