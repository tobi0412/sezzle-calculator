# Advanced calculator operations

The calculator supports powers, square roots, and percentages through
the existing `POST /api/calculations` endpoint. Accepted
behavior and acceptance examples are in the decisions for [relative
percentages](adr/0037-relative-percentages.md), [power grouping and percent
precedence](adr/0038-power-precedence-and-grouping.md), [square-root
entry](adr/0039-square-root-entry.md), and [math errors](adr/0040-math-error.md).

## Accepted rules for combined operations and input

| Rule | Acceptance examples |
| --- | --- |
| A bare radical consumes one number or parenthesized operand before a following power or percent. | `√9%` gives 0.03. `√(9%)` gives 0.3. `√(-3)^2` fails at the root. `√((-3)^2)` gives 3. |
| A unary sign on a percentage preserves the rate for an additive adjustment. An intervening multiplication or division produces an ordinary number. | `200 + -10%` gives 180. `200 + (-10)%` also gives 180. `200 + (-10% * 1)` gives 199.9. |
| An evaluated negative base requires an integer-valued exponent. Evaluate exponents as float64; there is no rational-number representation. | `(-2)^3` gives -8. `(-8)^(1/3)` gives `MATH_ERROR`. `0^-2` gives `DIVISION_BY_ZERO`. `10^400` overflows and `10^-400` yields 0. |
| Apply one postfix percent per operand. Use parentheses to express a second application. | `10%%` is a syntax error at byte 3. `(10%)%` gives 0.001. A second consecutive percent keypress leaves one visible percent. Paste preserves both for backend validation. |
| In continuation mode, `^` and `%` append to the full retained operand. A typed radical acts like the radical key. Typing the function name starts a fresh expression. | From 9, percent shows `9%`; typing `sqrt(16)` starts that expression. Each waits for equals. Existing selection, paste, and request-invalidation rules apply. |

## Implementation outline

1. **Go parsing.** Extend the tokenizer and Pratt parser in
   `backend/calculator/parser.go` with infix `^`, postfix `%`, the three-byte
   radical token, and lowercase `sqrt` with one parenthesized argument. Preserve
   original byte offsets. Reuse the existing parentheses depth counter for
   function arguments. Handle a leading sign separately from a signed exponent
   so `-2^2`, `2^-2`, and left-grouped `2^-2^2` produce -4, 0.25, and
   0.0625 respectively. Keep scientific exponent signs inside numeric tokens.
2. **Go evaluation.** Extend the private unary and binary operations in
   `backend/calculator/calculator.go`. Both root spellings build the same unary
   expression. Keep a percent expression identifiable until its enclosing
   operation consumes it. For a relative adjustment, evaluate the left operand
   once, divide the rate by 100, multiply by the base, then add or subtract.
   Check each arithmetic step for overflow. Apply the explicit zero and
   negative-base rules before returning a power result.
3. **HTTP and client contract.** Add the `MathError` mapping in
   `backend/api/handler.go` and the matching 422 code in `frontend/src/api.ts`.
   Keep the existing request schema, validation order, and error envelope.
4. **React input.** Add accessible Power, Square root, and Percent keys in
   `frontend/src/Calculator.tsx`. Route keypad and keyboard edits through
   `frontend/src/editor.ts`, including operand-start decimal insertion after
   `^` and `√`. Preserve selection and the exact submitted text. Use the
   existing byte-to-editor mapping for syntax feedback. Submit through the
   existing equals and Enter path.
5. **Tests and delivery.** Extend the existing Go calculator tables with the
   ADR examples, malformed inputs, signed powers, finite-result boundaries,
   and a literal radical near the byte and parentheses limits. Keep the original
   arithmetic regression cases. Add one stubbed handler mapping test and a
   real HTTP case for the new error. Frontend API tests cover the status/code
   pair; editor and component tests cover visible text, keyboard/keypad parity,
   retained precision, explicit submission, and the caret at UTF-8 offset 3
   after a lone radical. Add a mobile browser journey entering `200+10%`,
   submitting for 220, then pressing `√` and explicitly submitting the
   continuation. Run the existing suites, refresh both measured coverage
   reports, and add an advanced-expression example to the README at delivery.
