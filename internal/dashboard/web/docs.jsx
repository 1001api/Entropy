import { YAMLReference, APIReference, CLIReference } from './reference'
import { Fatigue, Timing, Latency, Population, Conversion } from './calculators'
import { useEffect, useRef, useState } from 'react'
import { ArrowLeft, ArrowRight, BookOpen, RotateCcw, Search } from 'lucide-react'
import { L, Summary, title, tr, number } from './common'

function Draw() {
  const [scale, setScale] = useState(1)
  const read = 0.3 * scale
  const stay = 1 / 1.05
  const chances = [stay * read / (read + 0.1), stay * 0.1 / (read + 0.1), 1 - stay]
  const colors = ['bg-teal-600', 'bg-blue-700', 'bg-slate-300']
  return (
    <figure className="my-6 rounded-xl bg-slate-50 p-4 sm:p-6">
      <figcaption className="flex items-center justify-between gap-2">
        <label htmlFor="weight-scale" className="font-semibold text-slate-950"><L>Read weight</L></label>
        <button className="flex cursor-pointer items-center gap-1.5 text-sm text-teal-800 hover:underline" onClick={() => setScale(1)}>
          <RotateCcw size={15} aria-hidden="true" /> <L>Use 1×</L>
        </button>
      </figcaption>
      <div className="my-4 flex items-center gap-4">
        <input className="h-7 min-w-0 grow cursor-pointer accent-teal-700" id="weight-scale" type="range" min="0" max="10" step="0.1"
          value={scale} aria-valuetext={scale + ' ' + tr('times')} onChange={e => setScale(e.target.valueAsNumber)} />
        <output htmlFor="weight-scale" className="w-14 text-right font-semibold text-teal-800">{number(+scale.toFixed(1))}×</output>
      </div>
      <div className="flex h-5 overflow-hidden rounded" aria-hidden="true">
        {chances.map((s, i) => <span key={i} className={colors[i]} style={{ width: (100 * s) + '%' }} />)}
      </div>
      <dl aria-live="polite" className="mt-4 grid grid-cols-3 gap-2">
        {['Read', 'Search', 'Leave'].map((name, i) => (
          <div key={name}>
            <dt className="flex items-center gap-2 text-sm"><span className={'size-2.5 rounded-sm ' + colors[i]} />{tr(name)}</dt>
            <dd className="text-xl font-semibold text-slate-950 sm:text-2xl">{number(+(100 * chances[i]).toFixed(1))}%</dd>
          </div>
        ))}
      </dl>
    </figure>
  )
}

