# ADR 0005: Use explicit domain types and independent responsibilities

- Status: Accepted
- Date: 2026-12-13

## Context

[ADR 0004](0004-core-arithmetic-and-extension-goal.md) establishes core
arithmetic and the goal of extending it without disrupting existing operations.
The interview compared explicit expression types with local parser and dispatch
changes against registration-based extension.

The user selected the explicit model, emphasizing single responsibility,
dependency independence, minimal abstractions, and tests protecting existing
expression behavior.

## Decision

- Model expressions explicitly as Number, Unary, and Binary forms, with
  distinct unary and binary operation types and ordered binary operands.
- Parsing recognizes syntax and builds the expression structure. It does not
  perform arithmetic.
- Evaluation consumes that structure and applies arithmetic rules. It does not
  interpret HTTP requests or choose HTTP responses.
- HTTP handling translates requests into domain inputs and domain outcomes into
  responses. It does not own parsing or calculation logic.
- Domain types, parsing, and evaluation remain independent of HTTP and frontend
  concerns. The parser and evaluator share the expression types.
- Keep abstractions minimal. These responsibilities do not require an interface,
  service, or package per operation or per step.
- New operations may require local changes to syntax recognition, operation
  types, parsing, and evaluation dispatch. Registration-only extension is not
  required.
- Protect existing supported expression behavior with tests as operations are
  added. Unrelated arithmetic implementations should remain unchanged.

## Consequences

Parsing and arithmetic can be exercised without an HTTP server. HTTP tests can
focus on transport behavior and integration with the domain rather than being
the sole way to test calculations.

Preserving behavior means preserving the semantics of previously supported
expressions under the agreed numeric rules. New syntax and changes to existing
semantics require explicit decisions; an extension mechanism alone cannot
guarantee compatibility.

The current domain model is documented in [domain-model.md](../domain-model.md).
## Related decisions and implementation

[ADR 0019](0019-single-calculation-entry-point.md) defines the Go entry point. [ADR 0023](0023-typed-frontend-api-outcomes.md) defines the frontend API boundary.
