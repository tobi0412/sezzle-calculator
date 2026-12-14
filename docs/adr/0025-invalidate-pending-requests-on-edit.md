# ADR 0025: Invalidate pending requests when the expression changes

- Status: Accepted
- Date: 2026-12-13

## Context

An expression may change before its calculation response arrives. Comparing
only the submitted text with the current text is insufficient: a user may edit
and then restore the original expression. The user selected continued editing,
invalidation on every expression change, attempted cancellation, and request
identity checks for obsolete outcomes.

## Decision

- Keep expression editing enabled while a calculation is pending.
- Give each newly started request a fresh identity and retain its exact
  submitted expression snapshot. Do not derive identity from expression text.
- Any actual expression change invalidates the pending request, clears its
  loading state immediately, and attempts cancellation. Invalidate before
  handling any completion caused by cancellation; do not wait for the request
  to settle before clearing its loading state.
- Editing does not submit a replacement request. The user must explicitly
  activate equals or Enter again under ADR 0024.
- Apply a completion only if its request identity is still current. Ignore
  obsolete successes, API errors, communication failures, and cancellation
  outcomes. They must not update the result, retained numeric value, error,
  highlighting, or loading state.
- Guard completion cleanup by the same identity check. An old request finishing
  must not clear a newer request's loading state.
- Restoring the original expression does not restore an invalidated request.
  A subsequent submission gets a fresh identity even for identical text.
- Attempted cancellation does not replace the identity guard. Correctness must
  hold when an invalidated request still completes.

An ignored duplicate operator input, caret movement, or other action that does
not change expression text is not an expression change. Whitespace changes are
expression changes because the submitted snapshot preserves whitespace.

## Verification

Use controlled, delayed API outcomes in frontend unit tests. Verify immediate
loading-state clearing and a cancellation attempt after an edit, without an
automatic replacement call. Deliver obsolete successes and errors after edits,
after restoring the original text, and after a newer submission. None may alter
current UI state or retained values. In particular, old cleanup cannot clear
new loading state, and old outcomes cannot replace a newer result or error.

These cases belong to frontend lifecycle tests. They do not require repeating
the same race matrix in backend tests or every browser journey.

## Open details

Repeated submission while the unchanged expression has a pending request is
settled in [ADR 0026](0026-ignore-pending-duplicate-submissions.md). Previously
completed feedback after an edit is settled in
[ADR 0027](0027-clear-completed-feedback-on-edit.md). Explicit timeout or retry
behavior remains open. This decision does not add automatic retries.
