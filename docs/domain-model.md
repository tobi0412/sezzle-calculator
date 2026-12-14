# Calculator domain model

Status: Accepted at the responsibility and expression-form level in
[ADR 0005](adr/0005-separate-domain-responsibilities.md), following the core
scope in [ADR 0004](adr/0004-core-arithmetic-and-extension-goal.md).
The API returns float64 results. See the numeric rules below.
[ADR 0007](adr/0007-separate-result-value-from-display.md) separates the retained
numeric result from its rounded display. See [ADR 0041](adr/0041-rational-arithmetic.md) for intermediate precision.

[ADR 0008](adr/0008-precedence-and-explicit-multiplication.md) defines the
current precedence rules and requires explicit multiplication.
[ADR 0009](adr/0009-strict-decimal-literals.md) selects strict decimal literals
with scientific notation.
[ADR 0010](adr/0010-single-unary-sign-and-token-spacing.md) restricts direct
unary signs to one, permits whitespace between tokens, and interprets leading
zeros in base 10. [ADR 0011](adr/0011-ignore-repeated-operator-input.md) defines
frontend suppression of identical consecutive operator clicks and keystrokes.
[ADR 0012](adr/0012-finite-results-and-standard-underflow.md) defines numeric
failures and accepts standard float64 underflow.
[ADR 0013](adr/0013-calculation-http-contract.md) defines the endpoint, JSON
response shapes, and request/domain error status split.
[ADR 0014](adr/0014-strict-json-request-validation.md) defines strict JSON
request validation in the HTTP adapter.
[ADR 0015](adr/0015-interactive-calculation-limits.md) defines body, expression,
and parentheses nesting limits.
[ADR 0016](adr/0016-error-codes-and-syntax-positions.md) defines the core error
catalog and optional UTF-8 syntax positions.
[ADR 0017](adr/0017-explicit-json-and-http-errors.md) requires explicit JSON
content types and defines routing, method, media-type, and server-error responses.
[ADR 0018](adr/0018-validation-stage-order.md) fixes validation stage order.
[ADR 0019](adr/0019-single-calculation-entry-point.md) selects one calculator
package with a sole public calculation entry point.
[ADR 0020](adr/0020-tokenizer-and-pratt-parser.md) selects an internal tokenizer
and Pratt parser.
[ADR 0021](adr/0021-typed-domain-error.md) selects one typed domain error with
named kinds, a message, and an optional position.
[ADR 0022](adr/0022-testing-boundaries-and-function-injection.md) defines test
boundaries and a plain calculation-function dependency for HTTP construction.
[ADR 0023](adr/0023-typed-frontend-api-outcomes.md) selects a plain frontend API
function returning typed success, rejection, communication, and cancellation
outcomes, separate from UI state and presentation helpers.
[ADR 0024](adr/0024-explicit-calculation-submission.md) selects explicit
submission through the equals control or Enter, without automatic evaluation
while editing.
[ADR 0025](adr/0025-invalidate-pending-requests-on-edit.md) keeps editing enabled
while pending and invalidates requests on expression changes. Fresh request
identities protect UI state from obsolete outcomes independently of cancellation.
[ADR 0026](adr/0026-ignore-pending-duplicate-submissions.md) ignores duplicate
submissions while the unchanged expression is pending. The on-screen equals
button is disabled; Enter and keyboard equals are no-ops. Keyboard equals is
a submission command and never inserts an expression character.
[ADR 0027](adr/0027-clear-completed-feedback-on-edit.md) clears displayed
results, errors, and syntax highlights on expression changes while preserving
the full numeric result internally for deliberate reuse.
[ADR 0028](adr/0028-calculator-style-result-continuation.md) selects
calculator-style continuation after success: operators reuse the full retained
value, digits start fresh expressions, and explicit editing exits continuation.
Generated expressions are visible and negative retained values are parenthesized.

## Public calculation boundary

```go
func Calculate(expression string) (float64, error)
```

HTTP and any other external callers use `calculator.Calculate`. It owns
expression-size validation, parsing/nesting/literal validation, and evaluation
sequencing. Keep parser and evaluator functions and expression-tree types
unexported, while exposing structured domain error information for translation.

Use separate files within the calculator package for the internal responsibilities
as useful; no service interface or package per parsing/evaluation step is needed.
The [parser](../backend/calculator/parser.go) constructs private nodes defined in
[calculator.go](../backend/calculator/calculator.go).

