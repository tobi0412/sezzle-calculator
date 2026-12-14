# Prompt log

I used [Orca](https://github.com/stablyai/orca) as my development workspace.

I named two skills directly in my prompts. Each skill provides instructions for a particular task.

- [Grill With Docs](https://github.com/mattpocock/skills/blob/5863806dd4e15c63174bee4e7515a4256792ecfa/skills/engineering/grill-with-docs/SKILL.md) guides a design interview one question at a time and records decisions as they are confirmed.
- [Frontend Design](https://github.com/anthropics/skills/blob/e4bb5d960d87126ff3b3a8af1a104b7db67560ba/skills/frontend-design/SKILL.md) guides choices about layout, typography, and color. I used it for the calculator interface refresh.

### Supporting skills used by the assistants

- **Architecture.** [Hexagonal Architecture](https://github.com/affaan-m/ecc/blob/HEAD/skills/hexagonal-architecture/SKILL.md), [Model the Domain](https://github.com/backnotprop/pstack/blob/4a4f41c46c67a006658ac17cef2d092593f6b26a/skills/principle-model-the-domain/SKILL.md) informed the separation of HTTP from arithmetic and the model for expressions.
- **Frontend implementation.** [TypeScript Best Practices](https://github.com/backnotprop/pstack/blob/4a4f41c46c67a006658ac17cef2d092593f6b26a/skills/typescript-best-practices/SKILL.md), [Type System Discipline](https://github.com/backnotprop/pstack/blob/4a4f41c46c67a006658ac17cef2d092593f6b26a/skills/principle-type-system-discipline/SKILL.md), [React Best Practices](https://github.com/vercel-labs/agent-skills/blob/HEAD/skills/react-best-practices/SKILL.md) guided the frontend types, handling of API outcomes, and React component changes.
- **Verification.**  [Web App Testing](https://github.com/anthropics/skills/blob/e4bb5d960d87126ff3b3a8af1a104b7db67560ba/skills/webapp-testing/SKILL.md), [Systematic Debugging](https://github.com/obra/superpowers/blob/22f0b463e7a5e579904dd6211a520321035526f7/skills/systematic-debugging/SKILL.md) supported desktop and mobile browser checks and troubleshooting when the expected browser executable was unavailable.
- **Review.** [Code Review](https://github.com/mattpocock/skills/blob/5863806dd4e15c63174bee4e7515a4256792ecfa/skills/engineering/code-review/SKILL.md) guided the review that found issues with caret movement, composed input, and selection replacement.
- **Workspace and presentation.** [OpenAI Docs](https://github.com/openai/skills/blob/HEAD/skills/.system/openai-docs/SKILL.md), [Orca CLI](https://github.com/stablyai/orca/blob/07c5a33e03a9f6d68c882556dac6fba3b9129dcc/skills/orca-cli/SKILL.md), [Orca Computer Use](https://github.com/stablyai/orca/blob/HEAD/skills/orca-computer-use/SKILL.md), [Orca Chat Visuals](https://github.com/stablyai/orca/blob/HEAD/resources/native-chat-visuals/skills/orca-chat-visuals/SKILL.md) supported the thread-history lookup, workspace and browser access, inspection of the Orca interface, and side-by-side presentation of the calculator at two viewport sizes, respectively.

## First iteration with Grill With Docs

The [docs folder](docs/) contains the output of the Grill With Docs session, including the architecture decisions, domain glossary, API contract, frontend behavior, and testing strategy.

I used `$grill-with-docs` to challenge the design before writing code. I started with a preference for separate operation endpoints. Once I chose full expressions, a single `POST /api/calculations` could handle both `2+3` and `2+3*4`. We settled how precedence, validation, numeric precision, and error reporting would work, then recorded those decisions in the [API contract](docs/api-contract.md) and [decision records](docs/adr/).

The interview also shaped the implementation. Go parses and evaluates expressions independently of HTTP. The React/TypeScript frontend submits expressions and formats results, retaining the full returned value for subsequent calculations. The [testing strategy](docs/testing-strategy.md) covers calculator and handler unit tests, frontend unit tests, integration tests, and browser journeys.

The same thread then moved into implementation. After the first calculation worked in the browser, Docker packaging was added. Three browser journeys passed against the container built from a fresh local clone: repeated equals, correcting a syntax error, and continuing from a result at mobile width. The [README](README.md) contains the startup commands, and the [coverage report](docs/coverage-report.md) records results for both layers.

### Opening prompt as sent

```text
$grill-with-docs Use CHALLENGE.md as the brief. We’ll use React with TypeScript and Go, prioritizing correctness, clarity, and maintainability.

Start by challenging the API design. I’m inclined toward separate endpoints for individual arithmetic operations plus an expression-evaluation endpoint for complex calculations. Help me define the supported calculator behavior, decide whether both approaches earn their place, and work through expression semantics, validation, errors, and a consistent contract.

I want calculation logic independent of HTTP handling and frontend API communication separate from UI components, with minimal abstractions. Challenge those boundaries and the testing strategy for both layers. Resolve the design before implementation and document confirmed decisions as we go.
```

## Calculator interface refresh

### Prompt as sent

```text
$frontend-design improve ui following challenge guidelines
```

## Second iteration with Grill With Docs

I returned to `$grill-with-docs` to add powers, square roots, and percentages to the existing calculator. We started with an example where two interpretations give different answers. I wanted `200 + 10%` to give `220`, but `200 + 10% * 2` to follow multiplication precedence and give `200.2`. We used those examples as acceptance tests. I also chose left-to-right grouping for chained powers and support for both `sqrt(9)` and `√9`. The [advanced operations design](docs/advanced-operations.md) links to the four decisions from this round.

The existing endpoint handled all three operations. Go parsed and evaluated the new expressions, and React handled keypad and keyboard entry. One browser test followed a user calculating `200 + 10%` on a mobile screen, then pressing the square-root key to continue from `220`.

After implementation, I asked for a code review and small fixes. The review caught cases involving caret movement, keyboard composition, and selected text, and led to a stronger test for error highlighting. Go checks, 23 frontend tests, and five browser journeys passed before the changes were [committed together](https://github.com/tobi0412/sezzle-calculator/commit/06862f537a8795a4dc087b13793d9c8acd2522c3).

### Opening prompt as sent

```text
$grill-with-docs Help me extend the existing calculator with powers, square roots, and percentages. Use CHALLENGE.md, the decisions in docs/, and the current implementation as the baseline. Keep the single evaluation endpoint and preserve existing arithmetic behavior.

Start with the choice users are most likely to notice: should 200 + 10% produce 200.1 or 220? Then work through power precedence and grouping (-2^2, 2^3^2), how users enter square roots, and what happens for sqrt(-1). Recommend a consistent rule for each and use concrete examples as acceptance tests.

Group routine choices. Once we settle the behavior, document the decisions in docs/ and outline the changes to the Go parser and evaluator, React keypad and keyboard input, and tests for both layers.
```

## Numeric precision, calculator comparisons and documentation

```text
Use the MAC integrated calculator to run tests against the backend to see if we are missing gaps
```

Finally, I asked for the README to be checked against the challenge brief and the architecture decisions against the implementation.
