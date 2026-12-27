import { YAMLReference, APIReference, CLIReference } from './reference'
import { Fatigue, Timing, Latency, Population, Conversion } from './calculators'
import { useEffect, useRef, useState } from 'react'
import { ArrowLeft, ArrowRight, BookOpen, RotateCcw, Search } from 'lucide-react'
import { Summary, title } from './common'

function Draw() {
  const [scale, setScale] = useState(1)
  const scores = [0.3 * scale, 0.1 * scale, 0.05]
  const total = scores.reduce((a, b) => a + b)
  const colors = ['bg-teal-600', 'bg-blue-700', 'bg-slate-300']
  return (
    <figure className="my-6 rounded-xl bg-slate-50 p-4 sm:p-6">
      <figcaption className="flex items-center justify-between gap-2">
        <label htmlFor="weight-scale" className="font-semibold text-slate-950">Action weights</label>
        <button className="flex cursor-pointer items-center gap-1.5 text-sm text-teal-800 hover:underline" onClick={() => setScale(1)}>
          <RotateCcw size={15} aria-hidden="true" /> Use 1×
        </button>
      </figcaption>
      <div className="my-4 flex items-center gap-4">
        <input className="h-7 min-w-0 grow cursor-pointer accent-teal-700" id="weight-scale" type="range" min="0" max="10" step="0.1"
          value={scale} aria-valuetext={scale + ' times'} onChange={e => setScale(e.target.valueAsNumber)} />
        <output htmlFor="weight-scale" className="w-14 text-right font-semibold text-teal-800">{scale.toFixed(1)}×</output>
      </div>
      <div className="flex h-5 overflow-hidden rounded" aria-hidden="true">
        {scores.map((s, i) => <span key={i} className={colors[i]} style={{ width: (100 * s / total) + '%' }} />)}
      </div>
      <dl aria-live="polite" className="mt-4 grid grid-cols-3 gap-2">
        {['Read', 'Search', 'Leave'].map((name, i) => (
          <div key={name}>
            <dt className="flex items-center gap-2 text-sm"><span className={'size-2.5 rounded-sm ' + colors[i]} />{name}</dt>
            <dd className="text-xl font-semibold text-slate-950 sm:text-2xl">{(100 * scores[i] / total).toFixed(1)}%</dd>
            <dd className="text-xs text-slate-600 sm:text-sm">{scores[i].toFixed(2)} / {total.toFixed(2)}</dd>
          </div>
        ))}
      </dl>
    </figure>
  )
}

