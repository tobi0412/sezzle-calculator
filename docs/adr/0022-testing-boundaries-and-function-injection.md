# ADR 0022: Separate test responsibilities and inject the calculation function

- Status: Accepted
- Date: 2026-12-13

## Context

The interview compared HTTP tests using the real calculator throughout with
isolated handler tests using calculation stubs and focused integration tests.
The user selected stubbed calculation functions for handler unit tests,
requested checks that invalid requests never invoke calculation, and added
focused integration and browser-to-backend verification.

## Decision

- Keep thorough calculator unit tests through Calculate, with targeted internal
  tests where useful and native Go fuzzing for robustness alongside explicit
  correctness cases.
- Give HTTP handler construction a plain calculation-function dependency with
  signature `func(string) (float64, error)`. Production wiring passes
  `calculator.Calculate`; handler unit tests pass controlled functions.
- Use stubs in HTTP handler unit tests to verify decoding, validation, argument
  forwarding, error translation, headers, and response serialization.
- Assert that transport failures in validation stages 1–5 never invoke the
  calculation function. Valid request envelopes reach it even when their
  expression is empty, too long, or otherwise invalid at the domain level.
- Add a focused integration suite using the actual HTTP handler and real
  calculator to verify their wiring and contract.
- Add a few browser-to-backend end-to-end journeys using the real backend.
- Keep thorough frontend unit tests for API communication, presentation helpers,
  and UI behavior as their designs are completed.
- Produce coverage reports for both backend and frontend.
- Give each test level a distinct purpose. Do not repeat the full arithmetic,
  syntax, or malformed-request matrix at every level.
- Continue asserting stable kinds, application codes, positions, and observable
  behavior rather than freezing human-readable message wording.

## Consequences

A plain function dependency permits deterministic handler tests, including
unexpected errors and call-count assertions, without a calculator service
interface or mutable global test hooks.

Unit tests own detailed behavior, focused integration tests verify components
working together, and browser tests verify actual user journeys. A small amount
of representative overlap is useful for verifying wiring; wholesale repetition
of cases is not.

The current test plan and ownership matrix are maintained in
[testing-strategy.md](../testing-strategy.md). These are design commitments;
application code and test suites have not been implemented yet.

## Open details

Frontend tooling and request lifecycle, numeric assertion conventions, final
integration/browser scenario selection, fuzz execution budgets, report commands,
and any coverage gate.
