# ADR 0007: Round result display while retaining the full value

- Status: Accepted
- Date: 2026-12-13

## Context

[ADR 0041](0041-rational-arithmetic.md) keeps the finite float64 API result.
The interview compared displaying the returned numeric value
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

The API now returns `0.3` for `0.1 + 0.2`. Display rounding still matters for recurring decimals.

For example, `1/3` displays as `0.333333333333`. Continuing with `*3` sends
`0.3333333333333333*3`. The API returns `0.9999999999999999`, which displays
as `1`. Evaluating `1/3*3` in a single request keeps the fraction and returns
exactly `1`.

## Related decisions and implementation

[ADR 0031](0031-display-notation-thresholds.md) and [ADR 0032](0032-display-rounding-ties.md) govern display.
[ADR 0028](0028-calculator-style-result-continuation.md) and [ADR 0029](0029-parentheses-and-paste-after-success.md) govern continuation and editing.
