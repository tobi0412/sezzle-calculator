# Frontend behavior

Status: Accepted design requirements for the frontend.

## Result value and display

Retain the full numeric API result for subsequent calculations and derive the
display using at most 12 significant digits. Do not reconstruct a calculation
value from rounded display text. See
[ADR 0007](adr/0007-separate-result-value-from-display.md).

Choose notation after display rounding. Zero displays as `0`. For a nonzero
rounded magnitude, use ordinary decimal notation in `[1e-6, 1e12)` and
scientific notation outside it. For example, `999999999999.75` rounds to
the upper cutoff, so its display uses scientific notation while continuation
still uses `999999999999.75`. [ADR 0031](adr/0031-display-notation-thresholds.md)

At an exact tie, round the 12-digit display away from zero. Continue from
the full retained number. [ADR 0032](adr/0032-display-rounding-ties.md)

Formatting, encoding, and editor defaults are grouped in the
[design review](design-defaults.md).

## Completed feedback after editing

Any actual expression change clears the displayed result, previous error
message, and error-specific syntax highlighting. Keep the full numeric result
internally for deliberate reuse; clearing visible feedback does not erase or
round it. Do not replace the cleared display with a previous-result panel. See
[ADR 0027](adr/0027-clear-completed-feedback-on-edit.md).

For example, changing `2+3` to `2+4` after receiving `5` hides the displayed `5`
but preserves the numeric value internally. Editing does not request a new
calculation. Restoring the original text does not automatically restore old
feedback; explicit submission is still required.

Whitespace changes count as expression changes. Caret moves and ignored inputs
that leave text unchanged preserve feedback. Changes made while pending also
follow the request-invalidation rules below. Result reuse follows the accepted
continuation mode below. Clear resets the field, feedback and retained value and aborts any current request.

## Calculator-style continuation

A current successful calculation enables continuation from its full retained
value. An arithmetic operator replaces the expression with a visible, lossless
encoding of that value followed by the operator. A digit starts a fresh
expression. Both actions return the input to ordinary editing; neither submits
automatically. See
[ADR 0028](adr/0028-calculator-style-result-continuation.md).

Parenthesize negative retained values: from negative three, multiplication
produces `(-3)*`. From the result of `1/3`, multiplication produces an expression
such as `0.3333333333333333*`, even though the separate result display was rounded
to `0.333333333333`. The visible expression must contain the value that will
actually be submitted. Both signs of zero arrive as JSON `0`. Retain and display `0` and continue
with `0*` on multiplication. Nonzero values use `String(result)`.

Explicitly editing the existing expression exits continuation mode. Later
operators and digits then edit that expression normally. Keeping a retained
numeric value does not make continuation automatically active again. Leaving
the mode without changing text does not clear displayed feedback; an actual
text change does, under ADR 0027. Obsolete successes cannot activate the mode.

### Powers, percentages, and square roots

The square-root key wraps the full retained result in continuation mode.
After `5+4 = 9`, pressing `√` shows `√(9)`. Pressing equals submits it.
Typing the radical character has the same effect. Typing `sqrt(16)` after
a result starts that fresh expression. In ordinary editing the key inserts a
literal `√`. Power and percent append to the full retained operand. From 9
they produce `9^` and `9%`, respectively. Each edit waits for submission.
[ADR 0039](adr/0039-square-root-entry.md)

### Parentheses, minus, paste, and explicit editing

While continuation is active, either parenthesis or an accepted paste starts
a fresh expression and returns the input to ordinary editing. User-directed
editing of the existing expression takes precedence. [ADR 0029](adr/0029-parentheses-and-paste-after-success.md)

| Input or action | Behavior |
| --- | --- |
| `-` immediately after success | Binary subtraction from the retained result, just like the other continuation operators; from `-3`, show `(-3)-`. It does not negate the answer. |
| Start a fresh negative expression | Enter a parenthesis and then unary minus, for example `(-2)`, or explicitly select/replace the old expression with `-2`. |
| A parenthesis in continuation mode | Start a fresh expression with that parenthesis; do not infer multiplication or balance parentheses automatically. A lone closing parenthesis remains invalid when submitted. |
| Paste in continuation mode | Start a fresh expression from the pasted text. Preserve operator sequences instead of simulating repeated keypresses; pasted `2--3` stays `2--3`. Do not submit automatically. |
| Paste in ordinary editing | Replace the selection or insert at the caret, preserving the pasted text subject to the equals rule below. |
| Paste containing `=` | Reject the paste as a whole without changing the expression or submitting. Do not silently strip equals signs or treat pasted text as keyboard commands. |
| User clicks/taps in the editor, moves the caret, selects text, or uses Backspace/Delete | Leave continuation mode and handle the action as ordinary editing. A programmatic focus/selection change is not user editing intent. |

