# ADR 0014: Validate the calculation request strictly

- Status: Accepted
- Date: 2026-12-13

## Context

[ADR 0013](0013-calculation-http-contract.md) distinguishes invalid requests
from expression failures. The interview proposed a required, case-sensitive
expression string and rejection of malformed structure, duplicate keys, and
trailing content, then compared rejecting unknown fields with ignoring them.

The user selected rejection of unknown fields and a strict contract.

## Decision

- Require exactly one JSON object containing exactly one field named
  `expression`, whose value must be a string.
- Match the decoded field name case-sensitively. `Expression` is not accepted.
- Reject missing fields, null values, non-string expression values, and a
  non-object top-level value. Do not coerce values into strings.
- Reject every unknown field, including otherwise plausible options such as
  `round`.
- Reject duplicate keys, even when their values match. Decoded key names
  determine equality; JSON escape spelling does not create a distinct key.
- Reject a second JSON value or any other non-whitespace content after the
  request object. Ordinary JSON whitespace around the object is allowed.
- Return `400 Bad Request` for these malformed-request or schema failures, using the
  accepted error envelope.
- Pass a structurally valid expression string to the domain without trimming
  or rewriting it in HTTP handling.
- Empty or whitespace-only expression strings are structurally valid requests
  but invalid expressions. The domain rejects them, and HTTP returns `422 Unprocessable Content`.

## Examples

| Request body | Behavior |
| --- | --- |
| `{"expression":"2+2"}` | Structurally valid; evaluate the expression. |
| `{}` | 400 Bad Request: missing expression. |
| `{"expression":null}` | 400 Bad Request: expression must be a string. |
| `{"expression":12}` | 400 Bad Request: expression must be a string. |
| `[]` | 400 Bad Request: top-level value must be an object. |
| `{"Expression":"2+2"}` | 400 Bad Request: field names are case-sensitive. |
| `{"expression":"2+2","round":2}` | 400 Bad Request: unknown field. |
| `{"expression":"2+2","expression":"2+2"}` | 400 Bad Request: duplicate key. |
| `{"expression":"2+2"} {}` | 400 Bad Request: trailing JSON value. |
| `{"expression":""}` | 422 Unprocessable Content: invalid expression. |
| `{"expression":"   "}` | 422 Unprocessable Content: invalid expression. |
| `{"expression":"2+"}` | 422 Unprocessable Content: invalid expression. |

## Consequences

HTTP validates the complete JSON envelope before invoking the domain. An
invalid envelope does not become acceptable because it contains an otherwise
valid calculation. Expression syntax, arithmetic, and calculation limits remain
domain responsibilities and are enforceable outside HTTP.

The strict boundary must not inherit permissive decoder behavior such as
case-insensitive field matching, accepting the last duplicate field, or stopping
after the first JSON value without checking for additional content.

## Open details

Stable request-error codes and message wording, method/media-type failures,
and precedence among overlapping envelope failures. Body and calculation
limits are subsequently defined in [ADR 0015](0015-interactive-calculation-limits.md).
