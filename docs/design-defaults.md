# Routine design defaults for review

These are working choices selected under the calculator's confirmed design.
Each row can be reviewed together with the others.

| Area | Working default |
| --- | --- |
| Display | Use `toPrecision(12)`, then trim only trailing fractional zeros and an empty decimal point from the significand. Preserve integer zeros and the exponent. Examples include `1000`, `1.25`, and `1e+12`. |
| Continuation | Encode the retained number with `String(result)`. Both decimal and scientific forms fit the grammar. Wrap negative operands in parentheses. |
| Editor | Use native selection, copy, undo, and keyboard composition. When Enter commits composed text, let the editor finish composition. Use a labeled expression field and a keypad that fits narrow screens. |
| Go and HTTP | Keep private node and operator types in the calculator package. Wire the handler to Calculate through its function argument using Go's standard HTTP server. The frontend calls the relative API path with a development proxy. |
| Verification | Use Go's test and coverage tools, Vitest and React Testing Library for frontend units, and Playwright for the agreed browser journeys. Generate separate Go and frontend coverage reports with reproducible commands. |

Additional working defaults for the implementation review:

- **Editing and reset.** Apply typed-operator suppression at the insertion point after accounting for a selection. Whitespace separates consecutive input. Clear resets the editor, retained result, and feedback and invalidates any pending request. A new submission shows pending feedback until its current response arrives. Users can retry with the normal submit command.
- **Evaluation and numeric checks.** Visit binary operands left to right, then apply the operation to the resulting values. Use independently specified float64 expectations in calculator tests, including exact outcomes for representable examples, underflow, and the defined error cases.
- **Coverage and delivery.** Produce Go coverage with `go test -coverprofile=coverage.out ./...` and `go tool cover -html=coverage.out -o coverage.html` from the backend module. Produce the frontend HTML report with Vitest coverage. Include report commands and setup in the README, and summarize browser journeys separately.
