# ADR 0002: Support full arithmetic expressions

- Status: Accepted
- Date: 2026-12-13

## Context

The brief requires addition, subtraction, multiplication, and division. The
user proposed expression evaluation as well as individual operation endpoints.
The interview first considered full expression input versus restricting input
to one operation at a time.

## Decision

Support full arithmetic expressions, including simple calculations such as
`2 + 3` and calculations combining operations and parentheses, such as
`2 + 3 * (4 - 1)`.

The user confirmed: "Let’s go with full expressions."

## Consequences

- Expression evaluation can serve both simple and compound calculations.
- Parsing and evaluation semantics must be specified and tested.
- An expression endpoint can cover the required arithmetic. The subsequent
  [ADR 0003](0003-use-one-calculation-api.md) selects this as the sole calculation
  API and excludes separate operation endpoints from the current scope.
- Full expressions do not imply arbitrary programming-language syntax or support
  for optional operations.

## Related decisions and implementation

The [grammar](../domain-model.md) includes the extensions in [ADR 0037](0037-relative-percentages.md),
[ADR 0038](0038-power-precedence-and-grouping.md) and [ADR 0039](0039-square-root-entry.md).
