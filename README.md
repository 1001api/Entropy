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

Entropy uses **agent-based simulation**. An event queue determines when each visitor acts. When a visitor is free to choose, Entropy draws from the available actions and the option to leave.

### 1. Determine which choices are available

A visitor's schedule or visit budget can force a wait or departure. An ongoing sequence or pending authentication step can determine the next request directly.

For a weighted draw, let $A$ be the set of eligible actions. Actions outside $A$ score zero. For example, `choose_route` is unavailable until the rider has a route ID. Cooldowns, repeat limits, blocks and unmet requirements can also exclude an action.

### 2. Score actions and the option to leave

For each action $i \in A$, Entropy combines its YAML weight $w_i$, personality factor $p_i$ and adjustment multiplier $m_i$. Fatigue $f$ reduces every action's score.

```math
s_i = \frac{w_i p_i m_i}{1 + f}
```

By default, $p_i = 0.5 + t$, where $t$ is the trait associated with the action's category. For example, discovery uses curiosity. Custom affinity coefficients $c_{ik}$ replace that default with a sum over the configured traits $t_k$.

```math
p_i = \max\left(0,\ 1 + \sum_k c_{ik}(t_k - 0.5)\right)
```

The multiplier $m_i$ combines novelty, repetition, registration status and matching scenario modifiers. If the action is the visitor's current goal, Entropy triples its score.

Leaving has its own score. It rises with frustration $r$ and fatigue $f$, and falls with engagement $e$ and attention $a$. Attention defaults to 1. At zero attention, the routine interrupts the visit before the draw.

```math
s_{\text{leave}} = \frac{(0.05 + r + f)(1.5 - e)}{a}
```

### 3. Convert scores into probabilities

Let $X$ be the outcome of the draw. Entropy divides each score by the total $Z$ to obtain a categorical distribution.

```math
Z = s_{\text{leave}} + \sum_{i \in A} s_i
```

```math
P(X = i) = \frac{s_i}{Z},
\qquad
P(X = \text{leave}) = \frac{s_{\text{leave}}}{Z}
```

For example, suppose the **adjusted scores** for `network`, `choose_route` and leaving are 2, 8 and 1. The rider chooses a route with probability $8/11 \approx 72.7\%$. Doubling the route weight raises that probability to $16/19 \approx 84.2\%$. The odds double because the other scores stay fixed. If every action scores zero, the visitor leaves.

### 4. Update state from the response

Saved response values can unlock actions or change which rules match. When a logical action ends, fatigue increases by 0.03. For a visitor with patience $p$, the slow-response threshold is $\tau = 1 + 5p$ seconds. Given elapsed time $d$ in seconds, frustration changes from $r$ to $r'$.

```math
r' =
\begin{cases}
r + 0.6 - 0.4p & \text{if the action failed or } d > \tau, \\
r/2 & \text{if the action succeeded and } d \le \tau.
\end{cases}
```

At the start of the next visit, fatigue resets to zero and the visitor retains a quarter of their frustration.

**Is it a Markov chain?** Two visitors who just took the same action can have different probabilities for their next choice. A Markov model would need to include the relevant history, saved values, traits, fatigue, frustration and time in its state. Entropy recomputes the scores at each draw.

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