const topics = {
  'Math of Entropy': {
    'Action probabilities': <>
      <p><L>Visitors first decide whether to stay. Those who stay choose among eligible actions. Adjust Read to see how it competes with Search.</L></p>
      <Draw />
      <p><L>At 1×, Read wins three out of four action draws. The chance of leaving stays at 4.8% as Read changes because Search remains available.</L></p>
      <h2><L>From scores to probabilities</L></h2>
      <p><L>With leave odds L, the chance of staying is 1 / (1 + L). Multiply this by the action’s share of the total positive score. If every score is zero, the visitor leaves.</L></p>
      <blockquote><L>P(Read) = 1 / 1.05 × 0.30 / 0.40 ≈ 71.4%</L></blockquote>
      <h2><L>How Entropy scores an action</L></h2>
      <p><L>Blocks, once limits, cooldowns, forbidden repeats, unmet conditions and missing inputs can remove an action. For eligible actions Entropy calculates a relative score.</L></p>
      <blockquote>S<sub>i</sub><L> = weight × max(0, affinity) × auth × history × modifiers × goal × exp(Q) ÷ (1 + fatigue)</L></blockquote>
      <ul>
        <li><b><L>Affinity</L></b><L> defaults to 0.5 plus the category trait. Discovery uses curiosity, creation uses patience, social uses sociability, management uses consistency, transaction and destructive use impulsiveness, and general and consumption use engagement. Custom affinity replaces this with 1 + Σ coefficient × (trait − 0.5).</L></li>
        <li><b><L>Auth</L></b><L> is 0.75 for an unregistered visitor considering an authenticated action, otherwise 1.</L></li>
        <li><b><L>History</L></b><L> gives a new action 1 + curiosity. For immediate repeats with repeatable unspecified, multiply 0.5 + consistency by 0.9 for consumption, 0.05 for destructive or 0.5 otherwise. Other eligible cases use 1.</L></li>
        <li><b><L>Modifiers</L></b><L> multiply together when their conditions match. A matching </L><b><L>goal</L></b><L> triples the score.</L></li>
      </ul>
      <h2><L>How visitors learn</L></h2>
      <p><L>Each action category starts with an expected reward Q of zero. By default, each completed action moves Q 30% toward +1 for success or −1 for failure, including a scenario rejection. A sequence or parallel page counts once. Authentication requests do not count.</L></p>
      <blockquote><L>New Q = Q + 0.3 × (outcome reward − Q)</L></blockquote>
      <p><L>The first failure gives Q = −0.3. Every action in that category now carries about 0.741 times its previous weight, all else equal. If all options share a category, their relative chances stay the same. Learning persists between visits. Inspect the multipliers in </L><a href="#users"><L>People</L></a>.</p>
      <h2><L>Why visitors leave</L></h2>
      <blockquote><L>L = (0.05 + frustration + fatigue) × (1.5 − engagement) ÷ attention</L></blockquote>
      <p><L>The example uses previously seen general actions with base weights 0.30 and 0.10, neutral multipliers and no learned rewards, engagement 0.5, attention 1 and zero fatigue and frustration. Omitted attention acts as 1. Zero attention interrupts ordinary choice before division.</L></p>
      <p><L>Open </L><a href="#users"><L>People</L></a><L> and select a visitor to see </L><b><L>Action probabilities</L></b><L>. This snapshot describes a free choice before authentication. Sleep, a visit starting, routine limits, pending authentication or an ongoing sequence can determine the next step without a draw.</L></p>
    </>,
    'Feedback across a visit': <>
      <p><L>Completing a logical action adds 0.03 fatigue. Frustration grows with response time, even on success. For patience 0.5 the slow threshold is 3.5 seconds.</L></p>
      <blockquote><L>Slow threshold = (1 + 5 × patience) seconds</L></blockquote>
      <blockquote><L>Frustration added = 0.2 × ln(1 + response time / slow threshold)</L></blockquote>
      <p><L>A failed action also adds 0.6 − 0.4 × patience. At patience 0.5, an immediate failure adds 0.4 frustration. A 3.5-second success adds about 0.139.</L></p>
      <p><L>With the default half-lives, frustration halves every 5 simulated minutes and fatigue halves every 15. This continues between visits. Waking preserves the remaining values.</L></p>
      <Fatigue />
      <h2><L>Time before the next choice</L></h2>
      <blockquote><L>Base delay = 3 × exp(0.7Z) × (1.5 − impulsiveness) × (2 − attention) seconds</L></blockquote>
      <p><L>Z is a standard normal draw. Omitted attention uses 1. The base delay is bounded between 0.25 and 60 seconds. Use </L><code><L>simulation.behavior</L></code><L> to change the defaults shown here. An action can override its base delay and add a capped pause from a successful response with </L><code><L>think_time</L></code><L>. Metrics alone have no timing effects. A slow or failed action adds 10 seconds times the updated frustration. Error policies can add more time or end the visit.</L></p>
      <p><L>A successful step continuing a sequence skips this update. Inspect fatigue and frustration in </L><a href="#users"><L>People</L></a>.</p>
    </>,
    'Time and scheduling': <>
      <p><L>At 10×, a simulated half hour takes three minutes on the wall clock before worker lag. HTTP latency, token expiry and Retry-After still use wall time.</L></p>
      <blockquote><L>Wall delay = simulated delay ÷ speed</L></blockquote>
      <h2><L>First arrival</L></h2>
      <p><L>By default Entropy spreads first visits uniformly over one simulated hour for multiple visitors or a persona with a routine. A lone visitor without a routine gets up to ten simulated minutes. Sleeping visitors wait for waking hours.</L></p>
      <h2><L>Return visits</L></h2>
      <blockquote><L>Default scale = (5 − 4 × engagement) ÷ (1 + habit) hours</L></blockquote>
      <p><L>A routine interval overrides a persona interval, which overrides the default. Explicit intervals get uniform jitter between 50% and 150%. Default proposals use Weibull shape 0.8. They are twice as likely to be accepted midway through waking hours as at the edges. Returns delayed by sleep spread over the first quarter of waking hours plus up to ten minutes.</L></p>
      <Timing />
      <p><L>Event changes in the public demo affect everyone.</L></p>
      <p><L>Open </L><a href="#world"><L>World events</L></a><L> to see scheduled and manual events. While running, set a simulated duration and choose Trigger to start an event now. Pause suspends this event while the simulation continues. Resume preserves its audience and remaining time. Stop cancels pending early visits from that occurrence. Existing sessions continue. An event can increase traffic immediately.</L></p>
      <p><L>Check the next deadline on </L><a href="#overview"><L>Overview</L></a><L>. A due time is the earliest dispatch time. Compare lag with request duration in </L><a href="#events"><L>Events</L></a>.</p>
    </>,
    'Population and randomness': <>
      <p><L>Persona shares divide the population by visitor ID. Entropy walks the configured personas in order and chooses the first one that satisfies this condition.</L></p>
      <blockquote><L>Visitor ID ≤ cumulative share × population size</L></blockquote>
      <p><L>For 10 visitors and shares of 25% and 75%, the first cutoff is 2.5. IDs 1 and 2 get the first persona. IDs 3 through 10 get the second. Small populations can miss a low-share persona entirely.</L></p>
      <Population />
      <p><L>Habit shortens the wait and by default halves every seven simulated days. Explicit intervals retain their 50–150% range before sleep and routine adjustments. With persona churn enabled, a visitor can permanently leave. Churned visitors have no deadline, even after restarting.</L></p>
      <h2><L>What the seed controls</L></h2>
      <p><L>Entropy combines the seed and visitor ID with bitwise XOR. Default wake hours are drawn from 6 through 9 and bed hours from 21 through 23. Default traits are independent Beta(2, 2) draws between 0 and 1. Values near 0.5 are more common than extremes. Persona settings override hours and set exact trait values.</L></p>
      <p><L>Existing visitors retain their traits. Compare new visitors in </L><a href="#users"><L>People</L></a><L>. The seed alone cannot reproduce response times, backend state or generated passwords.</L></p>
    </>,
    'Counting and conversion': <>
      <p><L>In </L><a href="#funnels"><L>Conversion funnels</L></a><L>, a session earns a step when the action succeeds after all previous steps. Other actions can occur in between. Each session counts at most once per stage.</L></p>
      <blockquote><L>Step conversion = sessions reaching this step ÷ sessions reaching the previous step</L></blockquote>
      <p><L>Of five sessions that viewed a product, three added it to a cart and two checked out. Cart conversion is 3/5 = 60%. Checkout from cart is 2/3 ≈ 66.7%. Overall completion from view is 2/5 = 40%. A zero denominator leaves a rate undefined.</L></p>
      <Conversion />
      <h2><L>Why a path looks incomplete</L></h2>
      <p><L>A repeated funnel step needs a second successful execution. Check for unfinished sessions and steps outside the selected window before assuming a visitor abandoned the path.</L></p>
      <p><L>In </L><a href="#journeys"><L>Visitor journeys</L></a><L>, divide an edge count by all observed next steps from its source at that position before inspector filters. The diagram samples up to 5,000 matching sessions and shows the first five steps. Funnels use all matching sessions.</L></p>
    </>,
    'Rates, percentiles and anomalies': <>
      <p><L>For a window of 60 seconds and 120 attempts, the average is 2 requests per second. Named business rejections count separately from errors.</L></p>
      <blockquote><L>Success rate = (attempts − errors − rejections) ÷ attempts</L></blockquote>
      <p><L>With 120 attempts, six errors and three rejections, 111 succeeded (92.5%). An empty sample has no measured rate or percentile.</L></p>
      <h2><L>Find P95</L></h2>
      <blockquote><L>Rank = ceil(0.95 × number of attempts)</L></blockquote>
      <p><L>Sort durations from fastest to slowest and count from one. With 20 attempts, take the 19th value. With 40, 60 and 220 ms, take the third value, 220 ms. Use 0.50 or 0.99 for P50 or P99.</L></p>
      <h2><L>Detect a latency spike</L></h2>
      <blockquote><L>Threshold = max(2 × median P95, median P95 + 100 ms)</L></blockquote>
      <p><L>Use all positive interval P95 values, including the candidate. At least four are required. For 60, 80, 100 and 220 ms, the median is (80 + 100) ÷ 2 = 90 ms. The threshold is max(180, 190) = 190 ms.</L></p>
      <p><L>The 220 ms interval appears in </L><a href="#anomalies"><L>Anomalies</L></a><L> if it has at least three attempts. Remove the 60 ms attempt from the three-request example and P95 stays at 220 ms, but the alert disappears.</L></p>
      <Latency />
    </>,
  },
  Reference: {
    'YAML reference': <YAMLReference />,
    'API reference': <APIReference />,
    'CLI reference': <CLIReference />,
  },
  'Get started': {
    'Your first request': <>
      <p><L>Use a disposable target. Entropy sends real HTTP requests directly to the configured API, including writes, without a request-rate cap.</L></p>
      <h2><L>Serve a local response</L></h2>
      <p><L>In a terminal with Python 3, serve a single JSON file. Leave this process running.</L></p>
      <pre>{`target=$(mktemp -d)
printf '%s\\n' '{"data":{"message":"hello"}}' > "$target/hello.json"
python3 -m http.server 18080 --bind 127.0.0.1 --directory "$target"`}</pre>
      <h2><L>Run the starter</L></h2>
      <p><L>Use Create configuration if no files exist. Otherwise use a starter created with </L><code><L>entropy init</L></code><L> in a fresh directory. In </L><a href="#configuration"><L>Configuration</L></a><L>, verify the target is http://127.0.0.1:18080, the population is one and the action reads /hello.json. Choose a timezone where it is daytime and save.</L></p>
      <p><L>Choose Start. In </L><a href="#users"><L>People</L></a><L>, inspect visitor 1 for greeting.read with status 200. Check the terminal for the GET. At 10×, the initial daytime spread is up to one wall minute. The visitor may leave early and can only attempt the read once per simulated day.</L></p>
      <p><L>Choose Stop, then press Ctrl+C in the Python terminal. If nothing happened, check </L><a href="#docs/no-traffic"><L>No traffic</L></a>.</p>
    </>,
    'How Entropy works': <>
      <p><L>A world stores visitors across runs. A persona sets shared traits and routines. Each visitor has an identity, memory, a schedule and a history.</L></p>
      <h2><L>One visit</L></h2>
      <p><L>A visitor wakes, chooses an eligible action, receives a response and eventually leaves. A decision can also produce a wait without sending a request. Entropy calls APIs directly and does not run frontend JavaScript.</L></p>
      <p><L>An action can contain independent parallel requests or ordered steps that use earlier results. Session data lasts for the visit. Memory can carry a captured value into a later visit. See </L><a href="#docs/action-probabilities"><L>how choices work</L></a>.</p>
    </>,
    'Control a run': <>
      <p><L>Check the selected target before Start. Closing a browser tab leaves the simulation running.</L></p>
      <ul>
        <li><b><L>Pause</L></b><L> drains active work and freezes simulated time. Resume continues with the same settings.</L></li>
        <li><b><L>Skip to next decision</L></b><L> advances the clock and can send traffic immediately. Higher speed can increase load.</L></li>
        <li><b><L>Restart</L></b><L> reloads saved settings and preserves the world. Stop drains workers and lets you switch files.</L></li>
      </ul>
      <h2><L>Before a reset</L></h2>
      <p><L>Reset permanently erases the selected local world, including history and credentials for every configuration sharing it. The target keeps previous writes. The new population starts paused. </L><a href="#docs/shared-history-and-credentials"><L>Check what is shared</L></a><L> before resuming.</L></p>
    </>,
  },
  'Build a scenario': {
    'Edit configuration': <>
      <p><L>Open </L><a href="#configuration"><L>Configuration</L></a><L> to edit the target, population, locale, timezone, speed, personas and basic inline actions. Edit separate feature files directly. See the </L><a href="#docs/yaml-reference"><L>YAML reference</L></a><L> for all fields.</L></p>
      <h2><L>Review and apply</L></h2>
      <p><L>Validate the draft and compare the proposed YAML with the saved file. Saving validates again and keeps the previous file with a .bak suffix. If another editor changed it, copy your edits before reloading. Reload discards the draft.</L></p>
      <p><L>Choose Restart or Stop then Start to apply changes. Existing visitors keep their identities and traits. Use a separate world for a new target to avoid sending stored credentials to it.</L></p>
    </>,
    'Configure visitor behavior': <>
      <p><L>Edit the scenario YAML directly. Under </L><code><L>simulation.behavior</L></code><L>, set only the defaults you want to change. This example doubles the median pause and halves the learning rate.</L></p>
      <pre>{`simulation:
  behavior:
    think_median: 6s
    learning_rate: 0.15`}</pre>
      <p><L>Find the full set of defaults in the </L><a href="#docs/yaml-reference"><L>YAML reference</L></a><L>. The worked examples in Math of Entropy use the built-in values.</L></p>
      <h2><L>Use a response to set a pause</L></h2>
      <pre>{`inspect:
  method: GET
  path: /preview
  think_time:
    median: 2s
    spread: 0
    from: $.data.duration_seconds
    multiplier: 0.8
    cap: 10m`}</pre>
      <p><L>For a visitor with impulsiveness 0.5 and attention 1, the base pause is 2 seconds. A fast successful response with </L><code><L>data.duration_seconds</L></code><L> equal to 100 adds 80 simulated seconds. At 10× speed, the total pause takes 8.2 wall seconds before scheduling lag, assuming enough visit budget and no Retry-After.</L></p>
      <p><L>Use either base override independently. Supply </L><code><L>from</L></code>, <code><L>multiplier</L></code><L> and </L><code><L>cap</L></code><L> together for extra time. Only the extra pause is capped. A missing, nonnumeric or nonpositive value adds nothing. A sequence uses the final response. A parallel group only supports base overrides.</L></p>
      <h2><L>Update existing scenarios</L></h2>
      <p><L>Metrics only count observations. To preserve the former delay for a </L><code><L>words</L></code><L> metric, add the following to the parent action, adjusting the path to match your response.</L></p>
      <pre>think_time: {'{from: $.words, multiplier: 0.192, cap: 30m}'}</pre>
      <p><L>Validate your YAML and restart to apply changes. If you have observations from two periods, see </L><a href="#docs/cli-reference"><L>offline calibration</L></a><L> for fitting base pauses and departure odds.</L></p>
    </>,
    'Requests and memory': <>
      <p><L>Use a single method and path for one API call. Group independent reads with </L><code><L>parallel</L></code><L>. Use </L><code><L>steps</L></code><L> when a request needs an earlier response, and </L><code><L>repeat</L></code><L> for a fixed number of executions.</L></p>
      <h2><L>Capture a response</L></h2>
      <p><L>This action from the starter saves the message from a successful JSON response for later visits.</L></p>
      <pre>{`read:
  method: GET
  path: /hello.json
  once: day
  weight: 100
  capture:
    memory.message: $.data.message`}</pre>
      <p><L>With the </L><a href="#docs/your-first-request"><L>local example</L></a><L>, the stored value is hello. Use </L><code><L>$memory.message</L></code><L> as a whole reference to preserve its type. Use session instead of memory for a value that should expire when the visitor leaves.</L></p>
    </>,
  },
  'Investigate a run': {
    'Read Overview and Live activity': <>
      <p><L>On </L><a href="#overview"><L>Overview</L></a><L>, Total activity counts lifetime decisions. All traffic counts attempts in the latest second across the world. Performance averages attempts over the selected window.</L></p>
      <h2><L>Compare the same window</L></h2>
      <p><L>Overview has its own range. Other analytics pages share filters and saved views. Clear filters before comparing totals. Recent requests cover up to six wall hours. A day bucket still contains only retained requests.</L></p>
      <p><L>Pausing </L><a href="#live"><L>Live activity</L></a><L> freezes the feed and lets traffic continue. The feed shows the latest 100 decisions. Slow means at least one second.</L></p>
    </>,
    'Trace a visitor': <>
      <p><L>Search </L><a href="#users"><L>People</L></a><L> by exact ID. Select a visitor to inspect their routine, next deadline, action probabilities and history grouped by session.</L></p>
      <h2><L>Separate waiting from execution</L></h2>
      <p><L>In </L><a href="#events"><L>Events</L></a><L>, open a decision to compare worker lateness (lag) with HTTP duration. Expand parallel groups to find a slow panel. Check </L><a href="#health"><L>Worker health</L></a><L> if lag keeps increasing.</L></p>
      <p><L>Closed visits expire from </L><a href="#sessions"><L>Sessions</L></a><L> after six hours. Older visits can still appear in the visitor’s life history.</L></p>
    </>,
    'Counting units': <>
      <p><L>An event records a visitor decision. An HTTP attempt records one request to the target. One action can create several attempts, while wake and leave decisions create events without requests.</L></p>
      <table>
        <thead><tr><th><L>Decision</L></th><th><L>Events</L></th><th><L>HTTP attempts</L></th></tr></thead>
        <tbody>
          <tr><td><L>Wake</L></td><td>1</td><td>0</td></tr>
          <tr><td><L>Open report with three panels</L></td><td>1</td><td>3</td></tr>
          <tr><td><L>Leave</L></td><td>1</td><td>0</td></tr>
        </tbody>
      </table>
      <p><L>Clear action filters before comparing totals.</L></p>
    </>,
  },
  'Troubleshooting': {
    'No traffic': <>
      <p><L>Confirm the selected target and run status, then check the decision schedule on </L><a href="#overview"><L>Overview</L></a>.</p>
      <ul>
        <li><b><L>Quiet</L></b><L> means visitors have future deadlines. Check waking hours and the next due time. Skipping ahead can send traffic immediately.</L></li>
        <li><b><L>Active</L></b><L> can include wake, wait and leave decisions. Repeated waits suggest low availability or zero attention.</L></li>
        <li><b><L>Delayed</L></b><L> means a deadline is at least one second late. </L><b><L>Stalled</L></b><L> means at least 30 seconds late with no completion for 30 seconds. Check </L><a href="#health"><L>Worker health</L></a>.</li>
        <li><b><L>Exhausted</L></b><L> means no visitors are scheduled. Inspect their latest reasons in </L><a href="#users"><L>People</L></a>.</li>
      </ul>
      <p><L>Check </L><a href="#endpoints"><L>Endpoints</L></a><L> for failed attempts. If just one action is missing, inspect its cooldown, once limits, required inputs and earlier captures.</L></p>
    </>,
    'Recover interrupted writes': <>
      <p><L>A blocked write may already have reached the target. In </L><a href="#blocked"><L>Blocked actions</L></a><L>, note the visitor ID and exact action name. Check the target records, including earlier steps of a sequence. Keep the block if another attempt could duplicate a write.</L></p>
      <h2><L>Allow a future attempt</L></h2>
      <p><L>Only after confirming replay is safe, stop the run and close the dashboard server with Ctrl+C to release its lock. Substitute the correct configuration, world, visitor and action in this example.</L></p>
      <pre><L>./entropy unblock --config examples/shop/entropy.yaml --world shop --user 7 --action orders.checkout</L></pre>
      <p><L>This removes one block and sends no request. A future eligible attempt can start from the beginning with a new key. The command cannot recover missing response data.</L></p>
    </>,
    'Shared history and credentials': <>
      <p><L>Configurations with the same database path and world name share history and credentials. Relative database paths resolve beside the YAML file. The starter uses </L><code><L>./.entropy</L></code>.</p>
      <h2><L>Protect stored data</L></h2>
      <p><L>World files and backups can contain readable passwords, tokens and cookies. Restrict access and use test accounts. Keep the dashboard local. Anyone with access can read inline secrets, change settings and start traffic.</L></p>
      <p><L>Reset clears the local world but leaves target data intact. Starting fresh can repeat earlier writes. Check the target before changing worlds.</L></p>
    </>,
  },
}

