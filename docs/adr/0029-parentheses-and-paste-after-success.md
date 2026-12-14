# ADR 0029: Start fresh with parentheses or paste after success

- Status: Accepted
- Date: 2026-12-13

While continuation is active, either parenthesis or an accepted paste starts
a fresh visible expression. This lets the user type a new group or paste a whole
calculation in one action. A lone closing parenthesis stays visible for editing
and produces a syntax error if submitted alone. Submission remains explicit.

An immediate minus continues with binary subtraction. To start with a negative
operand, enter a group such as `(-2)`, paste `-2`, or select the existing text
and replace it. A user gesture to position the caret, select text, or delete
returns the editor to ordinary editing. Programmatic focus preserves continuation.

Treat clipboard text as one edit. In ordinary editing it replaces the selection
or inserts at the caret. Preserve sequences such as `2--3` in both modes.
Reject the entire paste if it contains `=`. Rejection preserves the expression
and makes no submission.

The [frontend behavior table](../frontend-behavior.md) defines these inputs.
