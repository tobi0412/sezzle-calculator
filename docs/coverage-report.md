# First-delivery coverage

| Suite | Measured scope | Statement coverage |
| --- | --- | ---: |
| Go unit and HTTP integration tests | All backend packages, including server startup | 91.2% |
| Go calculator | Domain parsing and evaluation | 97.7% |
| Go HTTP adapter | Request validation and response mapping | 98.4% |
| Vitest with V8 coverage | React editor, API module, and presentation helpers | 83.33% |

The frontend suite measured 87.59% branch coverage. Vitest excludes the
React mount file and test files. Backend percentages include fuzz seed cases.
Browser journeys exercise server startup, editing, and real HTTP communication
separately. Regenerate the reports with the [README commands](../README.md#tests-and-coverage).
