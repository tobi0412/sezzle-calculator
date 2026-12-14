# ADR 0030: Serialize either sign of zero as JSON 0

- Status: Accepted
- Date: 2026-12-13

After a successful calculation, the HTTP adapter writes either sign of exact
zero as the JSON number `0`. All other finite results keep their evaluated
value, including subnormal numbers. The calculator uses standard float64 signs
throughout evaluation and rejects division by either sign of zero.

| Submitted expression | HTTP outcome | Frontend behavior |
| --- | --- | --- |
| `-0` or `-1e-400` | 200 OK with `{"result":0}` | Retain and display `0`. Multiplication starts the visible expression `0*`. |
| `1/(-0)` | 422 Unprocessable Content with `DIVISION_BY_ZERO` | Show the calculation error. |

The sign of a zero result carries through the domain up to the response boundary.
Clients receive one representation of zero for display and continuation.
