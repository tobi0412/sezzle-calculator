# ADR 0034: Accept compatible additions to calculation responses

Accepted on 2026-12-13.

A newer server can add response fields or introduce an error code while an
older frontend is still in use. The API function reads the fields it
understands and checks the following rules before returning a typed outcome.

| JSON response | Client outcome |
| --- | --- |
| 200 OK with a finite numeric `result` and extra fields | Success with the full result. |
| Error envelope with a known code and its documented HTTP status | API rejection with the supplied message. Ignore extra envelope and error-object fields. |
| 4xx or 5xx error envelope with an unfamiliar string code and a human-readable message | API rejection. Preserve the status and code and show the message as text. Omit highlighting. |
| Known code paired with a different status, such as `DIVISION_BY_ZERO` with 400 Bad Request | Invalid response. |
| Malformed JSON, missing required data, or an incompatible field type such as a string result | Invalid response. |

Only a valid 422 Unprocessable Content response with `INVALID_EXPRESSION`
can supply a syntax highlight. An unusable optional position still permits the
message to be shown. Existing request validation rejects unknown request keys.
The [API contract](../api-contract.md) lists the known status/code pairs.
