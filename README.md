<p align="center">
  <img src=".github/images/entropy.svg" width="72" alt="">
</p>
<h1 align="center">Entropy</h1>
<p align="center">
  <strong>Behavioral simulation testing for HTTP</strong><br>
  Give visitors routines, preferences, and memory. See how their decisions shape traffic to your API.
</p>
<p align="center">
  <a href="https://github.com/1001api/Entropy/actions/workflows/test.yml"><img alt="Entropy CI" src="https://github.com/1001api/Entropy/actions/workflows/test.yml/badge.svg?branch=main"></a>
  <a href="go.mod"><img alt="Go 1.27.1" src="https://img.shields.io/badge/Go-1.27.1-007D9C"></a>
  <a href="examples"><img alt="Scenarios in YAML" src="https://img.shields.io/badge/Scenarios-YAML-0D9488"></a>
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/License-MIT-0D9488"></a>
</p>
<p align="center">
  <a href="#ai-agents">AI agents</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#features">Features</a> ·
  <a href="#the-math-behind-entropy">The math</a> ·
  <a href="#examples">Examples</a> ·
  <a href="#documentation">Documentation</a> ·
  <a href="#tech-stack">Tech stack</a>
</p>

![Visitor journeys showing how riders move from browsing routes to checking vehicles across five steps](.github/images/journeys.png)

## Why Entropy?

A commuter checks a bus route before leaving home, looks up live arrivals at the stop, then checks again on the way back. A student might use the same endpoints at different hours. What happens to latency when their schedules overlap?

With a fixed request script, you choose the sequence up front. With Entropy, you describe the actions available to each visitor. Their schedule, past choices, and your API's responses influence what they do next. The resulting traffic lets you investigate both sides of a slowdown — which visitors generated the load and which endpoints struggled.

## Features

- **Visitor behavior** — Define personas with different interests, waking hours, and reasons to return.
- **Persistent populations** — Resume a simulation with the same visitors, memories, and history stored locally in Pebble.
- **HTTP workflows** — Sign in, capture response values, chain requests, or fetch independent resources in parallel.
- **Simulation clock** — Speed up time to explore daily routines and rush hours.
- **Live dashboard** — Follow individual sessions, measure conversion, and compare latency across runs.

## AI agents

Open your API project in a coding agent and give it this prompt.

> Follow the Entropy skill at https://github.com/1001api/Entropy/blob/main/skills/entropy/SKILL.md. Inspect my routes and tests, set up Entropy, and create an `entropy.yaml` with realistic visitor personas. Validate it offline, preview the first choices, and explain your assumptions. Stop before sending traffic.