## Domain errors

```go
type Error struct {
    Kind     ErrorKind
    Message  string
    Position *int
}
```

ErrorKind is a distinct type with named kinds InvalidExpression,
ExpressionTooLong, ExpressionTooDeep, DivisionByZero, NumericOutOfRange, and MathError.
Error implements Go's error interface. HTTP maps kinds to the agreed public
codes and statuses; it does not match message text.

A nil Position means absent; a non-nil zero means byte offset zero. Only syntax
errors carry a position under the current contract. The domain error has no
HTTP status or JSON-formatting responsibility. Transport errors remain outside
the calculator kinds, and unknown errors or kinds map to the generic 500 Internal
Server Error response. Separate error types require a concrete difference in
data or behavior to justify them.

## Expression representation

Represent the meaning of an expression using three explicit forms:

| Form | Contents | Example |
| --- | --- | --- |
| Number | A fraction with a float64 approximation. | `3` |
| Unary | A unary operation and one operand expression. | `-3`, `-(2 + 3)` |
| Binary | A binary operation and ordered left and right operand expressions. | `2 + 3`, `8 / (2 + 2)` |

Unary operations include identity, negation, square root and percentage.
Binary operations include addition, subtraction, multiplication, division and power.
The types are private to the calculator package and are constructed by its parser.

Parentheses determine grouping during parsing; they do not need an arithmetic
operation of their own. Parser errors may carry UTF-8 byte positions without
requiring every expression node to store source locations. Arithmetic errors
do not require source positions under the current contract.

## Tokenization and Pratt parsing

Use a small tokenizer retaining the source information needed for UTF-8 byte
positions. Do not collapse whitespace to join numeric tokens. The private Pratt
parser uses prefix, infix, and postfix handling to construct the Number,
Unary, and Binary forms; it does not evaluate arithmetic.

The prefix handler must enforce at most one direct unary sign. Reject `--3`
and `+-3`, while allowing `-(-3)` and `2--3`. Scientific exponent signs remain
part of numeric tokens. Binary binding preserves the precedence and left
associativity below. Parsing must consume the complete input and enforce nesting
limits before evaluation starts.

Precedence handling does not require an operator plugin system or arithmetic
callbacks inside parsing. The public Calculate signature remains unchanged.

## Grouping and precedence

Parentheses control grouping. For the current operator set, precedence from
highest to lowest is:

| Form | Grouping rule |
| --- | --- |
| Square root | `sqrt(...)` takes its grouped argument. Bare `√` consumes one number or parenthesized expression. |
| Postfix `%` | Applies to the preceding operand before exponentiation. |
| Binary `^` | Groups left to right. Its exponent may have one unary sign. |
| Unary `+` and `-` | A leading sign applies after power and before multiplication or division. |
| Binary `*` and `/` | Same precedence; associate left to right. |
| Binary `+` and `-` | Same precedence; associate left to right. |

For example, `2 + 3 * 4` produces `14`, `8 / 4 * 2` produces `4`, and
`10 - 3 - 2` produces `5`. Evaluation preserves the parsed grouping rather than
reassociating arithmetic, because grouping can affect float64 results.

Multiplication always requires `*`. Expressions such as `2(3 + 4)` and
`(2 + 3)(4 + 5)` are syntax errors. Direct unary chains such as `--3` and `+-3`
are also syntax errors, but parenthesized nesting such as `-(-3)` is valid.
A binary operator may precede a unary sign: `2--3` and `2 - -3` both yield `5`.
See [syntax positions](adr/0016-error-codes-and-syntax-positions.md).

## Numeric literal syntax

Accept base-10 integers and decimals, with digits required on both sides of any
decimal point. Scientific notation uses an optional `e` or `E`, an optional
exponent sign, and at least one exponent digit. The significand follows the
same strict decimal rules.

Examples: accept `12`, `12.5`, `0.5`, `5.0`, `1e-3`, `2E+6`, and `1.25e2`.
Reject `.5`, `5.`, `.5e2`, `5.e2`, commas, digit separators, hexadecimal,
`NaN`, `Infinity`, and incomplete literals such as `1e`.

