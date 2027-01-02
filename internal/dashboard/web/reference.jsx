import { useState } from 'react'
import { Search } from 'lucide-react'
import { L, tr } from './common'

function Lookup({ groups, label }) {
  const [query, setQuery] = useState('')
  const term = query.trim().toLowerCase()
  const sections = Object.entries(groups).map(([heading, entries]) => {
    const rows = Object.entries(entries).map(([key, text]) =>
      [key === 'Summary fields' || key === 'Editable paths' ? tr(key) : key, text]
    ).filter(([key, text]) =>
      (tr(heading) + ' ' + key + ' ' + text + ' ' + tr(text)).toLowerCase().includes(term))
    if (!rows.length) return null
    return <section key={heading}>
      <h2>{tr(heading)}</h2>
      <dl className="mt-3 divide-y divide-slate-200 border-y border-slate-200">
        {rows.map(([key, text]) => <div className="grid gap-1 py-3 text-sm leading-6 xl:grid-cols-[minmax(0,1fr)_minmax(0,2fr)] xl:gap-5" key={key}>
          <dt className="font-mono font-medium text-teal-800">{key}</dt>
          <dd>{tr(text)}</dd>
        </div>)}
      </dl>
    </section>
  })
  return <>
    <label className="mt-5 flex items-center gap-3 rounded-lg border border-slate-300 px-3 text-sm focus-within:border-teal-600">
      <Search size={17} aria-hidden="true" />
      <input type="search" aria-label={label} placeholder={label} value={query} onChange={e => setQuery(e.target.value)}
        className="min-w-0 grow py-3 placeholder:text-slate-600" />
    </label>
    {sections.some(Boolean) ? sections : <p role="status"><L>No matches. Clear the filter to see all entries.</L></p>}
  </>
}

