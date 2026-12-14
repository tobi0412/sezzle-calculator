# ADR 0023: Return typed outcomes from the frontend API function

- Status: Accepted
- Date: 2026-12-13

## Context

The frontend needs to handle successful calculations, ordinary expression
rejections, communication failures, unusable responses, and cancellation.
The interview compared returning these outcomes explicitly with returning a
number and throwing structured errors. The user selected typed outcomes.

## Decision

- Keep API communication in one plain function outside React components. It
  constructs requests, validates responses at runtime, and returns a promise
  of a discriminated union.
- Distinguish success, API rejection, network failure, invalid response, and
  cancellation as separate outcomes. Expected communication and calculation
  failures use this return contract rather than exceptions for UI control flow.
- A successful outcome carries the full finite numeric result without display
  rounding. An API rejection preserves the HTTP status, application error code,
  human-readable message, and any usable optional syntax byte position.
- Network failures and invalid responses are client-side classifications, not
  invented backend application error codes. Cancellation remains distinguishable
  from both, so UI policy can handle it deliberately.
- Keep UI state, input filtering, display formatting, and editor selection out
  of the API function. Preserve syntax positions in their API byte coordinates;
  the separate text helper maps them to editor ranges.
- Preserve the existing position fallback: unusable optional location metadata
  suppresses highlighting without discarding an otherwise usable API error.
- Use a plain function and explicit outcome type. A generic HTTP-client class,
  service interface, and error subclass hierarchy are unnecessary.

## Consequences

Callers can handle each outcome explicitly, and component tests can supply
those outcomes without constructing HTTP responses. API-module tests separately
verify request construction, runtime validation, and classification.

Typed outcomes describe expected results of communication. This decision does
not require concealing programming defects in a blanket catch or treating every
unexpected exception as a network failure.

Frontend outcome variants are independent of domain ErrorKind and public API
error codes. An API rejection carries the public code; it does not expose Go
domain types or classify errors by message text.

## Open details

Submission triggers are settled in
[ADR 0024](0024-explicit-calculation-submission.md); cancellation on edit and
obsolete outcomes are settled in
[ADR 0025](0025-invalidate-pending-requests-on-edit.md). Remaining interaction
policies, exact function/type names, and communication-failure wording remain
open. [ADR 0034](0034-accept-compatible-response-additions.md) defines response
compatibility, including status/code mismatches.
