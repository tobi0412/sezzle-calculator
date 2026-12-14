# Calculator test coverage

| Suite | Measured scope | Statement coverage |
| --- | --- | ---: |
| Go unit and HTTP integration tests | All backend packages, including server startup | 92.3% |
| Go calculator | Domain parsing and evaluation | 97.0% |
| Go HTTP adapter | Request validation and response mapping | 98.4% |
| Vitest with V8 coverage | React editor, API module, and presentation helpers | 83.94% |

The frontend suite measured 91.77% branch coverage. Vitest excludes the
React mount file and test files. Backend percentages include fuzz seed cases.
Browser journeys exercise server startup, editing, and real HTTP communication
separately. Regenerate the reports with the [README commands](../README.md#tests-and-coverage).
