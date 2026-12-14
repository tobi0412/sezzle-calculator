# ADR 0011: Ignore identical repeated operator input in the frontend

- Status: Accepted
- Date: 2026-12-13

## Context

[ADR 0010](0010-single-unary-sign-and-token-spacing.md) rejects direct unary
chains while accepting a binary operator followed by one unary sign. The user
also requested that duplicate operator clicks or keystrokes leave one operator
visible.

The interview distinguished suppressing only invalid repetitions from ignoring
every identical consecutive operator. The user selected the latter, including
its effect on typing an otherwise valid expression such as `2--3`.

## Decision

- For consecutive operator-button clicks or typed operator input, ignore a
  repeat of the same operator symbol. This applies to `+`, `-`, `*`, `/`, `^` and `%`.
  The editor also ignores a second `√` at a collapsed caret.
- Keep the expression and its displayed text unchanged when that repeated
  input is ignored; leave one instance of the operator visible.
- Apply this behavior regardless of whether the repeated symbol could have
  been a valid unary sign after a binary operator.
- Keep this rule in frontend input handling. It is not an API normalization
  rule and does not change the accepted backend expression grammar.
- Users can enter subtraction of a negative operand as `2-(-3)`.

## Examples

| Input action | Frontend expression afterward |
| --- | --- |
| Enter `-`, then enter `-` again. | `-` |
| Enter `2-`, then enter `-` again. | `2-` |
| Enter `2*`, then enter `*` again. | `2*` |
| Enter the keys `2`, `-`, `-`, `3` consecutively. | `2-3`, which evaluates to `-1` when submitted. |
| Enter `2-(-3)`. | `2-(-3)`, which evaluates to `5` when submitted. |

The rule concerns repeated operator input, not repeated numeric digits. It does
not authorize rewriting unrelated parts of an expression.

## Consequences

Interactive entry is deliberately more restrictive than the backend language.
A direct API request containing `2--3` remains valid and yields `5`. A direct
API request containing `--3` remains invalid. The backend validates the actual
submitted expression without applying frontend editing conveniences.

Frontend tests must protect the ignored-input behavior for clicks and typing;
backend tests must protect the distinct expression semantics. Input filtering
does not replace authoritative domain validation or require frontend arithmetic.

## Related decisions and implementation

The [editor](../../frontend/src/editor.ts) checks the character immediately before the
selection. Whitespace breaks adjacency. Paste preserves repeated operators.
