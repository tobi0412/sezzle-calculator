# ADR 0026: Ignore duplicate submissions while a request is pending

- Status: Accepted
- Date: 2026-12-13

## Context

The interview compared ignoring repeated submission with restarting an existing
request for unchanged text. The user selected suppression and clarified that
keyboard equals is a submission command alongside Enter and the on-screen
equals button.

## Decision

- Use the on-screen `=` button, Enter, and keyboard `=` as submission commands
  through the same submission path.
- Treat `=` as a command, not an expression character. Handling keyboard `=`
  never inserts it into the expression, whether idle or pending.
- While the current expression has a current pending request, disable the
  on-screen `=` button and make Enter and keyboard `=` no-ops.
- Suppressed submissions do not start or queue another request, cancel the
  current request, replace its identity, change expression text, or clear loading.
- Enforce suppression in the shared submission path as well as the button's
  disabled state. Rapid activations must not dispatch extra requests before the
  disabled state is visible.
- Keep editing enabled. An actual expression change follows ADR 0025:
  invalidate the pending identity, clear obsolete loading, attempt cancellation,
  and require explicit resubmission.
- End pending-based suppression when the current request completes or an edit
  invalidates it. An obsolete transport request that has not settled must not
  prevent submission of the edited expression.

## Consequences

The pending state belongs to the current request identity, not to a count of all
unsettled network calls. Caret movement and ignored input that leave expression
text unchanged do not invalidate the current request or enable submission.

All three submission commands share request construction and duplicate handling.
The backend expression grammar remains unchanged; equals is not an arithmetic
operator or accepted expression syntax at the API boundary.

## Verification

Frontend unit tests cover all three submission commands, confirming one request
per activation when submission is allowed and no inserted equals character.
While pending, verify the disabled button, keyboard no-ops, unchanged expression
and loading state, no additional API calls, and no cancellation caused by a
duplicate submission. Include rapid commands before a visible UI update.

Then edit the expression and verify that explicit resubmission is allowed even
if the old request has not settled. Keep the obsolete-outcome tests from ADR 0025.
These checks belong to frontend tests and need no additional backend cases.

## Open details

Previously completed feedback after edits is settled in
[ADR 0027](0027-clear-completed-feedback-on-edit.md), and calculator-style
continuation is selected in
[ADR 0028](0028-calculator-style-result-continuation.md). Detailed continuation
input rules, paste and other editing rules, input-method handling, and
timeout/retry behavior remain open.
