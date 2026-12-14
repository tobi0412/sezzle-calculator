# ADR 0039: Accept radical notation and the sqrt function

Accept both `√` followed by one operand and `sqrt(...)` with a parenthesized
argument. The React keypad inserts the literal `√` character. Users can type
`sqrt(...)` on a keyboard or paste either spelling. Both spellings represent
the same unary operation in Go.

A bare radical consumes one number or parenthesized expression. A following
power or percent applies to the root. For example, `√9%` gives 0.03 and
`√(9%)` gives 0.3. The same scope means `√(-3)^2` fails at the negative
argument, while `√((-3)^2)` gives 3.

| Expression or action | Expected behavior |
| --- | --- |
| Press `√`, then `9` in an empty editor | Show `√9`. Submit that exact text on equals and display 3. |
| `√(9+7)` or `sqrt(9+7)` | Return 4. |
| `√9+7` | Return 10. |
| `2*√9` or `2*sqrt(9)` | Return 6. |
| `2√9` or `2sqrt(9)` | Reject implicit multiplication. |
| `√` alone | Report a missing operand at end-of-input, UTF-8 byte offset 3. The editor caret belongs immediately after the radical. |

The existing calculation endpoint receives the visible expression on explicit
submission. Syntax positions refer to that submitted spelling.

## Using the square-root key after a result

While continuation is active, pressing the radical key creates the visible
expression `√(value)` using the full retained API result. The parentheses enclose
the operand, including its sign. The editor then returns to ordinary editing.
The user can edit the generated expression or submit it with equals or Enter.
Typing the literal radical follows the keypad rule. Typing the function name
starts a fresh expression, so typing `sqrt(16)` after a result submits
`sqrt(16)` when the user presses Enter.

| Starting state | After pressing `√` | On explicit submission |
| --- | --- | --- |
| `5+4` returned 9 | `√(9)` | Return 3. |
| `1/3` displayed as `0.333333333333` | `√(0.3333333333333333)` | Send that exact expression. |
| The retained result is -1 | `√(-1)` | Return `MATH_ERROR` under [ADR 0040](0040-math-error.md). |

Each keypress above makes zero API calls until the user submits. After an
explicit caret move or selection, the same key inserts a radical at the caret
or replaces the selection using ordinary editing rules.
