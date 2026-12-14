# ADR 0015: Bound interactive calculation requests

- Status: Accepted
- Date: 2026-12-13

## Context

The calculator needs explicit limits on request size and expression complexity.
The interview compared limits intended for interactive calculations with a
larger allowance for generated expressions. The user selected the interactive
limits and requested documentation.

## Decision

| Limit | Maximum | Enforced by | HTTP response when exceeded |
| --- | --- | --- | --- |
| Request body | 16 KiB (16,384 bytes) | HTTP adapter | 413 Content Too Large |
| Decoded expression | 1,024 UTF-8 bytes, including whitespace | Calculation domain | 422 Unprocessable Content |
| Nested parentheses | 64 levels | Calculation domain during parsing | 422 Unprocessable Content |

- The maximum values are inclusive. Input exactly at a limit passes that limit
  check, while still needing to satisfy every other rule.
- Count request-body bytes before JSON decoding, including JSON syntax,
  whitespace, and escape sequences.
- Count expression bytes after JSON decoding, before any trimming or rewriting.
  Different JSON escape spellings do not change the decoded expression limit.
- Count parentheses nesting from zero outside any group. The first enclosing
  pair adds one level. Reject entry into a 65th nested level.
- Enforce the body bound while reading the request and the expression bounds
  before or during domain parsing, so the checks bound the work they protect.
- Keep expression and nesting limits enforceable through the domain entry
  point even when HTTP is not involved.
- Use the established JSON error envelope. The subsequent
  [ADR 0016](0016-error-codes-and-syntax-positions.md) selects `REQUEST_TOO_LARGE`,
  `EXPRESSION_TOO_LONG`, and `EXPRESSION_TOO_DEEP` for the respective limits.
- Reject input that exceeds a limit. Never truncate it to make it acceptable.

## Consequences

The body allowance leaves room for JSON escaping around a permitted expression.
The expression byte limit also bounds long flat operation chains that do not
increase parentheses nesting.

Parentheses depth is not expression-tree depth: a left-associated chain can
produce a deeper tree without nested parentheses. Parsing and evaluation must
handle all expressions admitted by these limits, without silently imposing a
different tree-depth limit.

Tests should cover each maximum and the first rejected value, decoded-byte
counting, and both nested and long flat expressions. A limit-passing request may
still be rejected for malformed structure, invalid syntax, or arithmetic errors.

## Open details

Message wording and frontend presentation of these constraints. ADR 0016 defines
the limit-error codes and restricts the current optional position field to syntax
errors. [ADR 0018](0018-validation-stage-order.md) defines validation precedence.
