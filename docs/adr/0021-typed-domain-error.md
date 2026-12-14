# ADR 0021: Use one typed domain error

- Status: Accepted
- Date: 2026-12-13

## Context

Calculate must expose enough structured error information for HTTP translation
without exporting its parser or expression tree. The interview compared one
typed error carrying a named kind and optional location with separate error
types for every failure category.

The user selected one typed error, required mapping by kind rather than message
text, and reserved separate types for cases where different data or behavior
justifies them.

## Decision

Use one exported calculator error type with this shape:

```go
type Error struct {
    Kind     ErrorKind
    Message  string
    Position *int
}
```

- ErrorKind is a distinct Go type with named constants for the domain categories
  below. Its underlying values are not the HTTP contract.
- Error implements Go's error interface; its human-readable message does not
  determine classification.
- Position is nil when absent. A non-nil pointer to zero represents a valid
  byte offset zero. The UTF-8 and end-of-input rules from ADR 0016 still apply.
- Position is applicable to syntax errors; other domain categories leave it nil.
- Keep HTTP status codes, public JSON formatting, and JSON struct tags outside
  the domain error type.
- The HTTP adapter inspects the typed error and looks up its kind in a mapping table. It never
  identifies a failure by matching Message or Error() text.
- Unexpected errors and unrecognized kinds use the established generic
  500 Internal Server Error response with `INTERNAL_ERROR`.
- Add separate error types only if materially different data or behavior makes
  them useful. Do not create one type per category by default.

## Domain-to-HTTP mapping

| Named domain kind | Application error code | HTTP status |
| --- | --- | --- |
| `InvalidExpression` | `INVALID_EXPRESSION` | 422 Unprocessable Content |
| `ExpressionTooLong` | `EXPRESSION_TOO_LONG` | 422 Unprocessable Content |
| `ExpressionTooDeep` | `EXPRESSION_TOO_DEEP` | 422 Unprocessable Content |
| `DivisionByZero` | `DIVISION_BY_ZERO` | 422 Unprocessable Content |
| `NumericOutOfRange` | `NUMERIC_OUT_OF_RANGE` | 422 Unprocessable Content |
| `MathError` | `MATH_ERROR` | 422 Unprocessable Content |

Transport failures such as INVALID_REQUEST, REQUEST_TOO_LARGE, or
UNSUPPORTED_MEDIA_TYPE do not become calculator error kinds. HTTP owns those
failures and the mapping table's public codes and statuses.

## Consequences

Domain tests can assert kinds and optional positions without depending on
message wording. HTTP tests can verify translation independently of prose.
Changing a human-readable message cannot change the public error category.

The error inspection surface is separate from the sole calculation entry point:
Calculate still returns `(float64, error)`, and callers do not need access to
parser or evaluator internals.

## Related decisions and implementation

[ADR 0022](0022-testing-boundaries-and-function-injection.md) covers handler tests and [ADR 0040](0040-math-error.md) defines `MathError`.
