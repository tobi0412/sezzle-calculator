# ADR 0013: Define the calculation endpoint and error response contract

- Status: Accepted
- Date: 2026-12-13

## Context

The expression-only API needs a concrete route, JSON contract, and consistent
error handling. The interview proposed one stateless calculation endpoint and
compared a request/domain status split with returning 400 Bad Request for both categories.

The user selected the proposed endpoint and the request/domain status split.

## Decision

- Accept calculation requests at `POST /api/calculations` using
  `Content-Type: application/json`.
- The request is a JSON object containing an `expression` string, for example
  `{"expression":"2 + 3 * 4"}`. Strict decoding rules are subsequently defined
  in [ADR 0014](0014-strict-json-request-validation.md).
- On success, return `200 OK` with a JSON object containing the full finite
  numeric result: `{"result":14}`.
- Evaluate the request without creating a stored calculation record or returning
  a resource identifier.
- Use the JSON error envelope `{"error":{"code":"...","message":"..."}}`.
  Codes are stable and machine-readable; messages are for people. Client logic
  must not depend on message wording.
- A division-by-zero response uses code `DIVISION_BY_ZERO`; an example message
  is `Cannot divide by zero.`. The subsequent
  [ADR 0016](0016-error-codes-and-syntax-positions.md) defines the core catalog
  and optional syntax positions.
- Use `400 Bad Request` for malformed JSON or invalid request structure.
- Use `422 Unprocessable Content` for expression syntax or arithmetic failures within a valid request.
- HTTP owns the status mapping and response serialization. Domain parsing and
  evaluation retain their independent responsibilities and do not own HTTP
  status codes.

## Consequences

Malformed request content and a calculation that cannot be evaluated have
different public status categories, with the same error-envelope shape. The
JSON request envelope and the expression it carries are distinct validation
boundaries.

Frontend API communication can consistently decode a numeric result or an
error code/message pair. UI components do not need to interpret error message
text to identify a failure category.

The current contract is maintained in [api-contract.md](../api-contract.md).
The HTTP semantics supporting the status choice are defined in
[RFC 9110, section 15.5.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.1)
and [section 15.5.21](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.21).

## Open details

[ADR 0030](0030-normalize-zero-in-success-responses.md) specifies zero serialization. Other topics include overlapping-error precedence and the frontend API
module's exact types. Method/media-type/server-error responses are defined in
[ADR 0017](0017-explicit-json-and-http-errors.md). Strict
request decoding is defined in [ADR 0014](0014-strict-json-request-validation.md).
Resource limits and their statuses are defined in
[ADR 0015](0015-interactive-calculation-limits.md).
