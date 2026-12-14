# Calculation API contract

Status: The route, JSON response shapes, and request/domain status split are
accepted in [ADR 0013](adr/0013-calculation-http-contract.md). Strict JSON
validation is accepted in [ADR 0014](adr/0014-strict-json-request-validation.md).
Interactive limits are accepted in
[ADR 0015](adr/0015-interactive-calculation-limits.md). The core error catalog
and syntax positions are accepted in
[ADR 0016](adr/0016-error-codes-and-syntax-positions.md). Explicit JSON content
types and remaining HTTP errors are accepted in
[ADR 0017](adr/0017-explicit-json-and-http-errors.md). Validation ordering is
accepted in [ADR 0018](adr/0018-validation-stage-order.md).

## Request and success response

Use `POST /api/calculations` with `Content-Type: application/json`.
The content type is required; do not infer it from a missing header. Parse the
media type normally, allowing an optional UTF-8 charset parameter such as
`application/json; charset=utf-8`. Missing or malformed content types,
unsupported media types, and unsupported charsets return
`415 Unsupported Media Type` with application code `UNSUPPORTED_MEDIA_TYPE`.

```json
{"expression":"2 + 3 * 4"}
```

The endpoint evaluates the expression and returns `200 OK`:

```json
{"result":14}
```

The endpoint computes a result without creating a stored calculation record
or returning a resource identifier. For either sign of exact zero the HTTP adapter
returns `{"result":0}`. For example, `{"expression":"-0"}` succeeds with that
body. Every nonzero finite result retains its full numeric value. Display
formatting belongs to the frontend. [ADR 0030](adr/0030-normalize-zero-in-success-responses.md)

## Request validation

Require exactly one JSON object with exactly one case-sensitive field named
`expression`, containing a string. Reject missing fields, null, wrong types,
unknown fields, duplicate keys, and non-object top-level values with `400 Bad Request`.
Decoded key names determine duplicate-key equality. Do not coerce input values.

Allow ordinary JSON whitespace around the object, but reject any second JSON
value or other trailing non-whitespace content. Validate the complete envelope
before passing the decoded expression string to the domain, without trimming
or rewriting it in the HTTP adapter.

`{"expression":""}` and `{"expression":"   "}` satisfy the request schema
but fail domain expression validation, so they return `422 Unprocessable Content`. Syntax errors such
as `{"expression":"2+"}` also return `422 Unprocessable Content`.

## Resource limits

| Limit | Maximum, inclusive | Failure status |
| --- | --- | --- |
| Request body before JSON decoding | 16 KiB (16,384 bytes) | 413 Content Too Large |
| Decoded expression, including whitespace | 1,024 UTF-8 bytes | 422 Unprocessable Content |
| Nested parentheses, counting the outermost group as level 1 | 64 levels | 422 Unprocessable Content |

HTTP enforces the body limit while reading. The domain enforces expression
length before parsing and nesting during parsing, including for non-HTTP
callers. Both failures use the common error envelope. Oversized input is
rejected without trimming or truncation.

The expression limit applies after JSON decoding, so escaped and unescaped
spellings of the same expression have the same domain length. Passing one
limit does not bypass other validation. Parentheses nesting is distinct from
expression-tree depth; long flat chains still need to evaluate correctly.

## Validation order

The public stage order is:

1. Route.
2. Method.
3. Content type.
4. Request-body size.
5. JSON syntax and request structure.
6. Decoded expression size.
7. Parsing and parentheses nesting, including numeric literal conversion.
8. Arithmetic evaluation.

Stop at the first failing stage and its first detected failure. Establish the
body-size result with a bounded read before JSON decoding. Validate the complete
JSON envelope before invoking the domain. Complete parsing before evaluating
arithmetic. HTTP owns stages 1–5; the domain owns stages 6–8.

For example, a missing content type wins over malformed JSON, an unknown JSON
field wins over division by zero, and `1/0 +` produces `INVALID_EXPRESSION`
before any division is attempted. Once the body-size stage is reached, an
oversized malformed body produces `413 Content Too Large` with
`REQUEST_TOO_LARGE`, rather than `400 Bad Request` with `INVALID_REQUEST`.

Unexpected server failures retain the `500 Internal Server Error` mapping;
they do not become a client validation error. See the complete precedence cases
in [ADR 0018](adr/0018-validation-stage-order.md).

## Error response

Use a consistent JSON envelope with a stable machine-readable code and a
human-readable message. For example:

```json
{"error":{"code":"DIVISION_BY_ZERO","message":"Cannot divide by zero."}}
```

