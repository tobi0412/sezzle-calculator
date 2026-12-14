# ADR 0010: Require one unary sign and preserve token boundaries

- Status: Accepted
- Date: 2026-12-13

## Context

The interview proposed whitespace between tokens and decimal interpretation of
leading zeros, then compared unrestricted unary-sign composition with allowing
only one unary sign per operand.

The user selected one unary sign, requested API rejection of repeated unary
signs, and requested that repeated identical clicks or keystrokes leave only
one operator visible in the frontend. The scope of that UI rule needs to be
distinguished from valid binary-operator/unary-sign combinations.

## Decision

- Allow at most one unary `+` or `-` directly before a number or parenthesized
  expression. Reject unparenthesized unary chains, including `--3`, `++3`,
  `+-3`, and `-+3`.
- Allow explicit nesting through parentheses, such as `-(-3)`.
- A binary operator may be followed by one unary sign. Under the chosen grammar,
  `2 - -3` and `2--3` are valid subtraction of a negative operand and yield `5`.
- Allow spaces, tabs, and line breaks between tokens, but not inside numeric
  literals. Reject `1 2` and `1e -3`; do not remove whitespace to merge tokens.
- Interpret leading zeros in base 10: `007` means `7`.
- The domain parser rejects invalid submitted syntax. The API reports that
  failure rather than silently repairing the expression.

## Consequences

Unary restriction is contextual, not a ban on any pair of adjacent sign
characters. Whitespace does not change the distinction: `- -3` is invalid,
while `2 - -3` is valid.

The expression tree can still represent nested unary operations because
parenthesized nesting is supported. The restriction belongs to source syntax,
not to an evaluator rule forbidding a unary node from containing another.

## Subsequent frontend decision

[ADR 0011](0011-ignore-repeated-operator-input.md) confirms that every identical
consecutive operator click or keystroke is ignored, including a second minus
after `2-`. Entering the keys for `2--3` therefore produces `2-3`; users can
enter `2-(-3)` instead to subtract a negative value.

That frontend input rule does not change the API grammar defined here. Paste,
selection edits, whitespace-separated operator input, and other editing details
remain open. No frontend implementation has been selected.
