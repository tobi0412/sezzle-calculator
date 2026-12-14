# Sezzle Calculator

A React and TypeScript expression editor backed by a Go calculation service.
Type `2+3*4` and press Enter to get `14`. After a result, an operator continues
from its full value and a digit starts a new expression.

Use `^` for powers, `√9` or `sqrt(9)` for square roots, and `%` for
percentages. `200 + 10%` returns `220`, while `200 + 10% * 2` returns
`200.2`. Powers group left to right, so `2^3^2` gives `64`. Use `2^(3^2)`
for `512`. [Advanced operations and examples](docs/advanced-operations.md)

## Run from a fresh clone

From the repository root, with Docker Engine and Docker Compose running:

```sh
docker compose up --build
```

Open [the calculator](http://localhost:8080). The build installs the locked
frontend dependencies, compiles React and Go, and serves both from one container.
The port binds to loopback. To use another port, run
`CALCULATOR_PORT=8081 docker compose up --build` and visit port 8081.
Stop with Ctrl+C and remove the container with `docker compose down`.

## Local development

Use Go 1.23 or newer, Node.js 22.12 or newer, and npm. Start two terminals at the
repository root. In the first:

```sh
cd backend
go run ./cmd/server
```

In the second:

```sh
cd frontend
npm ci
npm run dev
```

Open the local URL printed by Vite. Its development server forwards `/api` to
Go on port 8080. For a production-style local build, run `npm run build` in
`frontend` and open port 8080 with the Go server running from `backend`.

## API

```sh
curl -sS http://localhost:8080/api/calculations \
  -H 'Content-Type: application/json' \
  -d '{"expression":"sqrt(16) + 2^3"}'
```

A successful response is `200 OK` with `{"result":12}`. Division by zero returns
`422 Unprocessable Content` with code `DIVISION_BY_ZERO`. Syntax errors can
include a UTF-8 byte position within the submitted expression. The service
accepts one expression per request and stores no calculations.
An undefined operation such as `sqrt(-1)` or `0^0` returns
`422 Unprocessable Content` with code `MATH_ERROR`.

The pure Go calculator builds a private expression tree before evaluating it.
The HTTP adapter validates and translates requests and errors. The frontend API
function validates server responses, and the editor owns input and display
state. Full finite numbers survive display rounding. Either sign of a zero
result is returned as `0`. See the [API contract](docs/api-contract.md),
[editor behavior](docs/frontend-behavior.md), and [design decisions](docs/adr/0001-design-constraints.md).

## Tests and coverage

From the repository root, run the backend tests and generate a browsable report:

```sh
cd backend
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

To run generated inputs beyond the regular fuzz seeds, use
`go test ./calculator -fuzz=FuzzCalculate -fuzztime=10s` from `backend`.

From `frontend`, install dependencies with `npm ci`, then run:

```sh
npm test
npm run coverage
npx playwright install chromium
npm run e2e
```

The frontend report is `frontend/coverage/index.html`. The browser suite builds
the frontend and starts its own Go server on port 18781. To run it against a
running Docker container instead, use `CALCULATOR_URL=http://localhost:8080 npm run e2e`.
For a preinstalled Google Chrome browser, set `PLAYWRIGHT_CHANNEL=chrome`.
The [coverage summary](docs/coverage-report.md) records measured results.