A leading sign is a unary operation; a sign after `e` or `E` is part of the
numeric literal. Leading zeros are decimal: `007` means `7`. Spaces, tabs, and
line breaks are allowed between tokens, never within a numeric literal. Reject
`1 2` and `1e -3` rather than merging their characters into a number. Syntactic
validity does not establish that a number is within the permitted numeric range.

## Numeric model

Decimal literals, signs, percentages and basic arithmetic use `math/big.Rat`.
Each step checks float64 range and preserves underflow to zero. Integer powers use exact
fractions when the estimated numerator and denominator each fit in 16,384 bits.
Larger powers, fractional powers and
irrational square roots use float64 and re-enter arithmetic via their shortest round-trip
decimal. The final fraction converts to float64 for the API. Finite results
are returned as JSON numbers preserving each nonzero value and normalizing both signs of zero to `0`. Evaluation applies
no additional decimal rounding for display.

Reject numeric literal overflow and every intermediate result that is infinity
or NaN. Reject division by exactly zero, including negative zero. Do not treat
small nonzero divisors as zero using a tolerance.

Accept ordinary float64 underflow, including finite subnormal values and values
that round to zero. For example, `1e-400` and `1e-300 * 1e-300` may produce zero
without an error. `1 / (1e-300 * 1e-300)` then fails because its evaluated divisor
is zero. These rules apply in the domain before HTTP result serialization.

The HTTP adapter normalizes successful zero results to JSON `0`. The frontend retains and displays `0`. Numeric failures use the
application codes `DIVISION_BY_ZERO`, `NUMERIC_OUT_OF_RANGE`, or
[`MATH_ERROR`](adr/0040-math-error.md), mapped by HTTP
to 422 Unprocessable Content.

## Calculation limits

The domain accepts at most 1,024 UTF-8 bytes of decoded expression text,
including whitespace, and at most 64 nested parentheses levels. The first
enclosing pair counts as level 1. The maximum values are inclusive.

Check expression length before parsing and nesting during parsing. These
checks belong to the domain entry point and remain effective without HTTP.
They do not authorize truncating or rewriting an expression. The length cap
also bounds long flat operator chains; parentheses depth must not be confused
with the depth of their expression trees.

Separately, HTTP bounds the request body to 16,384 bytes before JSON decoding.
Body-limit failures return 413 Content Too Large; domain length/depth failures map to 422 Unprocessable Content. All
use the common error envelope with `REQUEST_TOO_LARGE`, `EXPRESSION_TOO_LONG`,
or `EXPRESSION_TOO_DEEP`, respectively.

## Retained result and display

The frontend retains the full numeric API result and derives a display with at
most 12 significant digits. The rounded display text is presentation data and
must not become the numeric input to subsequent calculations.

An expression change clears completed visible feedback, including results,
errors, and syntax highlights. It preserves the retained numeric result for
deliberate reuse and does not trigger evaluation. Restoring old expression text
does not automatically restore cleared feedback.

Continuing a calculation uses the retained value through the backend expression
API. Its encoding into expression text must preserve that value and follow the
accepted numeric literal syntax. After a current success, an operator starts a
visible expression from the full retained value and a digit starts a fresh
expression. Negative retained values are parenthesized. Explicit editing of the
existing expression exits continuation mode without erasing the retained value.
The mode is not implied merely by the presence of a previous result.

After success, either parenthesis or an accepted paste starts a fresh expression.
User-directed caret placement, selection, or deletion enters ordinary editing.
The input table covers these transitions. [Frontend behavior](frontend-behavior.md)

## Responsibilities

- Parsing recognizes syntax and builds the expression structure using explicit
  precedence and associativity rules. It rejects unsupported syntax and does
  not perform arithmetic. The current grouping rules are defined above.
- Evaluation interprets that structure, applies arithmetic, and reports domain
  failures. Arithmetic behavior stays independent of HTTP and UI concerns.
- Arithmetic rules live in the domain package. Do not duplicate them in the
  parser, handler, or frontend.
- The HTTP adapter decodes requests, invokes the domain entry point, and maps
  outcomes to the public contract. It does not own expression parsing or
  calculation logic.
- A plain frontend API function constructs requests, validates responses, and
  returns typed outcomes for success, API rejection, network failure, invalid
  response, and cancellation. It preserves full result values and usable server
  error details. UI components manage interaction state; separate helpers handle
  input policy, display formatting, and editor-position conversion. Remaining
  response compatibility and interaction choices are tracked in
  [frontend-behavior.md](frontend-behavior.md). Expression changes invalidate
  pending requests, immediately clear obsolete loading, and attempt cancellation;
  only the current request identity may update UI state.

