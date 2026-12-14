# ADR 0038: Group powers from left to right

Use binary `^` for exponentiation. Group a chain of powers from the left.
Exponentiation binds more tightly than a leading unary sign and than
multiplication or division. An exponent can begin with a single unary sign.
Parentheses explicitly select a different base or exponent.

Postfix `%` binds more tightly than `^`. In `2^10%`, the exponent is
`10 / 100`. Write `(2^10)%` to apply the percentage to the completed power.

| Expression | Grouping | Expected result |
| --- | --- | ---: |
| `-2^2` | `-(2^2)` | -4 |
| `(-2)^2` | The sign belongs to the grouped base. | 4 |
| `2^-2` | `2^(-2)` | 0.25 |
| `2^3^2` | `(2^3)^2` | 64 |
| `2^(3^2)` | The exponent is 9. | 512 |
| `2 * 3^2` | `2 * (3^2)` | 18 |
| `4^50%` | `4^(50%)` | 2 |
| `2^10%` | `2^(10%)` | Approximately 1.0717734625362931 |
| `(2^10)%` | `1024 / 100` | 10.24 |

The four original binary operators keep their grouping under
[ADR 0008](0008-precedence-and-explicit-multiplication.md). The rule that
continued negative results appear in parentheses also applies to powers.
From a retained result of -2, entering `^` and then `2` produces the visible
expression `(-2)^2`.
