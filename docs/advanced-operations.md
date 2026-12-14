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
| An evaluated negative base requires an integer-valued exponent. Check the exponent as a fraction before applying the [power size limit](domain-model.md). | `(-2)^3` gives -8. `(-8)^(1/3)` gives `MATH_ERROR`. `0^-2` gives `DIVISION_BY_ZERO`. `10^400` overflows and `10^-400` yields 0. |
| Apply one postfix percent per operand. Use parentheses to express a second application. | `10%%` is a syntax error at byte 3. `(10%)%` gives 0.001. A second consecutive percent keypress leaves one visible percent. Paste preserves both for backend validation. |
| In continuation mode, `^` and `%` append to the full retained operand. A typed radical acts like the radical key. Typing the function name starts a fresh expression. | From 9, percent shows `9%`; typing `sqrt(16)` starts that expression. Each waits for equals. Existing selection, paste, and request-invalidation rules apply. |

## Implementation outline

The [parser](../backend/calculator/parser.go) preserves byte positions for both
root spellings and parses signed powers. For example, `2^-2^2` groups as
`(2^-2)^2` and gives `0.0625`. The [evaluator](../backend/calculator/calculator.go)
recognizes percentage operands before applying the surrounding operator.
[ADR 0041](adr/0041-rational-arithmetic.md) defines exact and approximate operations.

The [HTTP adapter](../backend/api/handler.go) maps undefined operations to
`MATH_ERROR`. The [API client](../frontend/src/api.ts) validates the response.
The [editor](../frontend/src/editor.ts) handles keypad and keyboard input, including
inserting `0.` after `^` or `√` when a decimal starts an operand.

The [mobile browser test](../frontend/e2e/calculator.spec.ts) submits `200+10%`,
checks `220`, then applies the radical key to the retained result.
