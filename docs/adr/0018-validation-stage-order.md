# ADR 0018: Guarantee validation stage order

- Status: Accepted
- Date: 2026-12-13

## Context

A request can violate multiple rules. The interview compared a guaranteed
validation order with allowing any applicable failure to be returned. The user
selected a fixed stage order and requested documentation.

## Decision

Process application-handled requests in this order, stopping at the first
failing stage:

| Order | Stage | Failure outcome |
| --- | --- | --- |
| 1 | Route | 404 Not Found with `NOT_FOUND`. |
| 2 | Method | 405 Method Not Allowed with `METHOD_NOT_ALLOWED` and `Allow: POST`. |
| 3 | Content type | 415 Unsupported Media Type with `UNSUPPORTED_MEDIA_TYPE`. |
| 4 | Request-body size | 413 Content Too Large with `REQUEST_TOO_LARGE`. |
| 5 | JSON syntax and request structure | 400 Bad Request with `INVALID_REQUEST`. |
| 6 | Decoded expression size | 422 Unprocessable Content with `EXPRESSION_TOO_LONG`. |
| 7 | Parsing and parentheses nesting | 422 Unprocessable Content with the applicable syntax, nesting, or literal-range error code. |
| 8 | Arithmetic evaluation | 422 Unprocessable Content with the applicable arithmetic error code. |

- Within a stage, stop at its first detected failure. Do not collect multiple
  diagnostics or continue into later stages to find a different error.
- Fully establish that the body is within the bounded read limit before JSON
  decoding. A malformed prefix must not cause INVALID_REQUEST to take precedence
  over an oversized body when stage 4 has been reached.
- Validate the complete request envelope before invoking the calculation domain.
- The domain checks expression length before parsing and enforces nesting during
  parsing. Numeric literal conversion belongs to parsing and can fail there.
- Complete parsing successfully before evaluating any arithmetic. An arithmetic
  result must not be produced while an unvalidated expression suffix remains.
- Unexpected server failures use the established 500 Internal Server Error
  response; they are not an additional validation stage or a client-error category.

## Examples

| Overlapping failures | Selected outcome |
| --- | --- |
| Unknown API route with a missing content type | 404 Not Found / `NOT_FOUND`. |
| Unsupported method on the calculation route with malformed JSON | 405 Method Not Allowed / `METHOD_NOT_ALLOWED`. |
| Calculation POST with a missing content type and oversized body | 415 Unsupported Media Type / `UNSUPPORTED_MEDIA_TYPE`. |
| Correct route, method, and content type; oversized body with malformed JSON | 413 Content Too Large / `REQUEST_TOO_LARGE`. |
| Unknown JSON field and an expression containing `1/0` | 400 Bad Request / `INVALID_REQUEST`. |
| Expression over 1,024 bytes with invalid syntax | 422 Unprocessable Content / `EXPRESSION_TOO_LONG`. |
| `1/0 +` in a valid request | 422 Unprocessable Content / `INVALID_EXPRESSION`; evaluation has not started. |

## Consequences

Stage ordering is part of observable behavior and must be protected with tests.
The guarantee does not freeze message wording or select a parser algorithm.
Detection order inside a stage follows the implementation's deterministic
processing; no separate all-errors analysis is required.

HTTP owns stages 1–5. The calculation domain owns stages 6–8 and must preserve
their order for non-HTTP callers as well. This maintains the accepted dependency
boundary while giving clients consistent error precedence.

## Related decisions and implementation

[ADR 0020](0020-tokenizer-and-pratt-parser.md) covers parsing and [ADR 0021](0021-typed-domain-error.md) defines domain errors.