Clients use `code` for behavior and `message` for presentation; application
logic must not depend on the wording of a message. HTTP status names and
application codes are separate: `400 Bad Request` is a standard HTTP status;
`INVALID_REQUEST` is this application's JSON error code. Standard status names
follow the [IANA registry](https://www.iana.org/assignments/http-status-codes).

The HTTP adapter maps named domain error kinds to this catalog, never by matching
message text. Domain errors contain no HTTP statuses or JSON formatting. See
[ADR 0021](adr/0021-typed-domain-error.md).

Application-handled JSON responses use `Content-Type: application/json` and
the common envelope. HTTP rules that prohibit a response body still apply:
HEAD responses have no body, even for an error status.

| HTTP status | Application error code | Meaning |
| --- | --- | --- |
| 400 Bad Request | `INVALID_REQUEST` | Malformed JSON or invalid request structure. |
| 404 Not Found | `NOT_FOUND` | No matching API route. |
| 405 Method Not Allowed | `METHOD_NOT_ALLOWED` | Unsupported method on the calculation route; include `Allow: POST`. |
| 413 Content Too Large | `REQUEST_TOO_LARGE` | Request-body limit exceeded. |
| 415 Unsupported Media Type | `UNSUPPORTED_MEDIA_TYPE` | Missing, malformed, or unsupported content type or charset. |
| 422 Unprocessable Content | `INVALID_EXPRESSION` | Empty expression or invalid syntax. |
| 422 Unprocessable Content | `EXPRESSION_TOO_LONG` | Decoded expression byte limit exceeded. |
| 422 Unprocessable Content | `EXPRESSION_TOO_DEEP` | Parentheses nesting limit exceeded. |
| 422 Unprocessable Content | `DIVISION_BY_ZERO` | Evaluated divisor is positive or negative zero, including the reciprocal required by zero to a negative power. |
| 422 Unprocessable Content | `NUMERIC_OUT_OF_RANGE` | A numeric literal or arithmetic step overflows float64. |
| 422 Unprocessable Content | `MATH_ERROR` | An operation is undefined in this calculator. Examples include the square root of a negative argument and zero raised to zero. [ADR 0040](adr/0040-math-error.md) |
| 500 Internal Server Error | `INTERNAL_ERROR` | Unexpected server failure; use a generic public message without internal exception details. |

### Optional syntax position

An `INVALID_EXPRESSION` error may include an integer `position`. It is a
zero-based UTF-8 byte offset into the decoded, unmodified expression string,
including whitespace, not into the JSON body. Before end-of-input it points
to the start of a Unicode code point. End-of-input is represented by the
expression's UTF-8 byte length. The empty expression therefore has position 0.

For `2 + * 3`, return `422 Unprocessable Content` with:

```json
{"error":{"code":"INVALID_EXPRESSION","message":"Unexpected operator '*'.","position":4}}
```

For `2 +`, end-of-input is position 3. JSON spelling such as
`{"expression":"2\u0020+"}` produces the same decoded end-of-input position.
Omit `position` when unavailable; do not emit null or a placeholder zero. Other
error codes omit it under the current contract.

The frontend must map byte positions to UTF-16 selection ranges using the exact
submitted text. It must preserve whole Unicode code points, support end-of-input
carets, and avoid applying old positions to edited text. See the mapping rules
and verification cases in [frontend-behavior.md](frontend-behavior.md).

## Response compatibility

Clients accept additional fields in success and error envelopes, including
inside the error object. Success requires 200 OK and a finite numeric result.
For an error response, require an error object with a string code and message.
Check known codes against the HTTP status in the catalog above. A mismatch or
malformed required field produces the frontend's invalid-response outcome.

For an unfamiliar code on a 4xx or 5xx response, preserve its code and status
and present the server's message as text. Only the known syntax error can
trigger position handling. The request schema continues to reject extra
fields. [ADR 0034](adr/0034-accept-compatible-response-additions.md)

## Status policy

- Use `400 Bad Request` for malformed JSON or invalid request structure.
- Use `422 Unprocessable Content` for expression syntax or arithmetic failures within a valid request.
- Use `413 Content Too Large` when the request body exceeds 16 KiB, and `422 Unprocessable Content` when a domain
  expression-length or nesting limit is exceeded.
- Use `404 Not Found`, `405 Method Not Allowed`, `415 Unsupported Media Type`,
  and `500 Internal Server Error` for the transport failures described above.

For `405 Method Not Allowed`, include `Allow: POST`. For HEAD, omit the response
body as required by HTTP. See
[RFC 9110 section 15.5.6](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.6)
and [section 9.3.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.2).

This is an application contract choice. HTTP defines
[400 Bad Request as a client request error](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.1)
and [422 Unprocessable Content for understood, syntactically valid content whose instructions cannot
be processed](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.21).
The accepted split treats the JSON envelope as the request syntax and the
expression as the contained instruction.

## Client behavior

The [API client](../frontend/src/api.ts) validates responses according to
[ADR 0034](adr/0034-accept-compatible-response-additions.md). See the
[editor rules](frontend-behavior.md) for continuation and error highlighting.