## Decimal entry

On the keyboard and keypad, the decimal key starts a new operand with visible
`0.`. Typing `2*.5` yields `2*0.5`, and typing `-.5` in an empty editor
yields `-0.5`. After success, the decimal key starts a fresh `0.` expression.
An accepted paste preserves its text. Calculation occurs on explicit submission.
[ADR 0035](adr/0035-decimal-key-at-operand-start.md)

## API communication and outcomes

One plain API function owns request construction, runtime response validation,
and communication-failure classification. It returns a promise of a
discriminated union, as accepted in
[ADR 0023](adr/0023-typed-frontend-api-outcomes.md).

| Outcome | Meaning and data |
| --- | --- |
| Success | A validated finite numeric result, retained without display rounding. |
| API rejection | An unsuccessful HTTP response with a usable API error: HTTP status, application code, message, and optional syntax byte position. |
| Network failure | Communication failed without a usable API response. |
| Invalid response | A response was received but cannot be used under the response contract. |
| Cancellation | The request was cancelled; this remains distinct from an API rejection or communication failure. |

Expected failures are explicit return values rather than exceptions used for
normal UI control flow. This does not require hiding programming defects as
network failures. Outcome tags classify client behavior and are not additional
backend application error codes.

React owns interaction state. Input filtering, formatting, and byte-to-editor
position conversion remain separate from the API function. Components consume
typed outcomes rather than raw HTTP responses. API-module tests control
transport responses; UI tests control the resulting typed outcomes.

The API function preserves full result values and usable server error details.
It does not convert a syntax position to an editor index. Unusable optional
position metadata omits highlighting while retaining an otherwise usable API
error, following the position rules below.

