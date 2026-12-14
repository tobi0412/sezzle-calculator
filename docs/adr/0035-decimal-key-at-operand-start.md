# ADR 0035: Insert a leading zero when starting a decimal operand

Accepted on 2026-12-13.

In the expression editor, pressing the keyboard or keypad decimal key at the
start of an operand inserts the two visible characters `0.`. The caret lands
after the point. This applies at the start of the expression, after an opening
parenthesis, and after an arithmetic operator or unary sign. It also applies
with intervening token whitespace. Within a numeric literal the ordinary
decimal key inserts a point, so typing `12.5` produces `12.5`. An exponent
sign, as in `1e-`, belongs to the literal.

After success, pressing the decimal key in continuation mode starts a fresh
`0.` expression. The next digit completes the fraction. During explicit editing,
use the insertion position in the existing text. The same prefix rule applies
when replacing a selection, for example selecting the `4` in `2*4` and typing
`.5` produces `2*0.5`.

Paste keeps its existing text policy. Pasting `.5` into an empty editor leaves
`.5` visible. Explicitly submitting either `.5` or the incomplete `0.` yields
422 Unprocessable Content with `INVALID_EXPRESSION`. Submitting `0.5` succeeds.
The existing literal grammar applies to every API caller.
[Strict decimal literals](0009-strict-decimal-literals.md)