const yaml = {
  'Project keys': {
    base_url: 'Required HTTP or HTTPS URL. A path prefix is allowed. Omit credentials, query and fragment.',
    'database.path': 'Required Pebble directory. Relative paths start beside the main YAML file, including the starter’s ./.entropy.',
    'population.size': 'Required positive integer, including imported visitors.',
    'population.locale': 'String. An id prefix selects Indonesian names and cities. Otherwise defaults to English names and US cities.',
    'population.accounts': 'File path. Each row needs a distinct nonblank email and a nonempty password. Rows map to IDs starting at 1. Additional visitors use generated identities.',
    'population.personas': 'Ordered list of persona definitions. Without overrides, new visitors draw random traits.',
    'simulation.timezone': 'Location name, default UTC. Controls simulated dates, routine windows and daily limits.',
    'simulation.time_scale': 'Positive number, default 1. A value of 10 advances the clock by ten simulated seconds per wall second.',
    'simulation.behavior': 'Optional scenario defaults. Individual actions can override pause settings with think_time.',
    'simulation.events': 'Named world events. Match time.events.NAME to true for visitors reached during a shared occurrence. Overview shows active events and expected effects.',
    'simulation.periods': 'List of named windows for time.periods conditions. Overlapping windows with the same name combine.',
    features: 'Required nonempty mapping. Each feature name points to a YAML file or an inline object containing an actions mapping. Each mapping needs at least one named action.',
    datasets: 'Map dataset names to files. Datasets and accounts accept CSV with unique nonblank headings or JSON and YAML lists of records. CSV fields remain strings.',
    auth: 'Map register, login and refresh to individual unprotected requests as needed. No steps, parallel groups or repeat here.',
  },
  'simulation.behavior': {
    think_median: 'Base median from 250ms to 1m. Default 3s.',
    think_spread: 'Log standard deviation from 0 to 5. Default 0.7.',
    leave_odds: 'Nonnegative base departure odds. Default 0.05.',
    fatigue_half_life: 'Positive simulated duration. Default 15m.',
    frustration_half_life: 'Positive simulated duration. Default 5m.',
    learning_rate: 'Fraction of the category reward gap closed per action, 0 to 1. Default 0.3.',
    habit_rate: 'Fraction of remaining habit gained per visit, 0 to 1. Default 0.2.',
    habit_half_life: 'Positive simulated duration. Default 168h.',
    zipf_exponent: 'Popularity exponent for .preferred, 1.01 to 5. Default 1.15.',
  },
  'population.personas[]': {
    name: 'Nonempty string. Use distinct names for personas with routines.',
    share: 'Nonnegative fraction, default 0. Shares total at most 1. Remaining IDs retain generated traits.',
    traits: 'Map curiosity, engagement, patience, sociability, impulsiveness or consistency to values from 0 to 1.',
    awake: 'Two distinct integer hours from 0 to 23. Start inclusive, end exclusive. Overnight ranges work. Defaults draw wake from 6–9 and bedtime from 21–23.',
    churn: 'Baseline probability from 0 to 1 of permanently leaving after a visit. Zero disables churn. Frustration increases the odds, satisfaction and habit reduce them.',
    arrival_spread: 'Duration from 0 to 24h. Zero uses 1h for a population above one or a persona with routines, otherwise 10m.',
    return_interval: 'Duration from 0 to 24h. Zero derives the delay from engagement. Routine intervals take precedence.',
    return_action: 'Existing feature.action name. Sets the goal on return, tripling its eligible score.',
    routine: 'Ordered list of activity windows. The first active entry wins. Outside them the activity is free.',
    variation: 'Requires a routine when nonzero. Whole minutes from 0 to 1439. Shifts routine windows by a fixed random offset per visitor, in either direction.',
  },
  'Window fields for periods, events and routines': {
    name: 'Required identifier for the period, activity or event. Event names must be unique.',
    between: 'Required pair of distinct HH:MM strings, for example ["23:00", "01:00"]. Includes the start and excludes the end. Use 24:00 for an end at midnight.',
    days: 'Nonempty list chosen from mon, tue, wed, thu, fri, sat, sun. Defaults to every day. Overnight windows belong to the start day.',
    monthly: 'Event only. Day of the month from 1 to 31. Skips shorter months. Use without days, annual or dates.',
    dates: 'Event only. Inclusive [YYYY-MM-DD, YYYY-MM-DD] range of opening dates. Can combine with days.',
    annual: 'Event only. Optional MM-DD date in the scenario timezone, repeated each year. Replaces days. Overnight windows use the opening date.',
    duration: 'Event only. Optional [minimum, maximum] durations such as [20m, 1h]. Randomizes length and start within the window. Omit to use the full window.',
    ramp_up: 'Event only. Time to reach peak weight. Ramp and decay together must fit the shortest duration.',
    decay: 'Event only. Time to return to normal weight before expiry. Direct event modifiers scale with intensity. Compound rules use their own thresholds.',
    chance: 'Event only. Use 0 for manual triggering only. Shared probability per opening day from 0 to 1, default 1.',
    personas: 'Event only. Nonempty list of persona names. Omit for all visitors.',
    reach: 'Event only. Probability per eligible visitor from 0 to 1, default 1. Stable throughout the occurrence.',
    return_spread: 'Event only. Optional positive duration within the window. Each reached visitor has one opportunity to return earlier during this interval, subject to waking hours and routine.',
    expected_outcome: 'Event only. Optional prediction shown on Overview alongside configured effects.',
    availability: 'Routine only. Probability from 0 to 1, default 1. A missed start waits 5–15 simulated minutes. Zero also interrupts an open visit at an action boundary.',
    attention: 'Routine only. Number from 0 to 1, default 1. Reduces continuation odds and lengthens pauses at lower values. Zero prevents normal choice.',
    budget: 'Routine only. Nonnegative simulated duration since visit start. Zero or omitted means unlimited.',
    return_interval: 'Routine only. Positive duration up to 24h overrides the persona interval. Zero leaves the persona setting in effect.',
  },
  'features.NAME.actions.NAME': {
    weight: 'Finite nonnegative number, default 1. Zero disables the action.',
    category: 'Default general. Other choices are discovery, consumption, creation, social, transaction, management and destructive.',
    affinity: 'Map trait names to finite coefficients, including negative values. Overrides the category multiplier.',
    requires: 'Condition map. All tests must match. Missing inputs to the first request can also rule out the action.',
    'modifiers[].when': 'Condition map. Each matching modifier applies. Omission matches unconditionally.',
    'modifiers[].multiply': 'Finite nonnegative number. Specify it explicitly because omission gives zero.',
    repeatable: 'Boolean. False forbids immediate repeats, true skips the repeat penalty. Omission uses consistency and category.',
    'think_time.median': 'Override the scenario median on the parent action, 250ms to 1m.',
    'think_time.spread': 'Override log standard deviation, 0 to 5.',
    'think_time.from': 'Single numeric path such as $.duration in the final successful response. Missing, nonnumeric or nonpositive values add nothing. Unavailable for parallel endings.',
    'think_time.multiplier': 'Positive simulated seconds per unit. Required with from.',
    'think_time.cap': 'Positive limit up to 24h on the extra pause. Required with from.',
    cooldown: 'Minimum simulated duration after an attempt. Default 0. Examples include 30s, 5m and 1h30m.',
    once: 'Use day for one attempt per local simulated day or lifetime for one per visitor. Omit for neither. Failures count.',
    auth: 'Boolean, default false. True routes the selected action through authentication when required.',
    on_error: 'For a failure, rejection or slow result, wait adds a simulated minute and leave ends the visit. Omit for the usual frustration delay.',
    steps: 'Nonempty ordered list of requests or parallel groups. No nested steps. Keep selection, auth and error behavior on the parent and request fields and effects on the children.',
    parallel: 'Nonempty list of independent GET or HEAD requests. No repeat, idempotent writes or nested groups. Choose either steps or parallel on a parent.',
  },
  'Single requests and steps': {
    method: 'Required uppercase GET, HEAD, POST, PUT, PATCH, DELETE or OPTIONS.',
    path: 'Required string starting with one slash. May include a query and template substitutions.',
    headers: 'Map header names to string templates. Use environment references for secrets and keep secrets out of labels.',
    body: 'Optional value or nested template. A whole reference preserves the value type.',
    repeat: 'Positive integer on a single request or individual step. Omit for one execution.',
    idempotent: 'Boolean, default false. For writes only use true when the target honors Idempotency-Key. Time, environment, random choices, generators and datasets prevent stable replay.',
    outcomes: 'Map names to response rules. Accept an empty body or a JSON object up to 2 MiB. Without an explicit success rule, unmatched 2xx succeeds. Other unmatched responses are application_error. Multiple matches give invalid_response.',
  },
  'outcomes.NAME': {
    status: 'Exact integer HTTP code 100–599. Zero or omission leaves status unrestricted.',
    when: 'Optional condition map, including response paths such as $.code. Both status and when must pass. A matching name other than success is a business rejection.',
    'metrics.NAME.increment': 'Add a numeric constant. Use one operation per metric.',
    'metrics.NAME.add': 'Add a numeric response value, for example $.data.total. A missing or nonnumeric value invalidates staged effects and counters.',
  },
  'Effects on requests and outcomes': {
    capture: 'Map session.key or memory.key to a response path. Replaces the value. Use $.data[*].id to project a list.',
    'append.KEY.value': 'Required response path for one new list entry. KEY is a top-level destination such as session.cart.',
    'append.KEY.unique': 'Boolean, default false. True skips duplicates.',
    'append.KEY.limit': 'Nonnegative integer. Keep the newest entries. Zero or omitted means unlimited.',
    remove: 'Map a destination to a response path. Remove every equal item from the list.',
    clear: 'List of destinations to delete. Effects run in capture, append, remove, clear order. Success applies request effects first, then matched outcome effects.',
  },
  'Conditions and templates': {
    'any': 'Nonempty list of nonempty condition maps. At least one must pass. Other keys and operators combine with AND.',
    'exists, eq, ne': 'Check presence with a boolean, equality or inequality. Null counts as present. Missing paths fail comparisons including ne.',
    'lt, lte, gt, gte': 'Numeric comparisons. Write state paths without $ on the left. Use literal values or references on the right.',
    'contains, in': 'Test list membership or a substring. The in operator reverses the operands.',
    '$user, $traits': 'Stable identity fields include id, name, city, email and password. Imported fields override generated values except id. Use $traits.patience for a trait.',
    '$session, $memory': 'Visit and persistent visitor values. For lists use first, last, random, preferred or count. Whole references preserve types. Interpolation such as /items/${memory.id} inserts escaped path text.',
    '$time': 'Use now (RFC 3339), hour, minute, day, weekday, weekend, activity, events.NAME, intensity.NAME (0 to 1) or periods.NAME in the configured timezone.',
    '$dataset.NAME': 'Select a random row. Explicit selectors are first, last, random, preferred and count. Separate selections can return different rows.',
    '$env.NAME': 'Environment variable. Only load trusted files. Keep inline secrets out of exported YAML.',
    '.preferred': 'Request selector for ranked lists and datasets. Earlier entries are more popular. The visitor favors a stable subset by category, then ID or scalar value, falling back to position. Use random for uniform selection.',
    '$uuid(), $random.int(1, 3)': 'Generate a UUID or an integer with both endpoints included. Quote expressions containing commas inside inline YAML maps.',
    '$fake.name, $fake.city, $fake.email': 'Fresh values on each evaluation. Use generators and datasets in requests rather than conditions.',
  },
}