Ignore additional response fields and validate known status/code pairs. An
unfamiliar code in a valid HTTP error envelope uses the server's message as
text. Only a recognized syntax error can trigger editor highlighting.
[Response compatibility](api-contract.md#response-compatibility)

## Explicit submission

Submit through the calculator's on-screen `=` button, Enter, or keyboard `=`,
using one shared submission path. Keyboard `=` is a submission command and
never inserts an equals character into the expression. Editing alone never
triggers a calculation, including after a typing pause. See
[ADR 0024](adr/0024-explicit-calculation-submission.md) and
[ADR 0026](adr/0026-ignore-pending-duplicate-submissions.md).

Submit the expression snapshot without trimming or rewriting it, and retain
that snapshot for response handling and syntax highlighting. An incomplete edit
such as `2 +` reaches backend validation only when submitted. Calculation stays
on the backend; the submission policy does not add frontend arithmetic logic.

A single submission activation must not accidentally dispatch twice through
overlapping event handlers.

## Duplicate submission while pending

Once a request succeeds, the editor still holds the submitted expression.
The next equals or Enter submits that visible expression with a fresh request
identity. For example, two completed submissions of `2+3` each display `5`.
The suppression below applies only during the current pending request.
[ADR 0033](adr/0033-resubmit-visible-expression.md)

While the current expression has a current pending request, disable the
on-screen equals button. Enter and keyboard equals are no-ops, including
preventing equals-character insertion. Do not queue a submission, restart or
cancel the current request, change its identity, or clear its loading state.
The shared submission path must enforce this rule even before a visible button
state update, so rapid commands cannot dispatch duplicates.

Editing remains enabled and follows the invalidation rules below. Once an edit
invalidates the current request, pending-based suppression ends immediately;
the user can explicitly submit the edited expression even if the old transport
request is still unsettled. Current-request completion also ends suppression.
Caret moves and ignored inputs that leave the text unchanged do not end it.

## Pending requests and expression changes

Keep editing enabled during a pending calculation. Each newly started request
has a fresh identity and an exact submitted expression snapshot. The identity is
independent of the expression text. See
[ADR 0025](adr/0025-invalidate-pending-requests-on-edit.md).

Any actual expression change invalidates the pending identity, immediately
clears its loading state, and attempts cancellation. Do not wait for cancellation
to complete. Require a new explicit submission to calculate the edited text.
Undoing an edit or otherwise restoring the submitted text does not revive the
old identity. Whitespace edits also invalidate it; caret moves and ignored
inputs that leave the text unchanged do not.

Before applying any asynchronous outcome or completion cleanup, check that its
identity is still current. Obsolete outcomes cannot change results, the retained
numeric value, errors, highlighting, or loading state. This applies to successful
responses, API rejections, communication failures, and cancellation alike.
Cancellation is attempted to stop obsolete work; the identity check enforces
correctness even if the old request still completes.

| Event | Required behavior |
| --- | --- |
| Start request A | Record A's identity and submitted text; show A as pending. |
| Submit again while unchanged A is pending | Ignore the command; preserve A, its loading state, and the expression text. |
| Change the expression while A is pending | Invalidate A, clear its loading state, attempt cancellation, and wait for explicit resubmission. |
| Restore A's original text | Keep A invalid; matching text does not make its response current. |
| Explicitly start request B after the edit | Give B a fresh identity and snapshot; show B as pending. |
| A completes while B is pending | Ignore A entirely, including cleanup that could clear B's loading state. |
| Current B completes | Handle B's typed outcome and end B's loading state. |
| A completes after B | Ignore A; preserve the state produced by B. |

This policy governs pending requests. Previously completed feedback is cleared
on an expression change under ADR 0027; the full retained numeric value survives
that clearing for deliberate reuse.

## Repeated operator input

Ignore every identical consecutive operator click or keystroke for `+`, `-`,
`*`, `/`, `^` and `%`, even if a repeated sign could be valid API syntax. Typing the
keys for `2--3` produces `2-3`; users can enter `2-(-3)` to subtract a negative
value. Repeated numeric digits remain possible. Paste preserves repeated operators. The editor checks the character immediately before the selection. Whitespace breaks adjacency. See
[ADR 0011](adr/0011-ignore-repeated-operator-input.md).

## Syntax-error positions and highlighting

[ADR 0016](adr/0016-error-codes-and-syntax-positions.md) defines optional syntax
error positions as zero-based UTF-8 byte offsets into the exact decoded
expression submitted to the API, including whitespace. End-of-input is the
expression's UTF-8 byte length; position 0 is valid even for empty input.

Browser selection APIs use UTF-16 code-unit indices, so a byte position must
not be passed directly to a selection API. A single point also does not define
the length of an entire token. The frontend maps it to a whole code point or an
end-of-input caret as follows:

1. Retain the exact submitted expression snapshot. Obtain it from the same
   editor value against which selection indices are measured. In a textarea,
   use its API value after the browser's line-ending handling; do not keep a
   different CRLF representation for the request.
2. Treat a missing position as no location. Validate a supplied position as an
   integer between zero and the UTF-8 byte length, inclusive.
3. Walk the submitted string by Unicode code point, accumulating both UTF-8
   byte widths and UTF-16 code-unit widths. At the requested byte boundary,
   the accumulated UTF-16 width is the selection start.
4. Before end-of-input, use the next whole code point's UTF-16 width for the
   selection end. An astral character requires two code units. Do not highlight
   half a surrogate pair.
5. At end-of-input, use the editor string's UTF-16 length for both start and
   end, producing a caret rather than selecting a previous character.
6. For negative, fractional, out-of-range, or mid-code-point offsets, omit
   highlighting and retain the error message. Do not clamp or guess a location.
7. Only apply a highlight from a current request to its matching submitted text.
   The request identity must still be current; text equality alone is insufficient.
   An edit invalidates that request even if the user later restores the text.

Conversion is a pure text operation; it does not parse or evaluate arithmetic.
Keep original API byte positions distinguishable from the derived editor range.
Do not trim or normalize the expression between submission and conversion.

These selection conventions follow the
[HTML selection API](https://html.spec.whatwg.org/multipage/form-control-infrastructure.html#textFieldSelection).

## Mapping examples and verification requirements

Selection ranges below use UTF-16 indices with an exclusive end.

| Submitted text | API byte position | Editor range | Behavior |
| --- | --- | --- | --- |
| `2 + * 3` | 4 | `[4, 5)` | Highlight `*`. |
| `2 +` | 3 | `[3, 3)` | End-of-input caret. |
| Empty string | 0 | `[0, 0)` | Empty-input caret; zero is not treated as missing. |
| `é+💥` | 0 | `[0, 1)` | Highlight the whole accented character. |
| `é+💥` | 3 | `[2, 4)` | Highlight the whole astral character. |
| `é+💥` | 7 | `[4, 4)` | End-of-input after multibyte characters. |
| `é+💥` | 4 | None | Invalid offset inside a UTF-8 encoding; show the message only. |

Unicode examples exercise the mapping contract, not acceptance of those symbols
as arithmetic. Tests must also cover omitted positions, whitespace, JSON-escaped
input, invalid metadata, line endings, and text changed while a request is in
flight. Browser verification must confirm actual selection/caret placement;
helper-level checks alone do not establish correct UI integration.

## Verification boundary

Keep thorough frontend unit tests for communication, presentation helpers, and
UI behavior, with a frontend coverage report. A few browser journeys use the
actual backend and verify user-visible integration, including real highlighting.
Avoid repeating the complete calculator or HTTP validation matrix in the browser.
See [testing-strategy.md](testing-strategy.md) and
[ADR 0022](adr/0022-testing-boundaries-and-function-injection.md).

## Remaining design

Remaining keyboard and editing details, feedback when resubmitting unchanged text,
explicit reset behavior, timeout/retry behavior, and communication-error presentation.