const topics = {
  'Math of Entropy': {
    'Action probabilities': <>
      <p>Why does Read have a 66.7% chance when it carries three times the weight of Search? The visitor has a third option. They can leave.</p>
      <Draw />
      <p>Move the slider to 10×. Read still wins three out of four draws <em>among actions</em>, but the chance of leaving falls from 11.1% to 1.2%. At zero, only Leave remains.</p>
      <h2>From scores to probabilities</h2>
      <p>Divide each score by the weight of all available choices. Here S<sub>i</sub> is the adjusted score for action i, and L is the weight of leaving.</p>
      <blockquote className="flex items-center justify-center gap-3" aria-label="Probability of action i equals its score divided by the total weight">
        <span>P(i) =</span>
        <span className="inline-grid">
          <span className="border-b border-current">S<sub>i</sub></span>
          <span className="px-3">L + Σ S<sub>j</sub></span>
        </span>
      </blockquote>
      <p>Substitute L in the numerator for the probability of leaving. At 1× the total is 0.45. Entropy draws uniformly from zero up to that total, excluding the upper bound. In sorted action order, Read takes the first 0.30, Search the next 0.10 and Leave the last 0.05. A draw of 0.36 selects Search.</p>
      <h2>How Entropy scores an action</h2>
      <p>Blocks, once limits, cooldowns, forbidden repeats, unmet conditions and missing inputs can remove an action. For eligible actions Entropy calculates a relative score.</p>
      <blockquote>S<sub>i</sub> = weight × max(0, affinity) × auth × history × modifiers × goal ÷ (1 + fatigue)</blockquote>
      <ul>
        <li><b>Affinity</b> defaults to 0.5 plus the category trait. Discovery uses curiosity, creation uses patience, social uses sociability, management uses consistency, transaction and destructive use impulsiveness, and general and consumption use engagement. Custom affinity replaces this with 1 + Σ coefficient × (trait − 0.5).</li>
        <li><b>Auth</b> is 0.75 for an unregistered visitor considering an authenticated action, otherwise 1.</li>
        <li><b>History</b> gives a new action 1 + curiosity. For immediate repeats with repeatable unspecified, multiply 0.5 + consistency by 0.9 for consumption, 0.05 for destructive or 0.5 otherwise. Other eligible cases use 1.</li>
        <li><b>Modifiers</b> multiply together when their conditions match. A matching <b>goal</b> triples the score.</li>
      </ul>
      <h2>Why visitors leave</h2>
      <blockquote>L = (0.05 + frustration + fatigue) × (1.5 − engagement) ÷ attention</blockquote>
      <p>The example uses previously seen general actions with base weights 0.30 and 0.10, neutral multipliers, engagement 0.5, attention 1 and zero fatigue and frustration. Omitted attention acts as 1. Zero attention interrupts ordinary choice before division.</p>
      <p>Open <a href="#users">People</a> and select a visitor to see <b>Action probabilities</b>. This snapshot describes a free choice before authentication. Sleep, a visit starting, routine limits, pending authentication or an ongoing sequence can determine the next step without a draw.</p>
    </>,
    'Feedback across a visit': <>
      <p>A successful request can still make a visitor more likely to leave. The threshold depends on patience and the elapsed time of the action.</p>
      <blockquote>Slow threshold = (1 + 5 × patience) seconds</blockquote>
      <p>At patience 0.5, exactly 3 seconds is timely. A timely success halves existing frustration. A slower result or failure increases it.</p>
      <blockquote>Increase = 0.6 − 0.4 × patience</blockquote>
      <p>Start at zero frustration and fatigue, with engagement 0.5 and attention 1. An ordinary action adds 0.03 fatigue. A timely success gives a leave weight of 0.08. A slow success adds 0.4 frustration, raising the leave weight to 0.48.</p>
      <Fatigue />
      <h2>Time before the next choice</h2>
      <blockquote>Delay = (1 + 5U) × (1.5 − impulsiveness) × (2 − attention) seconds</blockquote>
      <p>U is uniform from 0 up to 1, excluding 1. Omitted attention uses 1. A slow or failed action adds 10 seconds times the updated frustration, or 4 seconds in this example. Error policies can add more time or end the visit.</p>
      <p>A successful step continuing a sequence skips this update. Waking resets fatigue and leaves one quarter of the previous frustration. Inspect both in <a href="#users">People</a>.</p>
    </>,
    'Time and scheduling': <>
      <p>At 10×, a simulated half hour takes three minutes on the wall clock before worker lag. HTTP latency, token expiry and Retry-After still use wall time.</p>
      <blockquote>Wall delay = simulated delay ÷ speed</blockquote>
      <h2>First arrival</h2>
      <p>By default Entropy spreads first visits uniformly over one simulated hour for multiple visitors or a persona with a routine. A lone visitor without a routine gets up to ten simulated minutes. Sleeping visitors wait for waking hours.</p>
      <h2>Return visits</h2>
      <blockquote>Default interval = (5 − 4 × engagement) hours</blockquote>
      <p>A routine interval overrides a persona interval, which overrides the default. Multiply the interval by 0.5 + U, where U is uniform in [0, 1). Engagement 0.5 gives a three-hour default and a delay from 1.5 to just under 4.5 simulated hours before wake and return windows apply.</p>
      <Timing />
      <p>Check the next deadline on <a href="#overview">Overview</a>. A due time is the earliest dispatch time. Compare lag with request duration in <a href="#events">Events</a>.</p>
    </>,
    'Population and randomness': <>
      <p>Persona shares divide the population by visitor ID. Entropy walks the configured personas in order and chooses the first one that satisfies this condition.</p>
      <blockquote>Visitor ID ≤ cumulative share × population size</blockquote>
      <p>For 10 visitors and shares of 25% and 75%, the first cutoff is 2.5. IDs 1 and 2 get the first persona. IDs 3 through 10 get the second. Small populations can miss a low-share persona entirely.</p>
      <Population />
      <h2>What the seed controls</h2>
      <p>Entropy combines the seed and visitor ID with bitwise XOR. Default wake hours are drawn from 6 through 9 and bed hours from 21 through 23. Each default trait is a uniform draw in [0, 1). Persona settings can override hours and traits.</p>
      <p>Existing visitors retain their traits. Compare new visitors in <a href="#users">People</a>. The seed alone cannot reproduce response times, backend state or generated passwords.</p>
    </>,
    'Counting and conversion': <>
      <p>In <a href="#funnels">Conversion funnels</a>, a session earns a step when the action succeeds after all previous steps. Other actions can occur in between. Each session counts at most once per stage.</p>
      <blockquote>Step conversion = sessions reaching this step ÷ sessions reaching the previous step</blockquote>
      <p>Of five sessions that viewed a product, three added it to a cart and two checked out. Cart conversion is 3/5 = 60%. Checkout from cart is 2/3 ≈ 66.7%. Overall completion from view is 2/5 = 40%. A zero denominator leaves a rate undefined.</p>
      <Conversion />
      <h2>Why a path looks incomplete</h2>
      <p>A repeated funnel step needs a second successful execution. Check for unfinished sessions and steps outside the selected window before assuming a visitor abandoned the path.</p>
      <p>In <a href="#journeys">Visitor journeys</a>, divide an edge count by all observed next steps from its source at that position before inspector filters. The diagram samples up to 5,000 matching sessions and shows the first five steps. Funnels use all matching sessions.</p>
    </>,
    'Rates, percentiles and anomalies': <>
      <p>For a window of 60 seconds and 120 attempts, the average is 2 requests per second. Named business rejections count separately from errors.</p>
      <blockquote>Success rate = (attempts − errors − rejections) ÷ attempts</blockquote>
      <p>With 120 attempts, six errors and three rejections, 111 succeeded (92.5%). An empty sample has no measured rate or percentile.</p>
      <h2>Find P95</h2>
      <blockquote>Rank = ceil(0.95 × number of attempts)</blockquote>
      <p>Sort durations from fastest to slowest and count from one. With 20 attempts, take the 19th value. With 40, 60 and 220 ms, take the third value, 220 ms. Use 0.50 or 0.99 for P50 or P99.</p>
      <h2>Detect a latency spike</h2>
      <blockquote>Threshold = max(2 × median P95, median P95 + 100 ms)</blockquote>
      <p>Use all positive interval P95 values, including the candidate. At least four are required. For 60, 80, 100 and 220 ms, the median is (80 + 100) ÷ 2 = 90 ms. The threshold is max(180, 190) = 190 ms.</p>
      <p>The 220 ms interval appears in <a href="#anomalies">Anomalies</a> if it has at least three attempts. Remove the 60 ms attempt from the three-request example and P95 stays at 220 ms, but the alert disappears.</p>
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
      <p>Use a disposable target. Entropy sends real HTTP requests directly to the configured API, including writes, without a request-rate cap.</p>
      <h2>Serve a local response</h2>
      <p>In a terminal with Python 3, serve a single JSON file. Leave this process running.</p>
      <pre>{`target=$(mktemp -d)
printf '%s\\n' '{"data":{"message":"hello"}}' > "$target/hello.json"
python3 -m http.server 18080 --bind 127.0.0.1 --directory "$target"`}</pre>
      <h2>Run the starter</h2>
      <p>Use Create configuration if no files exist. Otherwise use a starter created with <code>entropy init</code> in a fresh directory. In <a href="#configuration">Configuration</a>, verify the target is http://127.0.0.1:18080, the population is one and the action reads /hello.json. Choose a timezone where it is daytime and save.</p>
      <p>Choose Start. In <a href="#users">People</a>, inspect visitor 1 for greeting.read with status 200. Check the terminal for the GET. At 10×, the initial daytime spread is up to one wall minute. The visitor may leave early and can only attempt the read once per simulated day.</p>
      <p>Choose Stop, then press Ctrl+C in the Python terminal. If nothing happened, check <a href="#docs/no-traffic">No traffic</a>.</p>
    </>,
    'How Entropy works': <>
      <p>A world stores visitors across runs. A persona sets shared traits and routines. Each visitor has an identity, memory, a schedule and a history.</p>
      <h2>One visit</h2>
      <p>A visitor wakes, chooses an eligible action, receives a response and eventually leaves. A decision can also produce a wait without sending a request. Entropy calls APIs directly and does not run frontend JavaScript.</p>
      <p>An action can contain independent parallel requests or ordered steps that use earlier results. Session data lasts for the visit. Memory can carry a captured value into a later visit. See <a href="#docs/action-probabilities">how choices work</a>.</p>
    </>,
    'Control a run': <>
      <p>Check the selected target before Start. Closing a browser tab leaves the simulation running.</p>
      <ul>
        <li><b>Pause</b> drains active work and freezes simulated time. Resume continues with the same settings.</li>
        <li><b>Skip to next decision</b> advances the clock and can send traffic immediately. Higher speed can increase load.</li>
        <li><b>Restart</b> reloads saved settings and preserves the world. Stop drains workers and lets you switch files.</li>
      </ul>
      <h2>Before a reset</h2>
      <p>Reset permanently erases the selected local world, including history and credentials for every configuration sharing it. The target keeps previous writes. The new population starts paused. <a href="#docs/shared-history-and-credentials">Check what is shared</a> before resuming.</p>
    </>,
  },
  'Build a scenario': {
    'Edit configuration': <>
      <p>Open <a href="#configuration">Configuration</a> to edit the target, population, locale, timezone, speed, personas and basic inline actions. Edit separate feature files directly. See the <a href="#docs/yaml-reference">YAML reference</a> for all fields.</p>
      <h2>Review and apply</h2>
      <p>Validate the draft and compare the proposed YAML with the saved file. Saving validates again and keeps the previous file with a .bak suffix. If another editor changed it, copy your edits before reloading. Reload discards the draft.</p>
      <p>Choose Restart or Stop then Start to apply changes. Existing visitors keep their identities and traits. Use a separate world for a new target to avoid sending stored credentials to it.</p>
    </>,
    'Requests and memory': <>
      <p>Use a single method and path for one API call. Group independent reads with <code>parallel</code>. Use <code>steps</code> when a request needs an earlier response, and <code>repeat</code> for a fixed number of executions.</p>
      <h2>Capture a response</h2>
      <p>This action from the starter saves the message from a successful JSON response for later visits.</p>
      <pre>{`read:
  method: GET
  path: /hello.json
  once: day
  weight: 100
  capture:
    memory.message: $.data.message`}</pre>
      <p>With the <a href="#docs/your-first-request">local example</a>, the stored value is hello. Use <code>$memory.message</code> as a whole reference to preserve its type. Use session instead of memory for a value that should expire when the visitor leaves.</p>
    </>,
  },
  'Investigate a run': {
    'Read Overview and Live activity': <>
      <p>On <a href="#overview">Overview</a>, Total activity counts lifetime decisions. All traffic counts attempts in the latest second across the world. Performance averages attempts over the selected window.</p>
      <h2>Compare the same window</h2>
      <p>Overview has its own range. Other analytics pages share filters and saved views. Clear filters before comparing totals. Recent requests cover up to six wall hours. A day bucket still contains only retained requests.</p>
      <p>Pausing <a href="#live">Live activity</a> freezes the feed and lets traffic continue. The feed shows the latest 100 decisions. Slow means at least one second.</p>
    </>,
    'Trace a visitor': <>
      <p>Search <a href="#users">People</a> by exact ID. Select a visitor to inspect their routine, next deadline, action probabilities and history grouped by session.</p>
      <h2>Separate waiting from execution</h2>
      <p>In <a href="#events">Events</a>, open a decision to compare worker lateness (lag) with HTTP duration. Expand parallel groups to find a slow panel. Check <a href="#health">Worker health</a> if lag keeps increasing.</p>
      <p>Closed visits expire from <a href="#sessions">Sessions</a> after six hours. Older visits can still appear in the visitor’s life history.</p>
    </>,
    'Counting units': <>
      <p>An event records a visitor decision. An HTTP attempt records one request to the target. One action can create several attempts, while wake and leave decisions create events without requests.</p>
      <table>
        <thead><tr><th>Decision</th><th>Events</th><th>HTTP attempts</th></tr></thead>
        <tbody>
          <tr><td>Wake</td><td>1</td><td>0</td></tr>
          <tr><td>Open report with three panels</td><td>1</td><td>3</td></tr>
          <tr><td>Leave</td><td>1</td><td>0</td></tr>
        </tbody>
      </table>
      <p>Clear action filters before comparing totals.</p>
    </>,
  },
  'Troubleshooting': {
    'No traffic': <>
      <p>Confirm the selected target and run status, then check the decision schedule on <a href="#overview">Overview</a>.</p>
      <ul>
        <li><b>Quiet</b> means visitors have future deadlines. Check waking hours and the next due time. Skipping ahead can send traffic immediately.</li>
        <li><b>Active</b> can include wake, wait and leave decisions. Repeated waits suggest low availability or zero attention.</li>
        <li><b>Delayed</b> means a deadline is at least one second late. <b>Stalled</b> means at least 30 seconds late with no completion for 30 seconds. Check <a href="#health">Worker health</a>.</li>
        <li><b>Exhausted</b> means no visitors are scheduled. Inspect their latest reasons in <a href="#users">People</a>.</li>
      </ul>
      <p>Check <a href="#endpoints">Endpoints</a> for failed attempts. If just one action is missing, inspect its cooldown, once limits, required inputs and earlier captures.</p>
    </>,
    'Recover interrupted writes': <>
      <p>A blocked write may already have reached the target. In <a href="#blocked">Blocked actions</a>, note the visitor ID and exact action name. Check the target records, including earlier steps of a sequence. Keep the block if another attempt could duplicate a write.</p>
      <h2>Allow a future attempt</h2>
      <p>Only after confirming replay is safe, stop the run and close the dashboard server with Ctrl+C to release its lock. Substitute the correct configuration, world, visitor and action in this example.</p>
      <pre>./entropy unblock --config examples/shop/entropy.yaml --world shop --user 7 --action orders.checkout</pre>
      <p>This removes one block and sends no request. A future eligible attempt can start from the beginning with a new key. The command cannot recover missing response data.</p>
    </>,
    'Shared history and credentials': <>
      <p>Configurations with the same database path and world name share history and credentials. Relative database paths resolve beside the YAML file. The starter uses <code>./.entropy</code>.</p>
      <h2>Protect stored data</h2>
      <p>World files and backups can contain readable passwords, tokens and cookies. Restrict access and use test accounts. Keep the dashboard local. Anyone with access can read inline secrets, change settings and start traffic.</p>
      <p>Reset clears the local world but leaves target data intact. Starting fresh can repeat earlier writes. Check the target before changing worlds.</p>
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

  const matches = pages.filter(p => (p.group + ' ' + p.name).toLowerCase().includes(query.trim().toLowerCase()))
  const menu = <nav aria-label="Docs topics" className="space-y-5">
    <label className="flex items-center gap-2 rounded-lg border border-slate-200 bg-white px-3 text-slate-600 focus-within:border-teal-600">
      <Search size={16} aria-hidden="true" />
      <input className="min-w-0 flex-1 py-2.5 placeholder:text-slate-600" type="search" aria-label="Find a topic" placeholder="Find a topic" value={query} onChange={e => search(e.target.value)} />
    </label>
    {!matches.length && <p role="status">No matching topics. Try “time” or “action”.</p>}
    {Object.keys(topics).map(group => {
      const items = matches.filter(p => p.group === group)
      return items.length > 0 && <section key={group}>
        <h2 className="mb-1.5 px-2.5 font-semibold">{group}</h2>
        {items.map(p => <a key={p.href} href={p.href} aria-current={p === current ? 'page' : undefined}
          className="block rounded-md px-2.5 py-2 my-1 text-slate-600 hover:bg-slate-100 aria-[current=page]:bg-teal-100/70 aria-[current=page]:font-medium aria-[current=page]:text-teal-900">{p.name}</a>)}
      </section>
    })}
  </nav>

  return <div className="mx-auto rounded-2xl bg-white shadow-sm lg:grid lg:grid-cols-[15rem_minmax(0,1fr)]">
    <aside className="hidden border-r border-slate-200 lg:block">
      <div className="sticky top-0 max-h-screen overflow-auto p-4 [scrollbar-width:thin]">
        <div className="mb-4 flex items-center gap-2 px-2 pt-2 text-lg font-semibold"><BookOpen size={20} className="text-teal-700" />Docs</div>
        {menu}
      </div>
    </aside>
    <details key={path} className="group border-b border-slate-200 p-3 lg:hidden">
      <Summary>Browse documentation</Summary>{menu}
    </details>
    <div className="min-w-0 px-5 py-6 sm:px-9 sm:py-9 xl:px-12">
      <article className="guide mx-auto" key={path}>
        <h1 ref={heading} tabIndex={-1} className={title + ' sm:text-3xl focus-visible:outline-none!'}>{current?.name || 'Topic unavailable'}</h1>
        {current?.body || <p>Choose a topic from the documentation menu.</p>}
        <footer className="mt-10 flex justify-between gap-5 border-t border-slate-200 pt-5 text-sm">
          {index > 0 && <a href={pages[index-1].href}><ArrowLeft size={16} />{pages[index-1].name}</a>}
          {pages[index+1] && <a className="ml-auto text-right" href={pages[index+1].href}>{pages[index+1].name}<ArrowRight size={16} /></a>}
        </footer>
      </article>
    </div>
  </div>
}
