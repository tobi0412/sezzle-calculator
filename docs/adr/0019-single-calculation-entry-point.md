# ADR 0019: Expose one calculation entry point

- Status: Accepted
- Date: 2026-12-13

## Context

The domain has separate parsing and evaluation responsibilities, explicit
expression forms, and a required validation order. The interview compared
exposing only a calculation function with additionally exporting parsing,
evaluation, and expression-tree types for external callers.

The user selected one calculation entry point. No caller requiring direct tree
construction, inspection, or reuse has been identified.

## Decision

Use one calculator package with this public calculation entry point:

```go
func Calculate(expression string) (float64, error)
```

- `Calculate` owns expression-size validation, parsing with nesting and literal
  checks, and evaluation sequencing under ADR 0018.
- Keep the expression tree, parser, and evaluator internal to the package.
  Do not export Parse or Evaluate as additional calculation APIs.
- Preserve distinct internal responsibilities and explicit Number, Unary, and
  Binary expression forms. Separate expression, parser, evaluator, and error
  files can keep the package readable without separate packages for each step.
- Expose structured domain error information sufficient for HTTP translation,
  including the error kind and optional syntax position. The concrete error
  shape is subsequently selected in [ADR 0021](0021-typed-domain-error.md).
- HTTP calls `calculator.Calculate` and translates the result or error. It does
  not coordinate individual parsing and evaluation steps.
- Do not introduce a calculator service interface for the sole implementation.
  Dependency independence comes from the domain not importing HTTP/UI concerns.
- Test observable calculation behavior through Calculate, adding targeted
  internal tests where useful. Do not export internal APIs solely for testing.

## Consequences

Every external calculation caller uses the same domain limits and sequencing.
Keeping tree construction private avoids a public contract for callers creating
invalid or partially validated trees.

Local parser, tree, and dispatch changes can support future operations without
changing the public calculation entry point or unrelated arithmetic behavior.
Structured errors provide a separate inspection surface without exposing the
calculation internals or importing HTTP status codes into the domain.

[ADR 0022](0022-testing-boundaries-and-function-injection.md) subsequently
defines unit, integration, and browser test responsibilities. This decision
sets the domain testing boundary, not a coverage target or test tool.

## Open details

Concrete Go token/expression types, server package wiring, internal
evaluation traversal, and complete verification strategy. The parser approach
is subsequently selected in [ADR 0020](0020-tokenizer-and-pratt-parser.md).
