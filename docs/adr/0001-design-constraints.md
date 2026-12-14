# ADR 0001: Establish the design constraints

- Status: Accepted
- Date: 2026-12-13

## Context

The project is a calculator assignment described in `CHALLENGE.md`. The user
has selected the stack and requested a design interview before implementation.
There is no application code yet.

## Decision

- Use React with TypeScript for the frontend and Go for the backend.
- Prioritize correctness, clarity, and maintainability over extra features.
- Keep calculation logic independent of HTTP handling.
- Keep frontend API communication separate from UI components.
- Use minimal abstractions. Specific modules and interfaces remain undecided.
- Resolve the design before implementing application code. Record decisions as
  the user confirms them.

## Consequences

The design must support addition, subtraction, multiplication, and division,
input validation, JSON responses, and useful error handling. The brief also
requires tests and coverage reports for both layers, responsive frontend
behavior, and documentation of setup, API usage, and rationale.

Exponentiation, square root, percentage, and Docker are optional under the
brief. [ADR 0004](0004-core-arithmetic-and-extension-goal.md) selects core
arithmetic with unary signs and defers the optional operations; Docker remains
undecided. Full expression input was subsequently accepted
in [ADR 0002](0002-support-full-expressions.md). [ADR 0003](0003-use-one-calculation-api.md)
selects a single expression-evaluation endpoint and excludes separate operation
endpoints from the current scope.

[ADR 0005](0005-separate-domain-responsibilities.md) accepts explicit expression
types, separate parsing/evaluation/HTTP responsibilities, and tests protecting
existing behavior during extensions.

[ADR 0006](0006-use-float64-arithmetic.md) selects Go's `float64` and accepts
approximate binary arithmetic.

[ADR 0007](0007-separate-result-value-from-display.md) selects JSON numbers
for finite results and display rounding to at most 12 significant digits,
while retaining the full numeric result for subsequent calculations.

[ADR 0008](0008-precedence-and-explicit-multiplication.md) accepts standard
precedence, left-associative binary operators, and explicit multiplication.

[ADR 0009](0009-strict-decimal-literals.md) accepts strict base-10 integer and
decimal literals with scientific notation; decimal points require digits on
both sides.

[ADR 0010](0010-single-unary-sign-and-token-spacing.md) restricts direct unary
signs to one, permits whitespace between tokens, and interprets leading zeros
in base 10. [ADR 0011](0011-ignore-repeated-operator-input.md) selects suppression
of every identical consecutive operator click or keystroke in the frontend,
without changing the API grammar. Other editing behaviors remain open.

[ADR 0012](0012-finite-results-and-standard-underflow.md) rejects zero divisors,
literal overflow, and non-finite intermediate results while retaining standard
float64 underflow, including rounding to zero.

[ADR 0013](0013-calculation-http-contract.md) defines `POST /api/calculations`,
the JSON result/error envelopes, and 400 Bad Request for invalid requests versus 422 Unprocessable Content for
expression or arithmetic failures. Calculations are not stored as records.

[ADR 0014](0014-strict-json-request-validation.md) accepts strict JSON request
validation: exactly one case-sensitive expression string field, with unknown
fields, duplicate keys, and trailing content rejected. Empty expressions are
domain failures rather than JSON schema failures.

[ADR 0015](0015-interactive-calculation-limits.md) caps bodies at 16 KiB,
decoded expressions at 1,024 UTF-8 bytes, and parentheses nesting at 64 levels.
HTTP body-limit failures return 413 Content Too Large; domain limit failures return 422 Unprocessable Content.

[ADR 0016](0016-error-codes-and-syntax-positions.md) accepts the core error
catalog and optional syntax positions as UTF-8 byte offsets, including an
end-of-input position. Documentation distinguishes standard HTTP status names
from application codes; frontend highlighting converts positions to UTF-16.

[ADR 0017](0017-explicit-json-and-http-errors.md) requires explicit
application/json content types and defines routing, method, media-type, and
unexpected-server errors with standard HTTP status names and application codes.