const pages = Object.entries(topics).flatMap(([group, articles]) =>
  Object.entries(articles).map(([name, body]) => ({
    group, name, body, href: '#docs/' + name.toLowerCase().replaceAll(/[^a-z0-9]+/g, '-'),
  }))
)

export function Docs({ path }) {
  const [query, search] = useState('')
  const heading = useRef(null)
  const current = path === 'docs' ? pages[0] : pages.find(p => p.href === '#' + path)
  const index = pages.indexOf(current)
  useEffect(() => {
    heading.current.focus({ preventScroll: true })
    search('')
  }, [path])

  const matches = pages.filter(p => (tr(p.group) + ' ' + tr(p.name)).toLowerCase().includes(query.trim().toLowerCase()))
  const menu = <nav aria-label={tr('Docs topics')} className="space-y-5">
    <label className="flex items-center gap-2 rounded-lg border border-slate-200 bg-white px-3 text-slate-600 focus-within:border-teal-600">
      <Search size={16} aria-hidden="true" />
      <input className="min-w-0 flex-1 py-2.5 placeholder:text-slate-600" type="search" aria-label={tr('Find a topic')} placeholder={tr('Find a topic')} value={query} onChange={e => search(e.target.value)} />
    </label>
    {!matches.length && <p role="status">{tr('No matching topics. Try “time” or “action”.')}</p>}
    {Object.keys(topics).map(group => {
      const items = matches.filter(p => p.group === group)
      return items.length > 0 && <section key={group}>
        <h2 className="mb-1.5 px-2.5 font-semibold">{tr(group)}</h2>
        {items.map(p => <a key={p.href} href={p.href} aria-current={p === current ? 'page' : undefined}
          className="block rounded-md px-2.5 py-2 my-1 text-slate-600 hover:bg-slate-100 aria-[current=page]:bg-teal-100/70 aria-[current=page]:font-medium aria-[current=page]:text-teal-900">{tr(p.name)}</a>)}
      </section>
    })}
  </nav>

  return <div className="mx-auto rounded-2xl bg-white shadow-sm lg:grid lg:grid-cols-[15rem_minmax(0,1fr)]">
    <aside className="hidden border-r border-slate-200 lg:block">
      <div className="sticky top-0 max-h-screen overflow-auto p-4 [scrollbar-width:thin]">
        <div className="mb-4 flex items-center gap-2 px-2 pt-2 text-lg font-semibold"><BookOpen size={20} className="text-teal-700" />{tr('Docs')}</div>
        {menu}
      </div>
    </aside>
    <details key={path} className="group border-b border-slate-200 p-3 lg:hidden">
      <Summary>{tr('Browse documentation')}</Summary>{menu}
    </details>
    <div className="min-w-0 px-5 py-6 sm:px-9 sm:py-9 xl:px-12">
      <article className="guide mx-auto" key={path}>
        <h1 ref={heading} tabIndex={-1} className={title + ' sm:text-3xl focus-visible:outline-none!'}>{current ? tr(current.name) : tr('Topic unavailable')}</h1>
        {current?.body || <p>{tr('Choose a topic from the documentation menu.')}</p>}
        <footer className="mt-10 flex justify-between gap-5 border-t border-slate-200 pt-5 text-sm">
          {index > 0 && <a href={pages[index-1].href}><ArrowLeft size={16} />{tr(pages[index-1].name)}</a>}
          {pages[index+1] && <a className="ml-auto text-right" href={pages[index+1].href}>{tr(pages[index+1].name)}<ArrowRight size={16} /></a>}
        </footer>
      </article>
    </div>
  </div>
}
