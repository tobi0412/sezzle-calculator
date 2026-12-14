# ADR 0027: Clear completed feedback when the expression changes

- Status: Accepted
- Date: 2026-12-13

## Context

Leaving a completed result beside edited input can imply that the result belongs
to the new expression. The interview compared clearing the displayed result
with showing it as a previous result alongside its original expression. The
user selected clearing it, together with clearing previous errors and syntax
highlights on an actual expression change.

## Decision

- On an actual expression change, clear the displayed result, previous error
  message, and error-specific syntax highlighting.
- Keep the full numeric result internally for deliberate reuse. Clearing the
  visible feedback must not erase or round that retained value.
- Do not show the old result in a previous-result panel as part of this flow.
- Caret movement and ignored input that leave the expression unchanged do not
  trigger feedback clearing. Whitespace changes do.
- Restoring previously evaluated text does not automatically restore its old
  feedback. Evaluation still requires explicit submission.
- Preserve the pending-request policy from ADR 0025. An edit also invalidates
  any pending request, clears its loading state, and attempts cancellation;
  an obsolete response cannot restore cleared feedback or change retained data.

## Consequences

Visible feedback belongs to the submitted expression while it remains current.
The retained result is separate data, available for calculator-style
continuation selected in
[ADR 0028](0028-calculator-style-result-continuation.md). Explicit editing exits
continuation mode without erasing that retained value.

For example, after `2+3` displays `5`, changing the expression to `2+4` hides
`5` immediately. The internally retained numeric value is still `5`, and no
calculation starts until the user submits again. Likewise, correcting a syntax
error clears its message and error highlight without issuing a request.

## Verification

Frontend unit tests verify clearing after completed success and failure, no API
call caused by an edit, and preservation of the full retained result. Include
a result whose displayed value is rounded, as well as zero. Verify that caret
movement and ignored input preserve feedback, while whitespace changes clear it.
Restoring old text must not restore old feedback. Keep obsolete-response checks
in the existing lifecycle tests rather than duplicating the entire race matrix.

## Open details

Calculator-style result reuse is selected in ADR 0028. Its detailed input
triggers, exact lossless numeric encoding, explicit reset behavior, and feedback
presentation when resubmitting unchanged text remain open. Display formatting
details remain governed by the open items in ADR 0007.