export function YAMLReference() {
  return <>
    <p><L>Use one YAML document per file. Unknown fields and duplicate keys fail validation. File paths resolve beside the main configuration.</L></p>
    <Lookup groups={yaml} label={tr('Filter YAML fields and descriptions')} />
    <h2><L>Minimal configuration</L></h2>
    <pre>{`base_url: http://127.0.0.1:18080
database: {path: ./.entropy}
population: {size: 1}
features:
  greeting:
    actions:
      read:
        method: GET
        path: /hello.json
        once: day`}</pre>
    <p><L>Feature, action, dataset, outcome and metric names start with an ASCII letter or underscore. Subsequent characters may include digits and hyphens. Run</L> <code>entropy validate --config entropy.yaml</code> <L>before starting traffic.</L></p>
    <h2><L>Authentication responses</L></h2>
    <p><L>Without valid credentials Entropy prefers refresh with a saved refresh token, then login for registered users or registration for new users. Handlers can return token or access_token, numeric expires_in in wall seconds, refresh_token or Set-Cookie. A 401 clears access credentials. A failed refresh clears the refresh token.</L></p>
    <p><L>Available bearer credentials and applicable cookies can accompany public actions too. Check the target before reusing a world. See</L> <a href="#docs/requests-and-memory"><L>Requests and memory</L></a> <L>and</L> <a href="#docs/action-probabilities"><L>Action probabilities</L></a>.</p>
  </>
}

