# Calculator test coverage

| Suite | Measured scope | Statement coverage |
| --- | --- | ---: |
| Go unit and HTTP integration tests | All backend packages, including server startup | 93.3% |
| Go calculator | Domain parsing and evaluation | 97.2% |
| Go HTTP adapter | Request validation and response mapping | 98.4% |
| Vitest with V8 coverage | React editor, API module, and presentation helpers | 83.94% |

The frontend suite measured 91.77% branch coverage. Vitest excludes the
React mount file and test files. Backend percentages include fuzz seed cases.
Browser journeys exercise server startup, editing, and real HTTP communication
separately. Regenerate the reports with the [README commands](../README.md#tests-and-coverage).

## Verification on 2026-12-14

Go 1.27.1 and Node.js 22.22.0 were used for this run. All Go suites and 23
Vitest tests passed. The Go command package has 0% unit statement coverage.
All five Playwright journeys passed in Chrome against both the local server
and the Docker Compose build, including mobile layout and error correction.
Browser runs do not contribute to the statement percentages above.