These are responsibilities, not a requirement for a separate interface, package,
or service for every step. A few concrete types and functions may be sufficient.

The parser and evaluator share domain types. Neither depends on HTTP, UI, or
frontend API communication. Dependency independence does not require adding
an interface around every function.

The HTTP boundary is `POST /api/calculations`: receive an expression string in
a JSON object and return `200 OK` with `{"result":number}` on success, without
storing a calculation record. Malformed JSON or invalid request structure maps
to `400 Bad Request`; expression syntax and arithmetic failures map to `422 Unprocessable Content`. Errors share
`{"error":{"code":"...","message":"..."}}`. Stable public codes support client
behavior; messages support presentation. Domain errors do not own HTTP statuses.
HTTP requires a single JSON object with exactly one case-sensitive `expression`
string field. Missing/null/wrong-type values, unknown or duplicate keys, and
trailing non-whitespace content return `400 Bad Request`. The complete envelope is validated
before calling the domain; the decoded expression is passed without rewriting.
Empty and whitespace-only expression strings reach the domain and return `422 Unprocessable Content`.

The public error catalog is defined in [api-contract.md](api-contract.md),
including HTTP-only routing, method, media-type, and server failures. The HTTP
adapter requires an application/json content type and rejects a missing header
with 415 Unsupported Media Type. Domain error translation uses the named kinds
from ADR 0021, not message text.
Standard HTTP status names are documented separately from application error codes.

HTTP validates route, method, content type, body size, and complete JSON structure
in that order before invoking the domain. The domain then checks expression
size, parses with nesting and numeric-literal checks, and finally evaluates the
complete expression tree. Stop at the first failing stage and first detected
failure within that stage. Thus `1/0 +` is a syntax failure before division is
attempted. This sequencing is domain policy even for non-HTTP callers.

Parser syntax errors may carry a position from 0 through the UTF-8 byte length
of the original decoded expression, inclusive. Position 0 is valid, and the
byte length represents end-of-input. Other positions must align with code-point
starts. HTTP preserves this domain coordinate; frontend text handling maps it
to UTF-16 editor indices as specified in [frontend-behavior.md](frontend-behavior.md).

The frontend ignores every identical consecutive operator click or keystroke,
including repetitions that could form a valid binary/unary combination. Typing
the keys for `2--3` produces `2-3`; users can enter `2-(-3)` to subtract a negative
value. This rule applies to operator input, not repeated numeric digits.

The domain parser validates the submitted expression using its own grammar;
the API does not apply the frontend input filter. A direct API request for
`2--3` is valid and yields `5`, while `--3` is invalid. Pasting preserves the two minus signs. The editor checks the character immediately before the selection.

## Extension guarantee

An operation addition should preserve the meaning and results of previously
supported expressions under the established numeric rules. It should not
require edits to unrelated arithmetic implementations or a new HTTP endpoint.

Small changes to syntax recognition, parser rules, operation types, evaluation
dispatch, documentation, and tests are allowed. Registration alone, with no
parser or evaluator changes, is not required.

Exponentiation fits the binary form. Both square-root spellings build the
same unary form. Percent remains identifiable to an enclosing addition or
subtraction through grouping and unary signs, so `200 + -10%` gives 180.
The [advanced operations design](advanced-operations.md) records the operand
rules and the parser and evaluator changes.

## Verification implication

Existing expression behavior must be protected by tests when adding operations.
Tests must also protect the use of the retained numeric result, rather than the
rounded display text, when continuing a calculation.
Frontend tests must cover duplicate-input suppression for clicks and typing;
backend tests must protect the separate expression semantics.
The accepted test ownership matrix is in [testing-strategy.md](testing-strategy.md).
Calculator unit tests own detailed domain behavior; HTTP unit tests use stubs
and assert that invalid transport requests do not invoke calculation. Focused
integration tests use the real calculator, and a few browser journeys exercise
the actual frontend and backend. Frontend unit tests and coverage reports for
both layers are required. See the [coverage report](coverage-report.md).

The accepted domain test boundary is Calculate's observable behavior, with
targeted internal tests where useful. Tests do not require exporting expression
types or low-level parsing/evaluation entry points.
