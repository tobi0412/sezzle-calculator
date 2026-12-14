# ADR 0033: Equals after success evaluates the visible expression again

Accepted on 2026-12-13.

After success, keep the submitted expression in the editor. Activating the
equals button, keyboard equals, or Enter sends that visible text through the
ordinary submission path with a fresh request identity. For `2+3`, both
submissions send `2+3` and both successes display `5`. Compound expressions
follow the same rule.

A pending submission still suppresses additional submit commands. After a
success, an arithmetic operator still starts a visible expression using the
retained result. These rules let the frontend handle equals without storing or
inferring a last operation. [Pending requests](0026-ignore-pending-duplicate-submissions.md)
and [result continuation](0028-calculator-style-result-continuation.md)
