# Sezzle Calculator

A responsive React and TypeScript calculator with a stateless Go API. Enter an
expression with the keyboard or keypad and press **Enter** or **=**. Try
`2+3*4` for `14`, then `*2` and **=** for `28`.

[Repository](https://github.com/tobi0412/sezzle-calculator) · [Coverage report](docs/coverage-report.md) · [Architecture decisions](docs/adr/0001-design-constraints.md)

See the [challenge brief](CHALLENGE.md) for the requirements and the [AI prompt log](PROMPTS.md) for the design and implementation sessions.

## Run with Docker

From the repository root, with Docker Engine and Compose v2 running, run

```sh
docker compose up --build
```

Open [localhost:8080](http://localhost:8080). Docker builds the React assets
and Go binary, then runs both in one non-root container bound to loopback.
No local Node.js or Go installation is needed. If the port is busy, use
`CALCULATOR_PORT=8081 docker compose up --build` and open port 8081.
Stop with Ctrl+C and run `docker compose down` to remove the container.

## Run locally

Use Go 1.23+, Node.js 22.12+ and npm. Start two terminals in the repository
root. Port 8080 must be free for the backend and Vite proxy. If you used
the Docker setup above, run `docker compose down` first. Start the backend
in the first terminal.

```sh
cd backend
go run ./cmd/server -addr 127.0.0.1:8080
```

Start the frontend in the second terminal.

```sh
cd frontend
npm ci
npm run dev
```

Open the URL printed by Vite, usually [localhost:5173](http://localhost:5173).
Vite forwards `/api` to Go on port 8080. To try the production build locally,
run `npm run build` in `frontend`. The Go server started above serves
`frontend/dist` at [localhost:8080](http://localhost:8080).

## Using the calculator

| Expression | Result | Rule |
| --- | ---: | --- |
| `(2+3)*4` | 20 | Parentheses override precedence. Write multiplication explicitly. |
| `-2^2` | -4 | Power binds before a leading sign. Use `(-2)^2` for 4. |
| `2^3^2` | 64 | Powers group left to right. Use `2^(3^2)` for 512. |
| `sqrt(4/9)*3` | 2 | Both `sqrt(…)` and `√(…)` accept grouped expressions. |
| `200+10%` | 220 | Adding or subtracting a percentage uses the left operand as the base. |
| `200+10%*2` | 200.2 | Multiplication consumes the percentage as a fraction. |
| `1e-3+0.2` | 0.201 | Scientific notation is supported. Use a decimal point with digits on both sides. |

After success, an operator continues from the full API value. A digit or paste
starts fresh. Pressing equals again evaluates the visible expression again.
Move the caret to edit that expression, or use **Clear** to reset. A syntax
error selects the offending character or places the caret at the end when
an operand is missing. See [editor behavior](docs/frontend-behavior.md) and
[advanced operations](docs/advanced-operations.md).

## API

`POST /api/calculations` accepts one UTF-8 JSON object with exactly one
case-sensitive string field, `expression`. The server stores no history.

```sh
curl -sS http://localhost:8080/api/calculations \
  -H 'Content-Type: application/json' \
  -d '{"expression":"sqrt(16) + 2^3"}'
# 200 OK
# {"result":12}

curl -sS http://localhost:8080/api/calculations \
  -H 'Content-Type: application/json' \
  -d '{"expression":"1/0"}'
# 422 Unprocessable Content
# {"error":{"code":"DIVISION_BY_ZERO","message":"Cannot divide by zero."}}
```

Use `error.code` for program logic. Syntax errors may include a zero-based
UTF-8 byte offset in the decoded expression. For example, `√9+` is missing an
operand at byte 5. The editor translates this offset into a browser selection.

| HTTP status | When it applies |
| --- | --- |
| 400 | Invalid JSON, missing, duplicate, unknown or incorrectly typed fields |
| 413 | Request body exceeds 16 KiB |
| 415 | Missing or unsupported content type or charset |
| 422 | Invalid syntax, more than 1,024 UTF-8 bytes or 64 nested groups, division by zero, overflow or undefined operations such as `sqrt(-1)` and `0^0` |

The [API contract](docs/api-contract.md) lists every error code and validation stage.

## Design decisions

- **One evaluation endpoint** keeps precedence and validation consistent across the keypad, keyboard and direct API calls. The [HTTP handler](backend/api/handler.go) validates requests and maps typed errors to JSON.
- **Parse before evaluating.** The [Go parser](backend/calculator/parser.go) builds a private expression tree. The [evaluator](backend/calculator/calculator.go) runs only after the entire input parses, so `1/0+` reports missing input first.
- **Preserve precision within an expression.** Basic arithmetic, percentages, perfect-square fractions and bounded integer powers use exact fractions. This gives `0.1+0.2 = 0.3`. Other roots, fractional powers and oversized powers use float64. Each step must fit the float64 range. Underflow can produce zero. See [numeric limits and trade-offs](docs/adr/0041-rational-arithmetic.md).
- **Keep display and calculation separate.** The [React editor](frontend/src/Calculator.tsx) displays up to 12 significant digits and continues from the full JSON number. Fractions do not persist between requests. Editing cancels pending work on the client and prevents stale responses from replacing newer input.

### Architecture Decision Records (ADRs)

The [ADRs](docs/adr/) explain why the calculator works this way and how the
design evolved. Start with [ADR 0001](docs/adr/0001-design-constraints.md)
for an overview, or jump to a specific decision.

- [ADR 0003](docs/adr/0003-use-one-calculation-api.md) explains why one endpoint evaluates complete expressions.
- [ADR 0028](docs/adr/0028-calculator-style-result-continuation.md) explains how the editor reuses a result without losing digits to display rounding.
- [ADR 0038](docs/adr/0038-power-precedence-and-grouping.md) explains why `2^3^2` evaluates to `64`.
- [ADR 0041](docs/adr/0041-rational-arithmetic.md) supersedes the original float64-only approach in [ADR 0006](docs/adr/0006-use-float64-arithmetic.md) and describes when calculations use exact fractions.

## Tests and coverage

The [testing strategy](docs/testing-strategy.md) explains what each suite covers.
Run each block from the repository root. The [coverage report](docs/coverage-report.md)
summarizes both layers. Generated HTML reports stay local.

### Backend

```sh
cd backend
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

Open `backend/coverage.html`. The suite includes fuzz seeds. For a longer run,
use `go test ./calculator -fuzz=FuzzCalculate -fuzztime=10s` from `backend`.

### Frontend

```sh
cd frontend
npm ci
npm test
npm run coverage
```

Open `frontend/coverage/index.html`. The coverage command reruns Vitest with V8 instrumentation.

### Browser tests

After installing frontend dependencies, run

```sh
cd frontend
npx playwright install chromium
npm run e2e
```

Playwright builds the frontend and starts a Go server on port 18781. For an
existing Docker deployment, run `CALCULATOR_URL=http://localhost:8080 npm run e2e`
from `frontend`. To use an installed Google Chrome instead of downloading Chromium,
set `PLAYWRIGHT_CHANNEL=chrome` when running either command.
