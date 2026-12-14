# Testing strategy

The first delivery implements the test boundaries selected in
[ADR 0022](adr/0022-testing-boundaries-and-function-injection.md).
See the [measured coverage](coverage-report.md) and
[README commands](../README.md#tests-and-coverage).

The [advanced operations plan](advanced-operations.md#implementation-outline)
assigns the accepted examples to calculator, handler, frontend, and browser
suites. Refresh coverage reports when those cases run against the implementation.

## Test ownership

| Level | Dependencies | Primary responsibility |
| --- | --- | --- |
| Calculator unit tests | Real Calculate and domain implementation | Arithmetic, expression grammar, numeric behavior, limits, domain errors, positions, and domain-stage order. |
| Calculator fuzzing | Real Calculate | Robustness under generated inputs, alongside independently specified correctness examples. |
| HTTP handler unit tests | Controlled calculation function | Transport validation, exact argument forwarding, no-call assertions, status/code translation, headers, and JSON shape. |
| Backend integration tests | Actual handler and calculator | Verify production component wiring and representative end-to-end backend contracts. |
| Frontend API unit tests | Controlled transport responses | Request construction, runtime response validation, and typed success, API rejection, network failure, invalid-response, and cancellation outcomes. |
| Frontend helper/component unit tests | Real presentation/input logic with controlled API outcomes | Editing, display versus retained value, UTF-8 highlighting conversion, and UI state behavior once specified. |
| Browser-to-backend journeys | Actual frontend and backend | Real input, requests, rendered results/errors, highlighting, and continuation behavior. |

## Calculator coverage

Keep the detailed calculation matrix here: required operations, precedence,
associativity, unary restrictions, parentheses, explicit multiplication, numeric
literal syntax, whitespace, and complete-input consumption. Include float64
rounding, underflow, finite-result checks, exact-zero division, and overflow.

Cover expression length and nesting at their inclusive boundaries and the first
rejected value. Include long flat chains as well as nested expressions. Assert
named error kinds and optional positions, distinguishing absent positions from
zero and including end-of-input.

Table-driven behavior cases should use expected outcomes specified independently
of the implementation. Add focused internal tests only when they provide useful
isolation or coverage beyond the public calculation cases. Private tree layouts
need not become a frozen external contract.

Fuzzing supplements those examples with robustness checks such as no panics,
deterministic outcomes, finite successful results, and valid reported positions.
Fuzzing alone does not establish arithmetic correctness. Exact numeric assertion
conventions and fuzz execution budgets remain to be settled.

## HTTP unit tests and dependency wiring

Handler construction receives a function matching Calculate's signature.
Production passes the real function; unit tests use functions that record calls,
capture arguments, or return selected outcomes. A service interface and mutable
global replacement are unnecessary.

These tests own the detailed request/response matrix:

- Routing, method/Allow behavior, explicit JSON content types, body limits,
  malformed JSON, unknown fields, case-sensitive names, duplicate keys, wrong
  types, and trailing content.
- Zero calculation calls for rejected requests in transport stages 1–5.
- Exactly forwarded decoded expression text for structurally valid requests,
  including whitespace and JSON-escaped input. The HTTP adapter must not trim
  expressions or implement domain validation itself.
- Structurally valid empty or oversized expressions are passed to the function;
  their domain failures are arranged in the stub for mapping tests. Integration
  and calculator tests verify actual domain rejection.
- Success serialization, each domain-kind mapping, optional position zero versus
  omission, generic unexpected-error handling, headers, and HEAD's no-body rule.
- Required precedence between overlapping transport failures. Changing a stub's
  message must not change classification by kind.

Assert public contracts rather than internal decoder call sequences or message
wording. The no-call assertion is observable dependency behavior required by
the chosen boundary, not a demand to mock every internal step.

In a handler unit test, have the stub return an actual negative zero. Inspect
the raw JSON number token for `result` and require `0`. Numeric equality alone
would also pass for `-0`. Include a nonzero subnormal to catch accidental
rounding of small values to zero. Calculator unit tests cover division by
negative zero, and frontend unit tests cover `0` display and `0*` continuation.

## Focused backend integration

Use the real handler and Calculate together. Select representative cases that
exercise wiring, such as a successful compound expression, a syntax failure
with a position, an arithmetic failure, and a domain-limit failure. Verify
selected cross-boundary precedence cases where valuable.

Do not rerun the complete domain or malformed-envelope matrix here. The purpose
is to catch a mismatch between correctly tested components and their composition.
The final scenario set should be kept small and justified by distinct concerns.

## Frontend and browser verification

For decimal entry, exercise both input devices through the editor. Assert the
visible expression, caret after the inserted point, zero API calls during
editing, and the exact text on submission. Include an operand after `*`,
ordinary `12.5`, a fresh decimal after success, and pasted `.5`. The calculator
unit suite owns the decimal grammar cases. [ADR 0035](adr/0035-decimal-key-at-operand-start.md)

Exercise response compatibility in the frontend API unit suite. Accept extra
fields on success and inside an error envelope. Supply an unfamiliar error
code with a message and position zero and expect an API rejection carrying
the message without a usable position. Pair the known `DIVISION_BY_ZERO` code
with 400 Bad Request and expect an invalid response. A string result such as
`"14"` also fails validation. [ADR 0034](adr/0034-accept-compatible-response-additions.md)

Cover both exact ties from [ADR 0032](adr/0032-display-rounding-ties.md) and values one
float64 step either side. Assert the displayed text and the full operand used
in the next submitted expression.

Frontend formatter unit tests cover the inclusive lower and exclusive upper
notation cutoffs, negative values, zero, and values that cross each cutoff
during rounding. Use the example inputs in
[ADR 0031](adr/0031-display-notation-thresholds.md).

Frontend unit tests own exhaustive API response handling, presentation helpers,
operator input policy, and request lifecycle behavior once those contracts are
settled. Preserve the full API value when testing formatted result continuation.

Under [ADR 0023](adr/0023-typed-frontend-api-outcomes.md), API tests verify each
typed outcome and preservation of usable server error details. UI tests supply
typed outcomes directly rather than repeating transport decoding tests. Keep
invalid optional position metadata distinct from an unusable core response:
the former suppresses highlighting while retaining the API error message.

Under [ADR 0024](adr/0024-explicit-calculation-submission.md), verify that editing
alone does not invoke the API, including after a typing pause. Equals and Enter
share the same submission behavior and preserve the expression snapshot. A
single activation must issue no accidental duplicate request through overlapping
event handlers.

Under [ADR 0025](adr/0025-invalidate-pending-requests-on-edit.md), use controlled
API outcomes whose completion order the test can choose. Verify these observable
frontend lifecycle cases without depending on real network delays:

- Editing remains possible while pending. A text change attempts cancellation
  and clears obsolete loading immediately, without automatically calling the API
  again. Test completion even when the stub does not honor cancellation.
- An obsolete success cannot replace a result or retained numeric value; an
  obsolete error cannot show a message or apply a syntax highlight.
- Changing the expression and restoring its original text still leaves the old
  request obsolete. Whitespace changes count; actions leaving text unchanged do
  not invalidate a request.
- After explicit resubmission, an old outcome or completion cleanup cannot clear
  the newer request's loading state. Deliver old outcomes both before and after
  the newer outcome; only the current request may affect UI state.

Keep this detailed race matrix in frontend unit tests rather than reproducing
it at every integration level.

Under [ADR 0026](adr/0026-ignore-pending-duplicate-submissions.md), include the
on-screen equals button, Enter, and keyboard equals in submission tests. Keyboard
equals never inserts an expression character. While pending, verify the disabled
button and keyboard no-ops: no extra request, no cancellation, no expression
change, and no loading-state change. Cover rapid commands before the visible UI
update as well as interaction after the button is disabled. After an edit,
explicit resubmission must work without waiting for an obsolete request to settle.

For repeated equals after success, submit `2+3*4`, resolve the controlled API
call with `14`, then submit again. Assert the second call receives the exact
text `2+3*4`. Hold that call pending and press equals again: there must still
be exactly two calls. This distinguishes reevaluation, replay of a prior
operator, and suppression while pending. [ADR 0033](adr/0033-resubmit-visible-expression.md)

Under [ADR 0027](adr/0027-clear-completed-feedback-on-edit.md), verify that an
actual edit clears completed results, error messages, and error-specific syntax
highlights while preserving the full retained numeric value. Include a rounded
display case and zero. An edit makes no API call; restoring old text does not
restore feedback. Whitespace changes clear feedback, while caret movement and
ignored input leave it intact. Reuse the existing obsolete-outcome tests to
protect cleared feedback rather than repeating the race matrix.

Under [ADR 0028](adr/0028-calculator-style-result-continuation.md), verify
operator continuation from the full retained result, visible generated text,
parentheses around negative values, availability of zero, and digits starting
fresh expressions. Explicit editing must leave continuation mode so later input
edits the expression instead of substituting the retained result. Preserve the
distinction between mode changes and actual text changes when checking feedback.
Neither continuation input nor fresh input submits automatically, and obsolete
successes cannot reactivate continuation mode. Cover the [input rules](adr/0029-parentheses-and-paste-after-success.md)
in frontend tests. After success, exercise subtraction, a fresh `(-2)` group,
a lone `)`, and pasting `2--3` as a whole expression. After user selection,
verify paste replaces just the selection. Verify programmatic focus preserves
continuation and that pasting `1+2=` preserves the text and makes zero API calls.

Position tests follow [frontend-behavior.md](frontend-behavior.md), covering
Unicode byte-to-UTF-16 mapping, offset zero, end-of-input, absent/invalid metadata,
and matching the submitted text. Component and browser checks must also verify
actual selection/caret placement.

Choose a few browser journeys against the real backend. Candidate concerns are
successful keyboard/button entry, error highlighting followed by correction,
and continuing a calculation from the retained full-precision result. The latter
should cover `1/3`, followed by operator continuation and multiplication by three,
yielding one through the real backend. Include
basic mobile behavior in representative journeys rather than multiplying the
entire test matrix. Exact journeys depend on the remaining UI decisions.

## Coverage reports

Produce separate backend and frontend reports, document the commands that
generated them, and identify which suites and source files they include. Keep
coverage results distinguishable from the integration and browser pass/fail
results. Review uncovered behavior; do not add duplicate or assertion-free
tests solely to increase a percentage.

The [working defaults](design-defaults.md) specify the frontend test tools. No numeric coverage threshold has been selected.
The implementation deliverable must include actual reports, not estimated
coverage or percentages inferred from the planned test matrix.

Go provides the accepted backend testing mechanisms through
[httptest](https://pkg.go.dev/net/http/httptest) and
[native fuzzing](https://go.dev/doc/security/fuzz/).
