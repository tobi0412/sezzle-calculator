# ADR 0024: Submit calculations explicitly through equals or Enter

- Status: Accepted
- Date: 2026-12-13

## Context

Partial expressions are normal while editing. The interview compared explicit
submission with automatic evaluation after a typing pause. The user selected
explicit submission through the equals control or Enter.

## Decision

- Submit a calculation when the user activates the calculator's `=` control or
  presses Enter in the expression editor.
- Route both triggers through the same submission behavior and frontend API
  function. They must not implement separate calculation paths.
- Editing alone does not submit a calculation. Do not evaluate on each change
  or schedule automatic evaluation after a typing pause.
- Use the submitted expression snapshot for the request and any resulting
  syntax-position mapping. Keep the existing rule against trimming or rewriting
  the expression during submission.
- Continue using the backend for calculation and expression validation. The
  explicit submission trigger does not add a frontend arithmetic evaluator.

## Consequences

A partial edit such as `2 +` does not produce a new server error just because
the user pauses typing. If submitted, it follows the existing API error contract.
Completed feedback is cleared on an actual edit under
[ADR 0027](0027-clear-completed-feedback-on-edit.md).

Frontend unit tests verify that ordinary edits do not invoke the API and that
the equals control and Enter invoke the same submission path with the exact
expression. A single activation must not accidentally issue two requests through
overlapping keyboard and form handlers. Duplicate activations while a request
is pending are ignored under
[ADR 0026](0026-ignore-pending-duplicate-submissions.md), which also explicitly
adds keyboard equals as a submission command without character insertion.

## Open details

Editing during a pending request, cancellation on edit, and stale responses are
settled in [ADR 0025](0025-invalidate-pending-requests-on-edit.md). Repeated
submission while pending and keyboard equals are settled in
[ADR 0026](0026-ignore-pending-duplicate-submissions.md). Previously completed
feedback after edits is settled in
[ADR 0027](0027-clear-completed-feedback-on-edit.md). Local pre-submit feedback
and other keyboard and input-method handling remain open.
