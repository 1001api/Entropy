# Model visitor choices

Choose a small number of distinct goals from the application. In the
[catalog example](../assets/catalog.yaml), browsers favor discovery and
researchers favor consumption. With four visitors the assumed shares assign
three browsers and one researcher. Shares are fractions totaling at most 1.
Remaining visitors use generated defaults. Small groups may get no visitors.

## Translate preferences into actions

- Set persona `traits` to exact values between 0 and 1. For new visitors,
  unspecified traits follow independent Beta(2, 2) distributions centered
  at 0.5. Saved visitors keep their traits. Default category influences are
  discovery → curiosity, consumption and general → engagement, creation →
  patience, social → sociability, transaction and destructive → impulsiveness,
  management → consistency. An action's `affinity` can override this mapping.
- Give eligible actions relative `weight` (default 1, zero disables). A weight
  of 2 gives twice the base weight of 1. Actual choices also depend on traits,
  novelty and repetition. Visitors decide whether to stay first. Increasing
  all weights equally does not keep them longer. With no positive scores they leave.
- Choose categories deliberately. Success increases the relative weight of
  all actions in the same category. Failure or a rejected outcome lowers it.
  The visitor moves the category reward 30% toward +1 or −1 and multiplies
  scores by its exponential. A return goal still triples its score once.
  Rewards persist across visits and reloads until reconciliation or reset.
- Use `requires` for hard prerequisites. Use `modifiers` for preferences, e.g.
  `[{when: {time.weekend: {eq: true}}, multiply: 1.5}]`. Fatigue and frustration
  increase the chance of leaving. Fatigue halves every 15 simulated minutes
  and frustration every 5, including between visits. Slower responses add
  more frustration, especially for less patient visitors. Failures add an
  extra penalty.
- Use `repeatable: false` to prevent consecutive use, `cooldown: 5m` for spacing
  or `once: day` or `once: lifetime` for stronger limits.

## Model time

The examples here use the defaults. Under `simulation.behavior`, tune
`think_median: 3s` (250ms–1m), `think_spread: 0.7` (0–5), nonnegative
`leave_odds: 0.05`, positive `fatigue_half_life: 15m`,
`frustration_half_life: 5m`, `habit_half_life: 168h`, rates
`learning_rate: 0.3` and `habit_rate: 0.2` (0–1), and
`zipf_exponent: 1.15` (1.01–5) for ranked preferences.

Override either base parameter on an action with
`think_time: {median: 2s, spread: 0.4}`. For response-dependent pauses,
add `from: $.duration_seconds`, `multiplier: 0.8` and `cap: 10m` inside
`think_time`. A successful final response adds the positive numeric value
times the multiplier in simulated seconds, bounded by the cap (up to 24h).
Missing and nonnumeric fields add nothing. Keep timing on the parent.
Parallel groups have no single response for `from`. Metrics alone never
change timing.

Set local time before choosing schedules. A persona's `awake: [16, 3]` crosses
midnight. Use two distinct integer hours from 0 through 23. Spread first
arrivals with `arrival_spread` and tune revisits with `return_interval` (both
0–24h). A `return_action` such as `catalog.browse` must exist and should be
reachable with a fresh session.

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


For a commute, add a persona `routine` entry with `name: commute`,
`days: [mon, tue, wed, thu, fri]`, `between: ["07:00", "09:00"]` and
`budget: 10m`. Match `time.activity` against `commute`. For a shared peak,
define a window under `simulation.periods` and match `time.periods.peak`
against true for a window named `peak`. Increasing time scale can concentrate
traffic. Start at 1 and check observed request rates before increasing it.

## Optional calibration

Only with anonymized neutral observations from separate periods, run
`entropy calibrate --config entropy.yaml --stats ../stats.yaml`.
Use aggregate YAML like the following illustrative data.

```yaml
training: {p50: 5s, p95: 12s, leave_rate: 0.1}
validation: {p50: 5.1s, p95: 13s, leave_rate: 0.11}
```

Supply base pauses (250ms < p50 ≤ p95 < 1m) without latency, response
adjustments, trait effects or forced interruptions. Omit both leave rates
unless voluntary exits per free decision are known for neutral visitors
(engagement 0.5, attention 1, zero fatigue and frustration). Rates must
be fractions below 1. The command prints improved timing or departure
defaults based on validation errors. Merge suggested keys into the existing
`simulation.behavior` and validate. It sends no traffic and writes no files.
