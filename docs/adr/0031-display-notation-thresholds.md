# ADR 0031: Choose result notation after display rounding

- Status: Accepted
- Date: 2026-12-13

Round the retained result to 12 significant digits for display. Choose the
notation using the magnitude of those rounded digits. Display zero as `0`.
For nonzero results use ordinary decimal notation from `1e-6` inclusive to
`1e12` exclusive. Use scientific notation outside that interval. The same
thresholds apply to negative results.

| Retained API value | Display behavior |
| --- | --- |
| `1e-7` | Scientific, as in `1e-7` |
| `-0.000001` | Ordinary decimal, including the minus sign |
| `999999999999` | Ordinary decimal |
| `1e12` | Scientific |
| `999999999999.75` | Rounds up to the upper cutoff and uses scientific notation |
| `9.999999999999e-7` | Rounds up to the lower cutoff and uses ordinary decimal notation |

The presentation helper can select the notation from the rounded decimal
exponent. This also handles a finite input whose rounded decimal digits would
overflow if converted back to a binary number. Continuation uses the retained
API value. [ADR 0032](0032-display-rounding-ties.md) settles exact ties.
[Working defaults](../design-defaults.md) cover trailing zeros.
