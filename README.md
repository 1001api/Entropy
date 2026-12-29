<p align="center">
  <img src=".github/images/entropy.svg" width="72" alt="">
</p>
<h1 align="center">Entropy</h1>
<p align="center">
  <strong>Behavioral Simulation Testing for HTTP</strong><br>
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

When you know the load you want to test, tools like [k6](https://grafana.com/docs/k6/latest/using-k6/scenarios/executors/) give you precise control. You can ramp up to 500 concurrent virtual users or start 100 iterations per second and check whether your API meets its latency targets.

Sometimes you know more about your users than your traffic. You might know how many people use your service and when they tend to log in, but have little idea how many requests per second to expect at peak hours.

**In Entropy, you define the population and measure the load it generates.** The [transit scenario](examples/transjakarta/entropy.yaml) models 1,000 riders. Office commuters make up 45% of the population and check back more often during rush hour. Students follow a different schedule. As their routines overlap, you can measure when traffic peaks, how high it gets and which endpoints carry the most load.

## Features

| Feature | What you can do |
| --- | --- |
| Population and routines | Set the population size, assign each persona a share and define when visitors wake up, visit and return. |
| Action selection | Give actions relative weights, prerequisites and cooldowns. Visitor traits, goals and past choices influence which action comes next. |
| HTTP workflows | Sign in, reuse values from earlier responses, chain requests or fetch independent resources in parallel. |
| Persistent visitors | Keep data for one session or remember it across visits. Resume a saved population with its history intact. |
| Offline preview | Validate YAML and data files with `entropy validate`. Preview a new visitor’s action weights and inputs with `entropy dry-run`. |
| Simulation controls | Accelerate the clock to explore a full day of traffic. Start and stop runs from the dashboard or set a duration on the command line. |
| Visitor journeys | Inspect an individual visitor’s choices and session history, then use conversion funnels to see where visitors drop out. |
| Performance and outcomes | Track custom metrics such as successful vehicle lookups and compare throughput and latency percentiles across runs. |

## AI agents

We recommend letting your coding agent inspect your project and draft the first scenario. It can trace how requests fit together from your routes and tests. You know how people use your app, so review the proposed personas, routines and actions before sending traffic.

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

Entropy gives each visitor a schedule, a set of traits and a memory. An event queue keeps track of when each visitor is due to act. A population of 1,000 riders might have only a few active visitors overnight and hundreds during the morning commute.

During a visit, each rider goes through the same decision loop.

```mermaid
flowchart LR
    A{Choose} -->|Act| B[Call the API]
    B --> C[Update visitor state]
    C -->|After a delay| A
    A -->|Leave| D[Schedule next visit]
```

### One rider's trip through the API

Consider two actions from the [transit scenario](examples/transjakarta/entropy.yaml). The order they appear in YAML doesn't determine which runs first. The link between them is the route ID.

```yaml
network:
  method: GET
  path: /routes
  category: discovery
  weight: 2
  capture:
    session.route_id: $.routes[*].id
choose_route:
  method: GET
  path: /routes/${session.route_id.random}
  category: discovery
  weight: 8
  requires: {session.route_id: {exists: true}}
```

1. **Check eligibility.** A new session has no route IDs. The `requires` rule excludes `choose_route` despite its weight of 8. The rider can still pick `network`, which has a weight of 2.
2. **Save the response.** Suppose the rider picks `network`. Entropy sends `GET /routes` and uses `capture` to save the returned IDs in `session.route_id`.
3. **Choose again.** Now `choose_route` can compete with other actions if the rider stays. If it wins, `.random` picks one saved ID and Entropy sends a request such as `GET /routes/6`.

When the rider leaves, Entropy clears the session data. Values saved under `memory` carry over to the next visit, as in the [reading scenario](examples/reading/entropy.yaml), where visitors remember recent articles. Across the population, these individual decisions determine how often each endpoint gets called and when requests overlap.

Entropy sends HTTP requests directly. Browser rendering and frontend JavaScript are outside the simulation.

## The math behind Entropy

Entropy uses **agent-based simulation**. An event queue determines when each visitor acts. When a visitor is free to choose, Entropy first decides whether to stay, then draws from the available actions.

### 1. Determine which choices are available

A visitor's schedule or visit budget can force a wait or departure. An ongoing sequence or pending authentication step can determine the next request directly.

For a weighted draw, let $A$ be the set of eligible actions. Actions outside $A$ score zero. For example, `choose_route` is unavailable until the rider has a route ID. Cooldowns, repeat limits, blocks and unmet requirements can also exclude an action.

### 2. Score actions and the option to leave

For each action $i \in A$, Entropy combines its YAML weight $w_i$, personality factor $p_i$ and adjustment multiplier $m_i$. Fatigue $f$ reduces every action's score.

```math
s_i = \frac{w_i p_i m_i}{1 + f} e^{Q_{c(i)}}
```

New visitors draw each unspecified trait independently from Beta(2, 2), with mean 0.5 and variance 0.05. Persona values are exact overrides. Saved visitors retain their existing traits.

By default, $p_i = 0.5 + t$, where $t$ is the trait associated with the action's category. For example, discovery uses curiosity. Custom affinity coefficients $c_{ik}$ replace that default with a sum over the configured traits $t_k$.

```math
p_i = \max\left(0,\ 1 + \sum_k c_{ik}(t_k - 0.5)\right)
```

The multiplier $m_i$ combines novelty, repetition, registration status and matching scenario modifiers. If the action is the visitor's current goal, Entropy triples its score.

Each visitor learns an expected reward $Q$ per action category, initially zero. For a positive base score $W$, the utility is $\ln W + Q$. At temperature 1, this gives the adjusted score $W e^Q$. A goal contributes its factor of three once, through $W$. A common category multiplier cancels out when comparing actions in that category.

Leaving has its own odds, independent of the number and weights of eligible actions. The odds rise with frustration $r$ and fatigue $f$, and fall with engagement $e$ and attention $a$. Attention defaults to 1. At zero attention, the routine interrupts the visit before the draw.

```math
s_{\text{leave}} = \frac{(0.05 + r + f)(1.5 - e)}{a}
```

### 3. Convert scores into probabilities

If every action scores zero, the visitor leaves. Otherwise Entropy makes two draws. The first decides whether to stay. The second chooses an action in proportion to its score.

```math
P(\text{stay}) = \frac{1}{1+s_{\text{leave}}},
\qquad P(i) = P(\text{stay})\frac{s_i}{\sum_{j \in A}s_j}
```

For example, with adjusted scores of 2 for `network` and 8 for `choose_route`, a rider who stays chooses a route 80% of the time. If the probability of staying is 90%, the overall chance of choosing a route is 72%. Doubling both action weights leaves these probabilities unchanged.

### 4. Update state from the response

Saved response values can unlock actions or change which rules match. At each decision, Entropy reduces fatigue and frustration according to elapsed simulation time since the previous decision. After $m$ simulated minutes, fatigue is multiplied by $2^{-m/15}$ and frustration by $2^{-m/5}$. This recovery continues across visits. Pausing the simulation freezes recovery.

Each completed logical action updates its category once, including sequences and parallel pages. Success gives reward $r = +1$. Failures and scenario-defined rejections give $r = -1$, even for a rejected HTTP 200. Authentication requests and pending authentication retries leave rewards unchanged.

```math
Q' = Q + 0.3(r - Q)
```

This keeps $Q$ between −1 and 1. Learning persists across visits and reloads. Older worlds start with neutral rewards. Running `entropy reconcile` after a backend reset clears them.

Completing a logical action adds 0.03 fatigue. For patience $p$, the slow-response threshold is $\tau = 1 + 5p$ seconds. The final request's elapsed wall time $d$ in seconds adds frustration even below this threshold. Failures add a further penalty.

```math
\Delta r = 0.2\ln(1+d/\tau) + \begin{cases}
0.6 - 0.4p & \text{on failure}, \\
0 & \text{on success}.
\end{cases}
```

After a logical action, the visitor pauses for a log-normal thinking time with a 3-second median and log standard deviation 0.7 before adjustments. Entropy multiplies by (1.5 − impulsiveness) and (2 − attention), then limits the base pause to 0.25–60 simulated seconds. Slow or failed actions add 10 seconds times the updated frustration.

A successful `consumption` action that reports a positive `words` metric adds reading time, capped at 30 simulated minutes. The [reading example](examples/reading/entropy.yaml) assumes visitors read 80% at 250 words per minute, adding 192 seconds for 1,000 words. These defaults are modeling assumptions.

**Is it a Markov chain?** Two visitors who just took the same action can have different probabilities for their next choice. A Markov model would need to include the relevant history, saved values, traits, fatigue, frustration and time in its state. Entropy recomputes the scores at each draw.

See the implementation of [choice and scoring](internal/simulation/choose.go), [response handling](internal/simulation/http.go) and [event scheduling](internal/jobs/job.go).

### 5. Select resources by interest and popularity

Use `/products/${session.ids.preferred}` or `$dataset.products.preferred.id`
in requests when list order represents popularity. Rank starts at 1 and
weight falls as $(\mathrm{rank}+1)^{-1.15}$. The visitor gives four times the weight
to a stable subset of categories derived from their saved seed. Selection
uses a row's `category`, then `id`, scalar value or position as available.
Use `.random` for uniform draws. Each occurrence draws independently.

### 6. Schedule return visits

Default return proposals use a Weibull distribution with shape 0.8 and scale
`(5 - 4 × engagement) / (1 + habit)` hours. Each completed visit closes
20% of the gap to full habit. Habit halves every seven simulated days.
Proposals at the midpoint of waking hours are twice as likely to be accepted
as those at the edges. Sleep defers returns into the first quarter of the
next waking period plus up to ten minutes of jitter.
Explicit `return_interval` values keep uniform 50–150% jitter before sleep
and routine adjustments. A routine interval takes precedence.

Set persona `churn: 0.02` for a 2% baseline chance of permanently leaving
after a visit. The default is zero. Frustration increases the odds. Habit
and positive satisfaction reduce them. Satisfaction moves 10% toward +1
or −1 with each category reward. Churned visitors remain in People without
a deadline across restarts until reconciliation or reset.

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
