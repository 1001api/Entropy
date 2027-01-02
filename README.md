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
  <a href="#configure-visitor-behavior">Behavior</a> ·
  <a href="#optional-offline-calibration">Calibration</a> ·
  <a href="#examples">Examples</a> ·
  <a href="#documentation">Documentation</a> ·
  <a href="#tech-stack">Tech stack</a>
</p>

![Visitor journeys showing how riders move from browsing routes to checking vehicles across five steps](.github/images/journeys.png)

## Deploy the live demo on Coolify

Select the `demo` branch and the [Dockerfile build pack](https://coolify.io/docs/applications/builds/dockerfile). Set the exposed port to `8080` and route your HTTPS domain to it. Use `GET /api/simulation` for the health check. Docker builds the dashboard from source before Go embeds it in the demo binary.

Before the first deployment, mount a persistent named volume at `/app/.entropy` writable by UID 10001. Run one replica and stop the old container before starting its replacement. Pebble locks the world for exclusive access. The demo reopens the same world on startup and never schedules a reset. Monitor disk usage and back up the volume.

The container runs `entropy demo` and starts traffic immediately. The bundled TransJakarta API listens only on loopback. The public dashboard exposes the active YAML and visitor history. Anyone with access can also send POST requests to control world events, which may increase traffic to the configured target. Keep secrets and real customer data out of the demo.

| Coolify runtime variable | Default | Effect |
| --- | --- | --- |
| `DEMO_POPULATION` | `10000` | Number of simulated riders |
| `DEMO_TIME_SCALE` | `1` | Real time in Asia/Jakarta at 1× |
| `DEMO_TARGET_URL` | `http://127.0.0.1:18080` | A different URL disables the bundled API. Use an authorized test service with the same transit endpoints and response fields. |

Redeploy to apply changes. The target URL is public. The scenario sends registration, wallet, ticket and feedback writes. Only point it at a disposable implementation of these endpoints. Entropy binds saved visitors to their original origin. Use a separate volume for a different origin and keep the existing volume for the original target. Ordinary `entropy run` remains local and editable.

Open **Monitor → World events** (`/#world`) for automatic events and their expected effects on simulated demand. Overnight connections run daily from 00:00 to 00:45 Jakarta simulation time. Morning rain has a 45% daily chance between 06:00 and 09:30. A service alert starts at a random time each afternoon or evening and lasts 30–60 minutes within 16:30–20:00. Viewers can trigger, pause, resume and stop events for everyone. Configuration and simulation controls stay locked.

These are fictional scenarios. Times, delays and probabilities are illustrative. The bundled demo changes both rider decisions and service.

| Event | Jakarta simulation time | What to look for |
| --- | --- | --- |
| Maintenance | Daily 02:00–02:15 | The bundled API redirects requests to `/maintenance` with HTTP 303. Browsers display the HTML notice. The API monitor shows both the original 303 and the rider’s GET request for the notice. The original action still fails. `/health` stays available. |
| GBK concert arrivals | Saturday 16:00–19:00 | Students, flexible riders and weekend explorers plan Blok M → Senayan on corridor 1. Check-ins spread over 90 minutes. |
| GBK concert exit | Saturday 21:30–23:00 | A separate sample of riders checks in over 12 minutes. Senayan → Pluit can involve a transfer from corridor 1 to 9 at Semanggi. |
| JIS match | Friday 16:30–19:00, 50% chance | A 60–120 minute wave of requests for Senen → Jakarta International Stadium on corridor 14. |
| Ancol outing | Sunday 08:00–12:00 | Leisure trips from Pluit to Ancol on corridor 12 build over the morning. |
| Jakarta anniversary | 22 June, all day | The bundled API quotes and charges Rp1. Planning and purchase weights rise. Compare tickets, fares and top-ups. |
| Car Free Day | Sunday 06:00–11:00 | Corridor 1 skips Bundaran HI and takes 8 minutes longer. Riders compare stops. |
| Flash flood | Daily 18% chance, 45–120 minutes within 12:00–21:00 | Grogol closes. Corridors 3, 8 and 9 take 18 minutes longer. |
| Ramadan commute | 8 February–9 March 2027, 15:30–18:00 | Office commuters and students plan earlier returns before iftar. Update this example window each year. |
| New Year’s Eve | 31 December 23:30–1 January 01:00 | Check Bundaran HI arrivals and `new_year_eve_plans` for Monas → Blok M. |
| Payday | 25th of each month, 08:00–20:00 | Riders with less than Rp15,000 may top up Rp20,000 before planning a trip. |
| Mass demonstration | Weekdays 6% chance, 90–180 minutes within 10:00–19:00 | All operating corridors skip alternate departures. New trips take 24 extra minutes. Service checks increase and ticket purchases become less likely. |

In the bundled demo, rider reach controls who reacts proactively. Everyone encounters the same service changes. The API maps each scheduled departure to simulation time. Buses already underway keep their trip duration, and closed stops are unavailable for boarding, transfers and destinations. When disruptions overlap, the largest event delay applies alongside ordinary peak and roadwork delays. The standalone sample server and external targets keep their own timetables.

Look for `gbk_concert_arrivals_plans`, `gbk_concert_exit_plans`, `jis_match_plans` and `ancol_outing_plans` in custom counters. They count successful plans. Each venue plan can lead to the ordinary arrival, wallet and ticket decisions. The two GBK waves sample audiences independently. The [Senayan stop represents GBK](https://www.antaranews.com/berita/4192572/halte-transjakarta-gbk-resmi-berubah-nama-jadi-halte-senayan-bank-dki) in this simplified network.

The annual fare models the [22 June 2025 Jakarta anniversary promotion](https://www.antaranews.com/berita/4912785/tarif-mrt-lrt-dan-transjakarta-hanya-rp1-saat-hut-jakarta-22-juni/). Repeating it every year is a demo assumption. In the bundled demo the promotion follows the simulated Jakarta date, even at accelerated speed. The standalone sample API uses Jakarta wall time. Manually triggering an event in a local run changes rider demand only. External targets control their own prices.

Open **Monitor → Target application** (`/#target`) to see HTTP exchanges received by the bundled API. Select a request to pause the view, inspect public response fields and follow the visitor back into Entropy. Pausing only stops updates in that tab. The API keeps the latest 200 exchanges in memory and streams batches once a second. It omits raw headers, query strings and bodies. The map shows direct stop and corridor requests over scheduled service, with bus positions refreshed every ten seconds. The target view is unavailable with an external target.

## Why Entropy?

When you know the load you want to test, tools like [k6](https://grafana.com/docs/k6/latest/using-k6/scenarios/executors/) give you precise control. You can ramp up to 500 concurrent virtual users or start 100 iterations per second and check whether your API meets its latency targets.

Sometimes you know more about your users than your traffic. You might know how many people use your service and when they tend to log in, but have little idea how many requests per second to expect at peak hours.

**In Entropy, you define the population and measure the load it generates.** The [transit scenario](examples/transjakarta/entropy.yaml) models 1,000 riders. Office commuters make up 34% of the population and check back more often during rush hour. Students head home earlier, while closing shifts bring riders back after 22:00. As their routines overlap, you can measure when traffic peaks, how high it gets and which endpoints carry the most load.

## Features

| Feature | What you can do |
| --- | --- |
| Population and routines | Set the population size, assign each persona a share and define when visitors wake up, visit and return. |
| Action selection | Give actions relative weights, prerequisites and cooldowns. Visitor traits, goals and past choices influence which action comes next. |
| HTTP workflows | Sign in, reuse values from earlier responses, chain requests or fetch independent resources in parallel. |
| Persistent visitors | Keep data for one session or remember it across visits. Resume a saved population with its history intact. |
| [Visitor behavior](#configure-visitor-behavior) | Tune pauses, learning, recovery, habit and popularity. Use a response field to delay a visitor’s next decision. |
| [Offline calibration](#optional-offline-calibration) | Fit pause timing and optional departure odds from anonymized summaries and check the fit against a second period. |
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

## Explore the TransJakarta demo

The [scenario](examples/transjakarta/entropy.yaml) uses the endpoints of [TransJakarta’s 14 numbered BRT corridors](https://transjakarta.co.id/routes) plus route 13B (Puri Beta – Pancoran) and a reduced set of interchange stops. The [sample server](internal/transit/) generates all trips locally. Stop sequences, service levels, incidents, rider preferences and fares are illustrative. No live feeds, real payments or operator accounts are involved.

**Reading the request rate.** The hosted demo defaults to 10,000 riders at 1×. Averaging 10 requests per second over a day would take 864,000 requests, or about 86 per rider. Compare the same Jakarta hours across days. Riders sleep, leave visits, wait between checks and pause after buying tickets. A single stop check can send two requests.

The model uses [Jakarta’s 2019 TransJakarta peak windows](https://jdih.jakarta.go.id/dokumenPeraturanDirectory/0031/2019PERGUB0031013.pdf#page=4) (06:00–09:00 and 16:00–20:00) as a guide. Shares, app habits and individual schedules are assumptions. Each rider’s schedule shifts by a consistent offset.

| Riders | Share | Typical behavior (WIB) |
| --- | ---: | --- |
| Office commuters | 34% | Check vehicles on weekday trips around 07:00 and 17:30. |
| Students | 16% | Check stop arrivals before classes and around 15:00. |
| Flexible riders | 12% | Browse routes for midday errands and weekend outings. |
| Overnight riders | 4% | Check service around midnight and before dawn. |
| Early shift workers | 10% | Revisit favorite corridors around 05:00 and 14:00, Monday through Saturday. |
| Closing shift workers | 9% | Travel around noon and check night service after 22:00, Wednesday through Sunday. |
| Transfer commuters | 8% | Prioritize trip plans and arrivals, comparing stops when waits are long. |
| Weekend explorers | 7% | Plan weekend outings and respond to venue events. |

Saved riders keep their persona, traits and waking hours across redeploys. Updated routines apply by name. To try the full mix with a persistent demo, use a fresh volume and retain the previous volume for rollback.

**Service hours (WIB).** All 14 numbered corridors run around the clock. During [AMARI service](https://news.detik.com/berita/d-7705774/kode-rute-bus-amari-transj-berubah-mulai-1-januari-2025-cek-infonya) from 22:00 to 05:00, corridor 13 runs between Puri Beta and Tegal Mampang in both directions. Daytime trips extend to Ciledug. The demo approximates 13B departures as 05:00 to before 22:00. Buses already underway finish their original trips. The simulated overnight intervals are 15 minutes on corridor 1 and 20 minutes elsewhere. The API and map use Jakarta wall time even when rider simulation runs faster.

**Follow a rider.** Open Behavior → Visitor journeys. A new visitor can read service conditions or browse routes. A returning rider can open a favorite or revisit a recent corridor. The selected corridor determines the origin and available destinations. After 15:00 Jakarta time, the example suggests the reverse direction. Some destinations require a transfer. Riders may leave at any decision, including before signing in or paying.

| What to look for | How the sample works |
| --- | --- |
| Route preferences | Eight personas follow different routines. Ranked route IDs, persistent interests, learned rewards and saved favorites influence later visits. |
| Stop comparisons | A stop page fetches stop details and arrivals in parallel. A wait of at least eight minutes can trigger two more arrival checks at distinct stops. |
| Trip planning | The planner minimizes arrival time across scheduled runs with five minutes to change buses. Entropy reads the destination stop in a dependent second request. Check `planned_trips` and `transfers`. |
| Wallet and ticket | Protected actions trigger registration, login or token refresh. A synthetic wallet starts with Rp5,000. Trips normally cost Rp2,000 from 05:00 until 07:00 and Rp3,500 otherwise. The simulated 22 June fare is Rp1. A rider can add Rp20,000 or recover after a declined tap. Compare `tickets`, `fares_idr`, `declined_taps` and `topups`. |
| After boarding | The ticket duration adds a pause capped at two hours, subject to the visit budget. On later visits riders can review history, rate a trip and plan a return from their last destination. Track these plans with `return_plans`. Compare `stars` and `reviews`. |
| Delays and failures | One corridor gets a 12-minute delay on departures in the first 15 minutes of each hour. Its vehicle feed returns HTTP 503 with `Retry-After` during the first minute. Look for `alerts_opened`, `arrival_checks` and `wait_minutes`. A low balance is a separate HTTP 422 business rejection. |

The API uses Jakarta wall time. Departures run every five minutes during weekday peaks, every ten minutes off peak, every twelve minutes on weekends and every twenty minutes overnight. Accelerating Entropy accelerates rider decisions only. Keep 1× for aligned clocks.

**Trigger a world event locally.** While the transit simulation is running with `entropy run`, open **Monitor → World events** and trigger **Service alert**. Its default duration is one simulated hour. For reached riders, the service status selection weight rises to 4× over five minutes and returns to baseline over the final ten minutes. Pause freezes this event while the world continues. Resume keeps the same audience and time remaining. Choose Stop to cancel outstanding early check-ins. The control drains in-flight requests and reschedules the same population. It can briefly interrupt traffic.

**Try randomized events.** Use [rain.yaml](examples/transjakarta/rain.yaml) with the same local server for a smaller, read-only scenario. Every weekday at 16:30 Jakarta simulation time, the world has a 30% chance of heavy rain until 18:00. An estimated 60% of office commuters and students respond. Each gets one chance to check in earlier during the first 20 minutes. Service status has three times its usual selection weight for those riders while rain lasts. A separate route announcement has a 40% daily chance of starting at a random time between 06:00 and 09:00 and lasting 25–55 minutes within that window. The server keeps its own timetable.

Overview shows active events, their audiences and expected effects above Performance. Compare those expectations with actual requests. To reproduce a rainy window, set `chance: 1` in a copy of the scenario. See [world events](skills/entropy/references/behavior.md#world-events) for timing and scheduling rules.

**Inspect the API locally.** While the sample runs, try [corridors](http://127.0.0.1:18080/routes), [a vehicle map response](http://127.0.0.1:18080/routes/1/vehicles), [Monas arrivals](http://127.0.0.1:18080/stops/monas/arrivals), [a transfer itinerary](http://127.0.0.1:18080/plan?from=blok-m&to=jis) and [service alerts](http://127.0.0.1:18080/service). Keep this API on loopback.

The sample stores synthetic accounts under `.entropy/transit` in the server working directory. Each account keeps its favorite, balance, ten latest tickets and sixteen recent payment receipts for idempotent retries. An ephemeral Entropy world leaves these files intact. In Coolify, the same persistent volume holds both the API accounts and the simulation world.

## How it works

Entropy gives each visitor a schedule, a set of traits and a memory. An event queue keeps track of when each visitor is due to act. A population of 1,000 riders might have only a few active visitors overnight and hundreds during the morning commute.

During a visit, each rider goes through the same decision loop.

```mermaid
flowchart LR
    A{Stay?} -->|Yes| E[Choose an eligible action]
    E --> B[Call the API]
    B --> C[Update visitor state]
    C -->|After a delay| A
    A -->|No| D{Churn?}
    D -->|No| F[Schedule next visit]
    D -->|Yes| G[Stop scheduling this visitor]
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
    session.routes: "$.routes[*].id"
choose_route:
  method: GET
  path: /routes/${session.routes.preferred}
  category: discovery
  weight: 8
  requires: {session.routes: {exists: true}, session.destination: {exists: false}}
```

1. **Check eligibility.** A new session has no route IDs. The `requires` rule excludes `choose_route` despite its weight of 8. The rider can still pick `network`, which has a weight of 2.
2. **Save the response.** Suppose the rider picks `network`. Entropy sends `GET /routes` and uses `capture` to save the returned IDs in `session.routes`.
3. **Choose again.** Now `choose_route` can compete with other actions if the rider stays. If it wins, `.preferred` uses the list rank and rider interests to pick a saved ID and Entropy sends a request such as `GET /routes/6`.

When the rider leaves, Entropy clears the session data. Values saved under `memory` carry over to the next visit, as in the [reading scenario](examples/reading/entropy.yaml), where visitors remember recent articles. Across the population, these individual decisions determine how often each endpoint gets called and when requests overlap.

Entropy sends HTTP requests directly. Browser rendering and frontend JavaScript are outside the simulation.

## The math behind Entropy

The formulas below use the [default behavior settings](#configure-visitor-behavior). Entropy uses **agent-based simulation**. An event queue determines when each visitor acts. When a visitor is free to choose, Entropy first decides whether to stay, then draws from the available actions.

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

Actions can explicitly add a bounded pause based on a numeric response field. See [Configure visitor behavior](#configure-visitor-behavior).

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

## Configure visitor behavior

Start with the defaults. To change the typical pause across a scenario, merge the keys you need into its existing `simulation` section. For example, this doubles the median pause and halves the learning rate.

```yaml
simulation:
  behavior:
    think_median: 6s
    learning_rate: 0.15
```

| Key under `simulation.behavior` | Default | Effect |
| --- | --- | --- |
| `think_median` | `3s` | Median base pause before trait and routine adjustments. Accepts 250ms to 1m. |
| `think_spread` | `0.7` | Log standard deviation from 0 to 5. Zero removes random variation in the base pause. |
| `leave_odds` | `0.05` | Nonnegative starting odds. For a neutral visitor, 0.05 gives a 0.05 / 1.05 ≈ 4.8% chance of leaving. |
| `fatigue_half_life` | `15m` | Simulated time for fatigue to halve. |
| `frustration_half_life` | `5m` | Simulated time for frustration to halve. |
| `learning_rate` | `0.3` | Fraction of the gap to the latest category reward closed per completed action. |
| `habit_rate` | `0.2` | Fraction of the gap to full habit closed at the end of a visit. |
| `habit_half_life` | `168h` | Simulated time for habit to halve. |
| `zipf_exponent` | `1.15` | Higher values concentrate `.preferred` draws on earlier rows. Accepts 1.01 to 5. |

Half-lives must be positive. Learning and habit rates range from 0 to 1. A zero rate stops new updates without erasing saved values. Habit still decays.

### Override a single action

Place `think_time` beside the action's `method` and `path`. Override either base setting independently. To add time based on the response, supply `from`, `multiplier` and `cap` together.

```yaml
inspect:
  method: GET
  path: /preview
  think_time:
    median: 2s
    spread: 0
    from: $.data.duration_seconds
    multiplier: 0.8
    cap: 10m
```

Suppose the API returns `{"data":{"duration_seconds":100}}`. With impulsiveness 0.5 and attention 1, the base pause is 2 seconds. The response adds 100 × 0.8 = 80 seconds. At 10× speed, the visitor waits **8.2 wall seconds** after the response, assuming a fast success, enough visit budget and no `Retry-After` header. Other visitors can act during that pause.

- Use a positive multiplier in simulated seconds per unit. The cap applies only to the extra pause and must be positive and at most 24h.
- Only a successful final response can add time. A missing, nonnumeric or nonpositive field adds nothing. Slow responses and failures have [separate effects](#4-update-state-from-the-response).
- Put timing on the parent of a sequence or repeat. A parallel group can override the base pause but has no single final response for `from`.

**Migrating a reading scenario?** Metrics now count observations only. If you relied on the implicit `words` delay, add `think_time: {from: $.words, multiplier: 0.192, cap: 30m}` to the action. The [reading example](examples/reading/entropy.yaml) shows how to record the metric and configure the delay independently.

### Optional offline calibration

If you have anonymized observations from two separate periods, use the first to fit the model and the second to check it. Without comparable observations, keep the defaults or set explicit assumptions.

Save a file such as `../stats.yaml`. The following numbers are illustrative.

```yaml
training:   {p50: 5s, p95: 12s, leave_rate: 0.10}
validation: {p50: 5.1s, p95: 13s, leave_rate: 0.11}
```

- **Pause durations** measure the time from response completion to the next decision. Use neutral conditions (impulsiveness 0.5 and attention 1). Exclude action overrides, added delays and pauses cut short by visit limits. Both periods must satisfy `250ms < p50 <= p95 < 1m`.
- **Leave rate** is optional. Use voluntary exits divided by eligible decisions, excluding forced exits, with engagement 0.5, attention 1 and zero fatigue and frustration. Supply a fraction in `[0, 1)` for both periods or omit it from both.

Try the sample against the shop scenario from the repository root.

```sh
./entropy calibrate --config examples/shop/entropy.yaml --stats ../stats.yaml
```

Entropy fits `think_median` and `think_spread` from the training quantiles and converts the optional leave rate to `leave_odds`. It compares the fit with the current defaults using the validation period. Lower errors are better.

| Validation measure | Shop defaults | Sample fit |
| --- | ---: | ---: |
| Mean absolute log error across p50 and p95 | 0.4228 | 0.0499 |
| Absolute error in departure probability | 6.24 percentage points | 1.00 percentage point |

The command prints the two timing settings together if timing improves. It recommends departure odds independently. Merge the suggested keys into your scenario's existing `simulation.behavior` and run `./entropy validate --config entropy.yaml`. Action overrides still take precedence.

Calibration reads local files without sending traffic, opening a world or rewriting YAML. It only evaluates the neutral timing and departure models. Check learning, retention, popularity and conversion separately.

## Dashboard

**Overview** shows how many visitors are active, when they will make decisions, and how quickly the API responds.

![Overview of the transit simulation with scheduled decisions, request volume, and latency percentiles](.github/images/overview.png)

**Compare runs** lets you check whether a change in throughput coincided with a change in P95 latency. The screenshots use accelerated time and a separate local port for the sample API.

![Two transit runs compared by request rate and P95 latency](.github/images/compare.png)

## Examples

| Scenario | What to explore |
| --- | --- |
| [TransJakarta](examples/transjakarta/entropy.yaml) | Commuters, students, and overnight riders |
| [Shop](examples/shop/entropy.yaml) | Ranked product preferences, authentication and checkout |
| [Reading](examples/reading/entropy.yaml) | Response-based pauses and memory across visits |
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
