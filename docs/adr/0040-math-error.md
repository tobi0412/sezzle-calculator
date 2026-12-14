# ADR 0040: Report operations with no real result as MATH_ERROR

The calculator evaluates real-valued expressions. Taking the square root of
a negative argument produces the named kind `MathError` on the existing
calculator error type. HTTP maps that kind to `422 Unprocessable Content`
with application code `MATH_ERROR`. The UI displays the message. Arithmetic
errors omit the syntax position.

Zero raised to zero is undefined in this calculator. Check the evaluated
base and exponent, including either sign of zero. This rule takes priority
over the usual result of 1 for a nonzero base raised to zero.

A negative base requires an integer exponent. Check the evaluated fraction
before using the float64 fallback under [ADR 0041](0041-rational-arithmetic.md).
For example, `(-2)^1.0000000000000001` produces `MATH_ERROR`. Zero raised to a
negative exponent requires a reciprocal and produces `DIVISION_BY_ZERO`.

| Expression | Expected API outcome |
| --- | --- |
| `sqrt(-1)`, `√(-1)`, or `sqrt(1-2)` | 422 with `MATH_ERROR`. Example message: “Square root requires a nonnegative argument.” |
| `sqrt(0)` or `sqrt(-0)` | 200 with `{"result":0}`. |
| `0^0`, `(-0)^0`, or `(2-2)^(3-3)` | 422 with `MATH_ERROR` and no position. |
| `2^0` | 200 with `{"result":1}`. |
| `(-2)^3` | 200 with `{"result":-8}`. |
| `(-8)^(1/3)` | 422 with `MATH_ERROR`. The evaluated exponent is nonintegral. |
| `0^-2` | 422 with `DIVISION_BY_ZERO`. |
| `10^400` | 422 with `NUMERIC_OUT_OF_RANGE`. |
| `10^-400` | 200 with `{"result":0}` under the float64 underflow rule. |
| `sqrt(-1` | 422 with `INVALID_EXPRESSION` at byte offset 7. Parsing completes before evaluation. |
| `sqrt(1e308*1e308)` | 422 with `NUMERIC_OUT_OF_RANGE`. Evaluating the argument overflows. |
| `sqrt(1/0)` | 422 with `DIVISION_BY_ZERO`. Evaluating the argument fails at the division. |