const api = {
  'Dashboard and scheduling': {
    'GET /api/simulation': 'Returns state, world, path, configs, locked and any error. Available before selection. Pass the returned path as current on later requests to detect a change in another tab.',
    'GET /api/runs': 'List of runs for the selected configuration in this server process. Each has id, started_at, optional ended_at, state and timestamped events.',
    'GET /api/overview': 'World, open sessions, recent activity, requests, errors, mean_ms and active_visitors for the last minute. The lifetime object covers stored history.',
    'GET /api/events/stream': 'Server-sent overview snapshots, starting immediately. Shared snapshots can repeat or miss individual events. Reconnect after a configuration switch.',
    'GET /api/schedule': 'Requires minutes of 15, 60, 360 or 1440. Filter by persona and state, using labels from states. Pass offset for the next ten visitors. Returns status, past, future, overdue, matches, rows and next when available.',
  },
  'Reports and filters': {
    'GET /api/report': 'Requires minutes. Returns current, series, attempts, coverage, runtime, states, action_outcomes, heatmap, load and anomalies. Runtime memory and database sizes use MiB. RSS and peak RSS are optional. Check comparison_available before reading previous.',
    'GET /api/behavior': 'Requires minutes. Returns funnels, persona statistics, session paths and activity. Repeat step in goal order. Omit step to suggest up to three actions, or send an empty step to clear the goal. preview=1 returns only funnel. Use page=journeys, personas, patterns or funnels to narrow processing.',
    'minutes': 'Choose 1, 5, 15, 60 or 360 for report and behavior. Optional for events, errors and grouped summaries. The schedule uses its own ranges.',
    'persona, action, endpoint, outcome': 'Exact filters for reports, behavior, events, errors and grouped summaries. Use the full action name and method plus endpoint template, for example GET /products. URL-encode values. A parallel panel must match both endpoint and outcome.',
    'end, since, bucket': 'Report only. RFC 3339 end must fall within the past six hours. Lower bound since must be at or before end. Select an interval with bucket 0–29.',
    'feature, status, failed': 'Report only. Match a feature name, an exact status such as 404 or a class such as 4xx. Use failed=1 for failed attempts.',
    'weekday, hour': 'Report only. Filter by WIB wall time, weekday 0–6 starting Sunday and hour 0–23.',
  },
  'Visitors and diagnostics': {
    'GET /api/users': 'Visitor list including dormant visitors. With explore=1, search by exact visitor ID, filter by persona or state (Active, Idle, Restricted, Churned, Disabled) and sort by Activity, Failures or Sessions.',
    'GET /api/users/{id}': 'One visitor object with state, due time, generation, restrictions and available decision details. Replace {id} with a numeric visitor ID.',
    'GET /api/users/{id}/events': 'Lifetime decisions for one visitor, newest first. With explore=1, pass a positive session number for one journey.',
    'GET /api/sessions': 'Retained visits, newest starts first. With explore=1, search by visitor ID and filter state by Active, Completed, Interrupted, Failed, Short (under a minute) or Long (at least five minutes).',
    'GET /api/events': 'Recent decisions, newest first. With explore=1, search across visitor ID, action, method, endpoint, status and outcome. Adding minutes includes bins.',
    'GET /api/errors': 'Failed attempts excluding named business rejections. A failure may occur before the target receives the request.',
    'GET /api/blocked': 'Current user_id and action pairs requiring review. Includes disabled visitors.',
    'GET /api/health': 'One-row list with active, inactive, churned, restricted, blocked, overdue, oldest_delay, p99_lag_ms and max_lag_ms. Dispatch lag covers the last 60 seconds.',
    'limit, offset': 'List and summary routes default to 50 rows and offset 0. Accepts limit 1–100 and offset 0–2147483647. Schedule, runs, single objects and streams have separate behavior.',
    'explore=1': 'On users, sessions, events and visitor history, returns a rows array and a more flag. Use search, state, sort and session only on the routes listed above.',
  },
  'Grouped summaries': {
    'GET /api/features': 'Request attempts grouped by the first part of the action name.',
    'GET /api/actions': 'Logical executions grouped by qualified action name. A sequence contributes its completion and action duration. Intermediate steps can contribute counters.',
    'GET /api/endpoints': 'Individual attempts grouped by HTTP method and endpoint template without the query.',
    'GET /api/metrics': 'Time buckets in WIB, newest first. grain accepts minute (default), hour or day. Bucket width does not extend six-hour retention.',
    'Summary fields': 'Each row includes label, executions, users, sessions, success_rate, rejection_rate, p50_ms, p95_ms, p99_ms and counters. Frequency is executions per participating visitor. Participation is the fraction of matching sessions containing the group.',
  },
  'Configuration editor': {
    'GET /api/config': 'Reads the selected main file. Returns version, yaml, config and warnings. The response can contain secrets.',
    'POST /api/config/validate': 'Validates a proposed JSON edit without saving. Send the version from GET and a changes array of path and value pairs. The response previews the edited document.',
    'PUT /api/config': 'Same body as validation. Validates and saves, backing up the previous file with a .bak suffix. Reload settings with Restart or Stop and Start.',
    'Editable paths': 'base_url, simulation.time_scale, simulation.timezone, population.size, population.locale and population.personas. Under features.NAME.actions, add a new inline action object or edit method, path, weight, cooldown, once or auth on an existing inline action.',
  },
  'Simulation controls': {
    'POST /api/simulation/select': 'While stopped and unlocked, set path to a file from configs. Selection applies across tabs.',
    'POST /api/simulation/create': 'When stopped, unlocked and no files are available, write and select a new starter entropy.yaml.',
    'POST /api/simulation/start': 'Load saved settings and start traffic from stopped state.',
    'POST /api/simulation/pause': 'Drain a running simulation and freeze its clock.',
    'POST /api/simulation/resume': 'Continue a paused simulation with the same settings. Traffic can resume immediately.',
    'POST /api/simulation/restart': 'Reload saved settings and start traffic in the same world. Keeps stored visitors and history.',
    'POST /api/simulation/stop': 'Drain workers and stop traffic. The dashboard remains open and holds the world lock.',
    'POST /api/simulation/speed': 'Requires running state and current. Set scale to 1, 5, 10, 30, 60 or 120. Higher speeds can increase load.',
    'POST /api/simulation/trigger-event': 'While running, pass current and a configured event name as name. Optional duration such as 30m overrides the default maximum. Bypasses the schedule and can increase traffic immediately.',
    'POST /api/simulation/pause-event': 'While running, pass current, name and start from world.events. Suspend effects and early visits until resumed or stopped.',
    'POST /api/simulation/resume-event': 'While running, pass current, name and start for a paused event. Its start and end shift by the time paused. Use the new start for subsequent controls.',
    'POST /api/simulation/end-event': 'While running, pass current, name and the active or paused occurrence start timestamp from world.events. Ends this occurrence and cancels future early arrivals due to it.',
    'POST /api/simulation/skip': 'Requires running state and current. Advance to the next deadline and continue sending traffic.',
    'POST /api/simulation/reset': 'Permanently erases this local world, including shared history and credentials. Requires current and confirm=true. Creates a paused population. Target writes remain and could be duplicated.',
  },
  'Response errors': {
    '400 / 404': 'Check pagination, windows, grain or editor JSON for 400. A malformed or missing visitor ID on the detail route gives 404.',
    '409': 'Missing selection, stale current path, changed editor version or invalid control transition. Reread simulation state and preserve draft edits before reloading.',
    '422 / 503': '422 indicates an editor operation failed. Inspect the returned message. A failed dashboard snapshot returns 503.',
  },
}

