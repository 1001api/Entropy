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

## World events

Use an event when a shared condition can change demand. Add this list to
`simulation` and substitute persona names from your scenario.

```yaml
events:
  - name: heavy_rain
    days: [mon, tue, wed, thu, fri]
    between: ["16:30", "18:00"]
    chance: 0.3
    personas: [office_commuters, students]
    reach: 0.6
    return_spread: 20m
    expected_outcome: Riders may check in earlier and check service status more often.
```

Add a modifier to the relevant action.

```yaml
modifiers:
  - {when: {time.events.heavy_rain: {eq: true}}, multiply: 3}
```

Use a unique name and two distinct local HH:MM times. Windows include the
start and exclude the end. Overnight windows belong to the opening day.
Omit days for daily events. For a yearly event, use `annual: "06-22"`
instead of days. The date uses MM-DD in the scenario timezone. February
29 applies only in leap years. Use `monthly: 25` for a day of the month
(1–31). Months without that day are skipped. Use `dates: ["2027-02-08",
"2027-03-09"]` to limit opening dates to an inclusive range, optionally
with `days`. Neither `annual` nor `monthly` combines with other calendar rules.
Use `between: ["00:00", "24:00"]` for
a full day. The world draws once per opening date. Chance
and reach each default to 1 and accept 0 through 1. Omit personas for all
visitors. Each targeted visitor has a stable chance of being reached for
that occurrence. Only reached visitors see the flag as true, and only
during the window. Overlapping modifiers multiply relative weights.

Optional return_spread gives each reached visitor one possible earlier
visit during the opening interval. Use a positive duration within the
window. Sleep, availability, ongoing visits, churn and server retry limits
still apply. Missed opportunities expire. Short spreads can concentrate
traffic. There is no request-rate cap.

For a random start and length, add `duration: [30m, 1h]`. The engine
chooses a duration and then a start that fits inside the window. Both are
stable for the world, event name and opening date. Without duration, the
event occupies the entire window. The response spread must fit the minimum
duration.

Use `ramp_up: 5m` and `decay: 10m` to gradually change action selection.
Together they must fit the shortest occurrence. A direct positive event
modifier of 3× applies 2× at half intensity. For compound rules, use
`time.intensity.heavy_rain` with thresholds such as `{gte: 0.7}`. It is
zero outside the event or for unreached visitors. Compound rules apply
their full multiplier when matched. The curve affects selection weights,
while return_spread controls check-in timing independently.

While running, open **Monitor → World events** and choose **Trigger**.
The control bypasses chance and the calendar. Set `chance: 0` for a
manual-only event. The default manual duration is the maximum configured
length or the full window. Overrides must fit the spread and ramps and
cannot exceed 24 simulated hours. A manual event replaces any same-name
opening while active. Different events can overlap. **Pause** on an event suspends its effects,
early visits and same-name openings while the world continues. **Resume**
keeps its audience, progress and remaining time. Restart restores manual
and paused occurrences by name in the same world.
**Stop** stops a manual or scheduled occurrence and restores future
visits displaced by it, taking other events into account. Existing sessions
continue. Each change drains workers and rebuilds the schedule, which can
briefly interrupt traffic. Only trigger events on authorized targets.

Overview shows current events and configured effects. Optional nonblank
expected_outcome describes your prediction. Check actual traffic separately.
Dry-run uses a sample visitor and seed at the current time. A saved world
can have a different occurrence and audience.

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
