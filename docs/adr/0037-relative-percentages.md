# ADR 0037: Use the left operand as the base for percentage adjustments

The calculator accepts postfix `%` in expressions sent to the existing
`POST /api/calculations` endpoint. A standalone percentage represents its
operand divided by 100. When adding or subtracting a percentage, use the
evaluated left operand as the base. This supports entering a markup or
discount directly. Success responses retain the existing float64 contract.

Apply the relative rule when the entire right operand of binary `+` or `-`
is a percentage. Parentheses around that operand preserve its meaning.
A unary sign preserves the rate. Multiplication and division consume it as a
fraction and produce an ordinary number. To calculate the rate first, apply
`%` to the grouped calculation.

Allow one postfix percent per operand. The API rejects `10%%` at byte offset 3.
Grouping permits an intentional second application. The editor ignores a
consecutive percent keypress and preserves pasted text for backend validation.

| Expression | Expected result |
| --- | ---: |
| `10%` | 0.1 |
| `200 * 10%` | 20 |
| `200 + 10%` | 220 |
| `200 - 10%` | 180 |
| `200 + (10%)` | 220 |
| `200 + 10% * 2` | 200.2 |
| `200 + -10%` | 180 |
| `200 + (-10% * 1)` | 199.9 |
| `(10%)%` | 0.001 |
| `200 + (10 * 2)%` | 240 |
| `200 + 10% - 10%` | 198 |

The last example follows existing left-to-right grouping. The discount
uses 220 as its base.
