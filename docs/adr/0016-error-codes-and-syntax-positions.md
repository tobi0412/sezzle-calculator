# ADR 0016: Define application errors and syntax-error positions

- Status: Accepted
- Date: 2026-12-13

## Context

The HTTP contract needs stable application codes and a precise location
convention for expression syntax errors. The user accepted the proposed core
catalog and optional syntax positions, requested standard HTTP status names
in documentation, and required correct frontend highlighting.

## Decision

| HTTP status | Application error code | Meaning |
| --- | --- | --- |
| 400 Bad Request | `INVALID_REQUEST` | Invalid JSON or request structure. |
| 413 Content Too Large | `REQUEST_TOO_LARGE` | Request-body limit exceeded. |
| 422 Unprocessable Content | `INVALID_EXPRESSION` | Empty expression or invalid syntax. |
| 422 Unprocessable Content | `EXPRESSION_TOO_LONG` | Decoded expression byte limit exceeded. |
| 422 Unprocessable Content | `EXPRESSION_TOO_DEEP` | Parentheses nesting limit exceeded. |
| 422 Unprocessable Content | `DIVISION_BY_ZERO` | Evaluated divisor is positive or negative zero. |
| 422 Unprocessable Content | `NUMERIC_OUT_OF_RANGE` | Literal overflow or a non-finite arithmetic result. |

- Keep standard HTTP status names distinct from the application's `error.code`.
  For example, the status is `400 Bad Request` and the JSON code is
  `INVALID_REQUEST`. Do not branch on human-readable status or message text.
- Syntax errors using `INVALID_EXPRESSION` may include `error.position`.
  It is an optional, nonnegative integer UTF-8 byte offset into the decoded,
  unmodified expression string, including its whitespace.
- Positions are zero-based. Zero is a valid position, not an absent value.
- A position before end-of-input identifies the start of a Unicode code point.
  It must not point into the middle of a multibyte UTF-8 encoding.
- End-of-input is represented by the expression's UTF-8 byte length, one byte
  position past the final byte. The empty expression has end-of-input position 0.
- Omit `position` when unavailable. Do not substitute null or an invented zero.
  The current position contract is for syntax errors; other error codes omit it.
- Positions are not offsets into the JSON body. JSON escaping, surrounding JSON
  whitespace, and HTTP framing do not contribute to the expression position.
- The frontend must convert byte positions to the editor's UTF-16 selection
  indices using the exact submitted expression, without splitting a surrogate
  pair or applying an old position to different text.

## Examples

For `2 + * 3`, return `422 Unprocessable Content` with:

```json
{"error":{"code":"INVALID_EXPRESSION","message":"Unexpected operator '*'.","position":4}}
```

For `2 +`, end-of-input is position 3. For an empty expression it is 0.
The request `{"expression":"2\u0020+"}` also has end-of-input position 3,
because the offset counts the decoded expression, not its JSON spelling.

## Consequences

Parsing can report positions without adding location fields to every arithmetic
node. Numeric evaluation errors do not need source positions under this decision.
HTTP preserves the domain's expression-relative position when constructing the
public error envelope.

Frontend conversion and highlighting behavior, including Unicode, end-of-input,
invalid metadata, and stale text, is specified in
[frontend-behavior.md](../frontend-behavior.md). Application implementation remains
deferred until the design is resolved.

Standard status names come from the
[IANA HTTP Status Code Registry](https://www.iana.org/assignments/http-status-codes).
Browser text selection uses code-unit indices under the
[HTML selection API](https://html.spec.whatwg.org/multipage/form-control-infrastructure.html#textFieldSelection).

## Open details

Concrete Go error types and the full frontend response-ordering policy.
Routing/method/media-type/server errors are subsequently defined in
[ADR 0017](0017-explicit-json-and-http-errors.md), and error precedence in
[ADR 0018](0018-validation-stage-order.md).