For repeated use, install the [skill](skills/entropy/SKILL.md) in your API project with the [Skills CLI](https://github.com/vercel-labs/skills).

```sh
npx skills add 1001api/Entropy --skill entropy
```

The skill includes setup instructions and a sample scenario. The Entropy executable is built separately.

## Quick start

Try the included TransJakarta example with 1,000 simulated riders and a local sample API. You'll need [Go 1.27.1](go.mod) and two terminals open at the repository root. The dashboard is embedded in the Go binary.

**1. Start the sample API** in the first terminal. Leave it running on port 18080.

```sh
go run ./examples/transjakarta
```

**2. Build Entropy and launch the dashboard** in the second terminal.

```sh
go build -o entropy ./cmd/entropy
./entropy run --config examples/transjakarta/entropy.yaml --ephemeral
```

**3. Watch a journey.** Open [127.0.0.1:8080](http://127.0.0.1:8080), check that the target is `127.0.0.1:18080`, and choose **Start**. Select **60×** to advance one simulated minute per second. Look for requests in the first terminal, then open **Behavior → Visitor journeys** to see which actions riders take together.

Choose **Stop**, then press Ctrl+C in both terminals. Closing the browser leaves the server running. The `--ephemeral` flag discards this demo's local world when the dashboard exits. Omit it to keep visitors between runs.

> [!WARNING]
> Use a disposable target and test accounts. Entropy sends real HTTP requests, including writes, with no request-rate cap. Local world files and backups can contain readable credentials. Discarding a world leaves changes to the target intact.

New projects use `entropy.yaml` and store their world in `.entropy/`. To resume an existing world, pass its original file with `--config` and keep its `database.path` unchanged.

## How it works

```mermaid
flowchart LR
    A[YAML scenario] --> B[Visitor population]
    B --> C{Next decision}
    C -->|Act| D[HTTP request]
    D --> E[Your API]
    E -->|Response| F[Update visitor memory]
    F --> C
    C -->|Wait or leave| G[Schedule next visit or action]
    G --> C
    F --> H[Dashboard]
```

In the [transit scenario](examples/transjakarta/entropy.yaml), a rider can choose a route only after learning which routes exist. This excerpt shows how the first response supplies an ID for the next request.

```yaml
network:
  method: GET
  path: /routes
  category: discovery
  weight: 2
  capture:
    session.route_id: $.routes[*].id
    session.stop: $.routes[*].sample_stop
choose_route:
  method: GET
  path: /routes/${session.route_id.random}
  category: discovery
  weight: 8
  requires: {session.route_id: {exists: true}}
```

The weights influence which eligible action wins. A rider can still leave before choosing a route. Entropy calls the API directly, so browser rendering and frontend JavaScript are outside the simulation.

## The math behind Entropy

Entropy uses **agent-based simulation**. Each visitor has individual traits, a schedule and a memory. At each decision, Entropy uses **weighted random choice** to select among the visitor's available actions and the option to leave. An event queue schedules when each visitor acts again.

**Is it a Markov chain?** Knowing the last action alone is insufficient to predict the next choice. The probabilities also depend on earlier actions, saved response values, fatigue and the current time. A Markov model would need to include that information in its state. Entropy computes probabilities from the visitor's current state and scenario rules each time, without a fixed action-to-action transition matrix.

### 1. Determine which choices are available

The visitor's schedule and visit budget can force a wait or departure. An ongoing sequence can determine the next request directly. When the visitor is free to choose, Entropy assigns a score of zero to blocked actions, actions on cooldown and actions with unmet requirements or missing inputs.

### 2. Score actions and the option to leave

For each eligible action, Entropy starts with its YAML weight and applies the visitor's preferences and current state.

```text
action score = weight × personality × adjustments ÷ (1 + fatigue)
leave score  = (0.05 + frustration + fatigue) × (1.5 − engagement) ÷ attention
```

- **Personality** defaults to `0.5 + category trait`. Custom affinity coefficients replace that factor with `max(0, 1 + Σ coefficient × (trait − 0.5))`.
- **Adjustments** multiply together. They account for novelty, repetition, registration status, matching scenario modifiers and the visitor's current goal. A goal triples the corresponding action's score.
- **Attention** defaults to 1. Lower attention increases the score for leaving. At zero attention, the routine interrupts the visit before the draw.

### 3. Convert scores into probabilities

Entropy divides each score by the same total and draws one outcome from the resulting categorical distribution.

```text
total            = leave score + sum of all action scores
P(choose action) = action score ÷ total
P(leave)         = leave score ÷ total
```

Doubling one action's weight doubles its odds relative to every other unchanged choice. Its probability grows by less than double because the total also increases. If every action scores zero, the visitor leaves.

### 4. Update state from the response

Response values can unlock actions or change which rules match. Elapsed time and failures also affect the visitor's next decision.

```text
slow threshold = 1 + 5 × patience  (seconds)

failed or slower than threshold → frustration increases by 0.6 − 0.4 × patience
successful and within threshold → frustration halves
```

Fatigue reduces all action scores by the same factor, so their relative odds stay the same. It also raises the leave score. Together, these effects make departure more likely as a visit continues. At the start of the next visit, fatigue resets to zero and the visitor retains a quarter of their frustration.

See the implementation of [choice and scoring](internal/simulation/choose.go), [response handling](internal/simulation/http.go) and [event scheduling](internal/jobs/job.go).

## Dashboard

**Overview** shows how many visitors are active, when they will make decisions, and how quickly the API responds.

![Overview of the transit simulation with scheduled decisions, request volume, and latency percentiles](.github/images/overview.png)

**Compare runs** lets you check whether a change in throughput coincided with a change in P95 latency. The screenshots use accelerated time and a separate local port for the sample API.

![Two transit runs compared by request rate and P95 latency](.github/images/compare.png)

## Examples

| Scenario | What to explore |
| --- | --- |
| [TransJakarta](examples/transjakarta/entropy.yaml) | Commuters, students, and overnight riders |
| [Shop](examples/shop/entropy.yaml) | Product discovery, authentication, and checkout |
| [Reading](examples/reading/entropy.yaml) | Remembering articles across visits |
| [Report](examples/report/entropy.yaml) | Loading independent panels in parallel |
| [Sequence](examples/sequence/entropy.yaml) | Chaining and repeating requests |
| [Daily routines](examples/time/entropy.yaml) | How schedules affect activity |

## Documentation

Open **Help → Docs** in the dashboard for walkthroughs, decision formulas, and the YAML, API, and CLI references. To preview a scenario offline, run `./entropy dry-run --config examples/shop/entropy.yaml`.

## Tech stack

Entropy ships as a single Go binary. It serves the dashboard from embedded files and stores simulation data on local disk. Running a simulation requires neither a Node.js process nor a separate database server.

| Area | Technology | Role |
| --- | --- | --- |
| CLI and HTTP | Go 1.27.1, `flag`, `net/http`, `encoding/json` | Parse commands, send visitor requests, and serve the dashboard API. |
| Simulation | Go goroutines, channels, `container/heap`, `x/sync/errgroup` | Generate visitors concurrently and schedule their next decisions by time. |
| Scenarios | YAML, `go.yaml.in/yaml/v3` | Load and edit personas, routines, actions, and response rules. |
| Storage | Pebble v2 | Persist visitor state, pending writes, and event history across runs. |
| Dashboard | JavaScript, JSX, React 19, React DOM | Render simulation controls, the configuration editor, reports, and in-app guides. |
| Visualization | Recharts, D3 Time, SVG | Plot metrics, group events by time, and draw interactive visitor journeys. |
| Design | Tailwind CSS 4, Lucide React, Bricolage Grotesque | Style the interface with utility classes, icons, and a typeface served by Google Fonts. |
| Build | Node.js 24, npm, esbuild, Tailwind CLI, Go embed | Bundle JavaScript, compile CSS, and include the dashboard in the executable. |
| Testing and CI | GitHub Actions, Node.js test runner, Go testing, race detector, `go vet` | Check frontend assets, validate scenarios, and test concurrency and crash recovery. |

See [go.mod](go.mod) and [package.json](internal/dashboard/web/package.json) for dependencies and [Entropy CI](.github/workflows/test.yml) for the automated checks.

## Development

After editing the dashboard, rebuild its assets before compiling Go.

```sh
cd internal/dashboard/web
npm ci
npm test
npm run build
cd ../../..
```

Stop any dashboard using port 8080 before running the integration tests.

```sh
go test ./...
go build -o entropy ./cmd/entropy
```

## License

Entropy is released under the [MIT License](LICENSE).
