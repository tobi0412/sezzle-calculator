# ADR 0028: Continue from successful results with calculator-style input

- Status: Accepted
- Date: 2026-12-13

## Context

The interview compared an explicit Use result control with calculator-style
continuation. The user selected operator continuation from the full retained
result, fresh expressions on digit input, and ordinary editing after explicitly
editing the existing expression. Resulting expressions must be visible and
negative retained values must be parenthesized.

## Decision

- After a current request succeeds, allow calculator-style continuation from
  its full retained numeric result. An obsolete success cannot activate this
  mode or replace the retained value.
- In continuation mode, an arithmetic operator starts a visible expression
  consisting of a lossless encoding of the retained result followed by that
  operator. Do not reuse the rounded result display or silently keep a different
  operand behind the visible expression.
- Parenthesize negative retained values when forming a continuation expression.
  For example, continuing from negative three with multiplication produces
  `(-3)*`, not an ungrouped negative prefix.
- A digit in continuation mode starts a fresh expression with that digit rather
  than appending to the previously submitted expression or displayed answer.
- After inserting the continuation operator or fresh digit, return to ordinary
  expression editing. Further input follows the existing input rules.
- Explicitly editing the existing expression exits continuation mode and
  preserves ordinary editing behavior. The presence of an internally retained
  value must not cause later input to unexpectedly switch back to continuation.
- Keep continuation eligibility separate from retained numeric data and visible
  feedback. Exiting continuation mode need not change expression text or erase
  the retained value. Existing rules still clear feedback only on actual text
  changes; caret movement alone does not clear it.
- Building a continuation expression is an editing action, not calculation.
  It does not call the API until equals or Enter is explicitly activated.
- Use this interaction instead of adding the alternative Use result control.

The mode distinctions above describe behavior; they do not require a separate
controller class, state-machine library, or frontend arithmetic evaluator.

## Examples and verification

| Starting condition | Action | Required visible behavior |
| --- | --- | --- |
| Current success for `1/3`, displayed as `0.333333333333` | Multiplication | Show a lossless expression such as `0.3333333333333333*`. |
| Current success with retained result `-3` | Multiplication | Show `(-3)*`. |
| Current success with retained result zero | Addition | Show `0+`; zero is an available retained result. |
| Current success for `2+3` | Digit `7` | Start the expression `7`. |
| User has explicitly entered ordinary editing after success | Digit or operator | Edit the visible expression normally; do not substitute the retained result. |

Frontend unit tests own mode transitions, the resulting visible text, negative
parentheses, zero, full-value preservation, and absence of automatic API calls.
Use the existing full-precision browser journey to verify that continuing from
`1/3` with multiplication by three yields one through the actual backend. Do not
add a second complete arithmetic matrix to frontend tests.

## Open details

[ADR 0029](0029-parentheses-and-paste-after-success.md) settles parentheses, minus,
paste, and explicit editing gestures. [ADR 0030](0030-normalize-zero-in-success-responses.md) settles zero serialization.
Nonzero result encoding and explicit reset behavior remain open.
