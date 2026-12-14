# ADR 0032: Round exact display ties away from zero

Accepted on 2026-12-13.

Round the finite API number once to 12 significant decimal digits. At an exact
midpoint choose the candidate with the larger absolute value. Determine ties
from the numeric value received, then select notation from the rounded digits
under [ADR 0031](0031-display-notation-thresholds.md).

| Retained result | Display | Visible expression after pressing multiplication |
| --- | --- | --- |
| `123456789012.5` | `123456789013` | `123456789012.5*` |
| `-123456789012.5` | `-123456789013` | `(-123456789012.5)*` |

The API result supplies the operand for continuation. The presentation helper
owns rounding. JavaScript's `toPrecision(12)` implements both the chosen tie
rule and the notation cutoffs. [ECMAScript specification](https://tc39.es/ecma262/multipage/numbers-and-dates.html#sec-number.prototype.toprecision)