export function APIReference() {
  return <>
    <p><L>Use the dashboard’s local origin. There is no login. Keep the server private because clients can read secrets, edit files and start traffic.</L></p>
    <pre>{`dashboard=http://127.0.0.1:8080
curl "$dashboard/api/simulation"
curl "$dashboard/api/report?minutes=5"
curl "$dashboard/api/users/1/events?limit=10"
curl -N "$dashboard/api/events/stream"`}</pre>
    <p><L>The last request stays open until interrupted. Send filters and simulation controls as URL query parameters. Successful controls return the updated simulation object. Only the editor takes a JSON body.</L></p>
    <Lookup groups={api} label={tr('Filter API routes and parameters')} />
    <h2><L>Preview an edit</L></h2>
    <p><L>Replace the version placeholder with the value from GET /api/config. Send this JSON to POST /api/config/validate. Use string arrays for paths. The server rejects unknown request fields and limits the body to 4 MiB.</L></p>
    <pre>{JSON.stringify({ version: 'CURRENT_VERSION', changes: [{ path: ['simulation', 'time_scale'], value: 10 }] }, null, 2)}</pre>
    <p><L>Read the returned YAML and warnings before saving.</L> <a href="#docs/edit-configuration"><L>Review the editor workflow</L></a> <L>or check the</L> <a href="#docs/yaml-reference"><L>YAML reference</L></a>.</p>
  </>
}

