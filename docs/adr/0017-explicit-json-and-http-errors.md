# ADR 0017: Require explicit JSON and define remaining HTTP errors

- Status: Accepted
- Date: 2026-12-13

## Context

The core calculation contract is defined, but routing, method, content-type,
and unexpected-server failures need consistent responses. The user accepted
the proposed error mappings and required an explicit application/json content
type rather than attempting JSON decoding when the header is absent.

## Decision

- Require `Content-Type: application/json` for calculation POST requests.
- Parse the header as a media type, respecting standard case-insensitive media
  type and parameter-name matching. Do not use a substring check or insist on
  one exact raw header spelling.
- Accept an optional UTF-8 charset parameter, including conventional forms such
  as `application/json; charset=utf-8`. The request encoding remains UTF-8.
- Reject missing or malformed content types, other media types, and unsupported
  charsets with `415 Unsupported Media Type` and `UNSUPPORTED_MEDIA_TYPE`.
- Do not infer the media type by inspecting a body whose header is missing.
- Keep the following application-handled API failures in the common error
  envelope, distinguishing standard HTTP status names from application codes:

| HTTP status | Application error code | Behavior |
| --- | --- | --- |
| 404 Not Found | `NOT_FOUND` | No matching API route. |
| 405 Method Not Allowed | `METHOD_NOT_ALLOWED` | The calculation route does not support the request method; include `Allow: POST`. |
| 415 Unsupported Media Type | `UNSUPPORTED_MEDIA_TYPE` | Missing, malformed, or unsupported content type or charset. |
| 500 Internal Server Error | `INTERNAL_ERROR` | Unexpected server failure; use a generic public message. |

API responses carrying JSON use `Content-Type: application/json`. These
transport-level errors omit the expression `position` field. Unexpected failures
are not reclassified as client syntax or arithmetic errors, and their public
messages do not contain internal exception details.

## Protocol qualifications

The error envelope applies when HTTP permits response content. A HEAD response
has no body, including when its status is 405 Method Not Allowed; the status
and applicable headers still identify the transport outcome. This follows
[RFC 9110 section 9.3.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.2).
The Allow header requirement follows
[section 15.5.6](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.6).

This contract covers application-handled API responses. Failures rejected by
the HTTP server before application handling are not domain calculation errors.

## Consequences

The frontend API module must send the JSON content type explicitly. HTTP
validation remains separate from domain parsing and arithmetic. A missing
header is a media-type failure even if the submitted body happens to be JSON.

## Open details

Concrete server/routing implementation, frontend network/protocol error handling,
and deployment-origin configuration. Error precedence is subsequently defined
in [ADR 0018](0018-validation-stage-order.md).