[ADR 0018](0018-validation-stage-order.md) guarantees validation stage order:
route, method, content type, body size, JSON structure, expression size,
parsing/nesting, then evaluation. Stop at the first detected failure in the
first failing stage.

[ADR 0019](0019-single-calculation-entry-point.md) selects
`calculator.Calculate(expression string) (float64, error)` as the sole public
calculation entry point. Parsing, evaluation, and expression trees remain private
within the calculator package; structured domain errors remain inspectable.

[ADR 0020](0020-tokenizer-and-pratt-parser.md) selects a small tokenizer and
Pratt parser, with prefix/infix handling, precedence values, private expression
trees, and the existing unary and validation rules preserved.

[ADR 0021](0021-typed-domain-error.md) selects one domain error with a named
kind, human-readable message, and optional position preserving byte offset zero.
HTTP maps by kind and owns statuses and JSON formatting. Separate error types
require a distinct data or behavior need.

[ADR 0022](0022-testing-boundaries-and-function-injection.md) selects stubbed
calculation functions for HTTP handler unit tests, focused real-calculator
integration tests, and a few browser-to-backend journeys. Thorough calculator
and frontend unit tests and coverage reports for both layers are required,
with distinct responsibilities rather than duplicated matrices at every level.

[ADR 0023](0023-typed-frontend-api-outcomes.md) selects one plain frontend API
function returning typed outcomes for success, API rejection, network failure,
invalid response, and cancellation. It owns request construction and response
validation; UI state, formatting, and highlighting remain separate.

[ADR 0024](0024-explicit-calculation-submission.md) selects explicit submission
through the equals control or Enter. Editing alone does not trigger calculation,
and both submission controls share one path.

[ADR 0025](0025-invalidate-pending-requests-on-edit.md) keeps editing enabled
while pending. Any expression change invalidates the request, clears obsolete
loading, and attempts cancellation. Request identity guards all late outcomes,
including after restoring the original text or submitting a newer calculation.

[ADR 0026](0026-ignore-pending-duplicate-submissions.md) ignores duplicate
submissions while the unchanged expression is pending. Disable the on-screen
equals button and make Enter and keyboard equals no-ops. Keyboard equals is a
submission command and never inserts a character into the expression; editing
remains enabled.

[ADR 0027](0027-clear-completed-feedback-on-edit.md) clears displayed results,
errors, and syntax highlights on an expression change. The full numeric result
remains internally available for deliberate reuse; restoring old text does not
automatically restore cleared feedback.

[ADR 0028](0028-calculator-style-result-continuation.md) selects calculator-style
continuation after success. Operators use the full retained value, digits start
fresh expressions, and explicit editing exits continuation mode. Generated
expressions are visible and negative retained values are parenthesized.

[ADR 0029](0029-parentheses-and-paste-after-success.md) defines fresh expressions
from parentheses or paste after success, minus as subtraction, explicit editing
gestures, and whole-paste rejection for clipboard text containing equals.

[ADR 0030](0030-normalize-zero-in-success-responses.md) selects JSON `0` for both signs of a successful zero result.

[ADR 0031](0031-display-notation-thresholds.md) selects ordinary decimal notation
for nonzero rounded magnitudes in `[1e-6, 1e12)` and scientific notation outside it.

[ADR 0032](0032-display-rounding-ties.md) sets display rounding ties away from zero.
Routine choices are grouped in [design defaults](../design-defaults.md).

[ADR 0033](0033-resubmit-visible-expression.md) settles repeated equals after
success. Each new submission evaluates the visible expression.

[ADR 0034](0034-accept-compatible-response-additions.md) permits additive response
fields and unfamiliar error codes while checking known status/code pairs.

[ADR 0035](0035-decimal-key-at-operand-start.md) defines keyboard and keypad
decimal entry at the start of an operand.

## Implementation review

Review routine choices together in [design defaults](../design-defaults.md).
Docker is required for the first delivery. Verify it from a fresh clone after the first browser calculation works. [ADR 0036](0036-first-delivery-docker.md)
