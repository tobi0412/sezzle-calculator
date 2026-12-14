# ADR 0003: Expose expression evaluation as the sole calculation API

- Status: Accepted
- Date: 2026-12-13

## Context

[ADR 0002](0002-support-full-expressions.md) accepts full expression input.
An expression evaluator can handle both individual operations and compound
calculations. The alternative was to expose individual arithmetic operation
endpoints alongside expression evaluation.

No caller requiring separate structured-operand endpoints has been identified.
Sharing arithmetic logic would avoid duplicating calculations, but both API
styles would still require consistent validation, errors, documentation, and
contract tests.

## Decision

Expose one expression-evaluation endpoint as the public calculation API.
Do not add individual operation endpoints to the current scope.

The user selected option A: "Expression evaluation only."

## Consequences

- Simple and compound calculations use the same public calculation contract.
- The frontend submits complete expressions for evaluation.
- Internal arithmetic functions do not require corresponding HTTP endpoints.
- Separate operation endpoints can be reconsidered if a concrete caller needs
  them.

## Open details

[ADR 0013](0013-calculation-http-contract.md) subsequently defines the method,
route, request and response shapes, and the 400 Bad Request/422 Unprocessable Content status split.
[ADR 0014](0014-strict-json-request-validation.md) defines strict request
validation. The full error catalog and resource limits remain undecided.
Subsequent ADRs also select
[float64 arithmetic](0006-use-float64-arithmetic.md), expression grammar
(ADRs 0008–0010), and [numeric failure rules](0012-finite-results-and-standard-underflow.md).