export function CLIReference() {
  return <>
    <p><L>Run</L> <code>entropy</code> <L>to open the dashboard server. It looks for entropy.yaml and waits for Start. Use</L> <code>entropy COMMAND --help</code> <L>to inspect available flags.</L></p>
    <h2><L>Prepare a configuration</L></h2>
    <pre>{`entropy init --config hello.yaml
entropy validate --config hello.yaml
entropy dry-run --config hello.yaml`}</pre>
    <p><L>All commands accept</L> <code>--config</code><L>, defaulting to entropy.yaml. Init creates a starter without overwriting an existing file. Validate checks YAML and data files. Dry-run previews weights and inputs for a fresh visitor. Neither check opens a world or sends traffic.</L></p>
    <h2><L>Calibrate optional defaults offline</L></h2>
    <pre>entropy calibrate --config hello.yaml --stats ../stats.yaml</pre>
    <pre>{`training: {p50: 5s, p95: 12s, leave_rate: 0.1}
validation: {p50: 5.1s, p95: 13s, leave_rate: 0.11}`}</pre>
    <p><L>Use anonymized summaries from separate training and validation periods. Measure pauses after responses with impulsiveness 0.5 and attention 1. Exclude latency, action overrides, added delays and truncated pauses. Use</L> <code>250ms &lt; p50 ≤ p95 &lt; 1m</code>.</p>
    <p><L>Omit</L> <code>leave_rate</code> <L>in both periods unless you know the fraction of eligible decisions that ended in voluntary exits with engagement 0.5, attention 1 and zero fatigue and frustration. Use a value from 0 up to but excluding 1.</L></p>
    <p><L>Entropy checks the fitted pause quantiles and departure probability separately against the validation period. Lower errors are better. Merge only the suggested keys into the existing</L> <a href="#docs/configure-visitor-behavior"><code>simulation.behavior</code></a> <L>section. The command sends no traffic and changes no files.</L></p>
    <h2><L>Run a world</L></h2>
    <pre>entropy run --config hello.yaml --world demo --ephemeral</pre>
    <p><L>The default world name is default. The optional</L> <code>--ephemeral</code> <L>flag removes the temporary world when the server exits. A positive</L> <code>--duration</code> <L>such as 5m starts traffic immediately and limits the entire process in wall time, including pauses.</L></p>
    <h2><L>Recover stored state</L></h2>
    <p><L>Close the dashboard server before maintenance. Both commands require the intended</L> <code>--world</code><L>. Confirm which database the configuration points to.</L></p>
    <ul>
      <li><code>entropy unblock</code> <L>also needs a visitor ID via</L> <code>--user</code> <L>and a qualified name via</L> <code>--action</code><L>.</L> <a href="#docs/recover-interrupted-writes"><L>Check the target for duplicate writes</L></a> <L>first.</L></li>
      <li><code>entropy reconcile</code> <L>clears local API state, learned rewards, satisfaction, habit and churn after an actual backend reset. Keep a backup before using it.</L></li>
    </ul>
  </>
}
