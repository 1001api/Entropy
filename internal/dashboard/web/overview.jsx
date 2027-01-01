import {
  ArrowRight,
  LoaderCircle,
  Radio,
  RefreshCw,
  TriangleAlert,
  WifiOff,
} from 'lucide-react'
import { useState } from 'react'
import { WorldEvents } from './world'
import {
  Count,
  button,
  card,
  link,
  table,
  title,
  number,
  percent,
  ms,
  useRows,

  Message,
  Summary,
  Visitor,
} from './common'
import { times } from './filters'
import { States, Outcomes } from './insights'
import { FunnelPreview } from './behavior'
import { roundedRps, wib } from './metrics'
import { TrendCharts, WorkerResources } from './trends'

const heading = 'mb-3 flex flex-wrap items-center justify-between gap-2'
const sectionTitle = 'mr-auto text-base font-semibold tracking-tight'
const note = 'text-xs text-slate-600'
const metrics =
  'grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-5 [&_dt]:text-xs [&_dt]:text-slate-600 [&_dd]:mt-1 [&_dd]:text-xl [&_dd]:font-semibold'
const targetKey = 'sim.targets'
const defaults = { error: 1, p95: 500 }
function readTargets() {
  try {
    const t = JSON.parse(localStorage.getItem(targetKey))
    if (
      Number.isFinite(t?.error) &&
      t.error >= 0 &&
      t.error <= 100 &&
      Number.isFinite(t.p95) &&
      t.p95 >= 0
    )
      return t
  } catch {}
  return defaults
}
const rate = (v) => (v == null ? '-' : percent(v))
function delta(a, b, unit = '') {
  if (a == null || b == null) return '-'
  return (
    (a > b ? '+' : '') + number((a - b) * (unit === ' pp' ? 100 : 1)) + unit
  )
}
function Stat({ label, current, previous, format = number, unit }) {
  return (
    <div>
      <dt>{label}</dt>
      <dd>{format(current)}</dd>
      {previous != null && (
        <small className={note}>
          Prev {format(previous)} · {delta(current, previous, unit)}
        </small>
      )}
    </div>
  )
}

function Targets({ targets, setTargets }) {
  return (
    <details className="group mt-3 border-t border-slate-200 pt-2">
      <Summary
        meta={number(targets.error) + '% errors · ' + ms(targets.p95) + ' P95'}
      >
        Alert targets
      </Summary>
      <form
        className="mt-3 flex flex-wrap items-center gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          const data = new FormData(e.currentTarget)
          const next = {
            error: Number(data.get('error')),
            p95: Number(data.get('p95')),
          }
          setTargets(next)
          try {
            localStorage.setItem(targetKey, JSON.stringify(next))
          } catch {}
        }}
      >
        {['error', 'p95'].map((k) => (
          <label key={k}>
            {k === 'error' ? 'Error rate %' : 'P95 ms'}{' '}
            <input
              className="ml-1 w-24 rounded border border-slate-300 px-2 py-1"
              type="number"
              required
              name={k}
              min="0"
              max={k === 'error' ? 100 : undefined}
              step="any"
              defaultValue={targets[k]}
            />
          </label>
        ))}
        <button className={button}>Apply targets</button>
      </form>
    </details>
  )
}

function exceeds(e, t) {
  return e.error_rate * 100 > t.error || e.p95_ms > t.p95
}

export function Endpoints({ report, targets = readTargets(), limit, href }) {
  const [sort, change] = useState('errors')
  const prev = new Map(
    report.previous?.endpoints.map((e) => [e.name, e.p95_ms]),
  )
  const rows = report.current.endpoints.map((e) => ({
    ...e,
    increase: prev.has(e.name) ? e.p95_ms - prev.get(e.name) : null,
  }))
  rows.sort(
    (a, b) =>
      (b[sort] ?? -Infinity) - (a[sort] ?? -Infinity) || b.count - a.count,
  )
  const seconds = (Date.parse(report.end) - Date.parse(report.start)) / 1000
  return (
    <section className={card}>
      <header className={heading}>
        <h2 className={sectionTitle}>Endpoint performance</h2>
        <select
          className={button}
          aria-label="Rank endpoints by"
          value={sort}
          onChange={(e) => change(e.target.value)}
        >
          <option value="errors">Most errors</option>
          <option value="error_rate">Highest error rate</option>
          <option value="p95_ms">Slowest P95</option>
          <option value="count">Most traffic</option>
          {report.previous && (
            <option value="increase">Largest P95 increase</option>
          )}
        </select>
        {limit && (
          <a className={link} href={href()}>
            View all ({rows.length})
          </a>
        )}
      </header>
      {!rows.length ? (
        <p className={note}>No requests in this window.</p>
      ) : (
        <div className="overflow-auto" tabIndex={0}>
          <table className={table + ' whitespace-nowrap'}>
            <thead>
              <tr>
                {[
                  'Endpoint',
                  'RPS',
                  'Requests',
                  'Errors',
                  'Error rate',
                  'P50',
                  'P95',
                  'P99',
                  'P95 change',
                ].map((x) => (
                  <th key={x}>{x}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.slice(0, limit).map((e) => (
                <tr key={e.name}>
                  <td className="max-w-72 whitespace-normal">
                    <a className={link} href={href({ endpoint: e.name })}>
                      {e.name}
                    </a>
                    {exceeds(e, targets) && (
                      <div className="text-xs text-amber-800">Above target</div>
                    )}
                  </td>
                  <td>{number(roundedRps(e.count / seconds))}</td>
                  <td>{number(e.count)}</td>
                  <td>{number(e.errors)}</td>
                  <td>{rate(e.error_rate)}</td>
                  <td>{ms(e.p50_ms)}</td>
                  <td>{ms(e.p95_ms)}</td>
                  <td>{ms(e.p99_ms)}</td>
                  <td>{delta(e.p95_ms, prev.get(e.name), ' ms')}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}

function Workload({ current, href }) {
  return (
    <>
      <div className="grid gap-4 lg:grid-cols-2">
        <section className={card}>
          <h2 className={sectionTitle}>HTTP status</h2>
          {!current.requests && <p className={note}>No attempts recorded.</p>}
          {current.status_classes.map((x) => (
            <details
              key={x.status}
              className="group border-b border-slate-200 py-1 last:border-0"
            >
              <Summary
                meta={
                  <span className="flex gap-4">
                    {number(x.count)}
                    <span className="w-20 text-right">
                      {percent(x.count / current.requests)}
                    </span>
                  </span>
                }
              >
                {x.status}
              </Summary>
              <div className="mt-2 flex flex-wrap gap-3">
                {Object.entries(x.counts).map(([status, n]) => (
                  <a className={link} key={status} href={href({ status })}>
                    {status === '0' ? 'No response' : status} ({number(n)})
                  </a>
                ))}
              </div>
            </details>
          ))}
        </section>
        <section className={card}>
          {[
            ['Failure reasons', current.reasons],
            ['Business rejections', current.rejections],
          ].map(([label, items]) => (
            <div key={label} className="mb-3">
              <h2 className={sectionTitle}>{label}</h2>
              {!items.length && <p className={note}>None recorded</p>}
              {items.map((x) => (
                <div className="mt-2" key={x.reason}>
                  <a className={link} href={href({ outcome: x.reason })}>
                    {x.reason || 'Unclassified'}
                  </a>{' '}
                  · {number(x.count)}
                  <div className={note}>
                    Most affected · {x.top} ({x.counts[x.top]})
                  </div>
                </div>
              ))}
            </div>
          ))}
        </section>
      </div>
      {['feature', 'action'].map((kind) => {
        const feature = kind === 'feature'
        const items = current[kind + 's']
        return (
          <section className={card} key={kind}>
            <h2 className={sectionTitle + ' mb-3'}>
              {feature ? 'Feature traffic' : 'Business operations'}
            </h2>
            {!items.length ? (
              <p className={note}>
                No {feature ? 'requests' : 'completed actions'} recorded.
              </p>
            ) : (
              <div className="overflow-auto" tabIndex={0}>
                <table className={table + ' whitespace-nowrap'}>
                  <thead>
                    <tr>
                      <th>{feature ? 'Feature' : 'Action'}</th>
                      {feature && <th>Share</th>}
                      <th>{feature ? 'Requests' : 'Executions'}</th>
                      <th>Successful</th>
                      <th>Rejected</th>
                      <th>Failed</th>
                      <th>P95</th>
                    </tr>
                  </thead>
                  <tbody>
                    {items.map((x) => (
                      <tr key={x.name}>
                        <td>
                          <a className={link} href={href({ [kind]: x.name })}>
                            {x.name}
                          </a>
                        </td>
                        {feature && (
                          <td>
                            <meter
                              className="mr-2"
                              max={current.requests}
                              value={x.count}
                              aria-label={x.name + ' requests'}
                            />
                            {percent(x.count / current.requests)}
                          </td>
                        )}
                        <td>{number(x.count)}</td>
                        <td>{rate(x.success_rate)}</td>
                        <td>{rate(x.rejection_rate)}</td>
                        <td>{rate(x.error_rate)}</td>
                        <td>{ms(x.p95_ms)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
        )
      })}
      {Object.keys(current.counters).length > 0 && (
        <section className={card}>
          <h2 className={sectionTitle + ' mb-3'}>Custom counters</h2>
          <dl className={metrics}>
            {Object.entries(current.counters).map(([k, v]) => (
              <Stat key={k} label={k} current={v} />
            ))}
          </dl>
        </section>
      )}
    </>
  )
}

function Lifetime({ data }) {
  const [held, hold] = useState()
  const a = data.lifetime
  if (!a) return null
  return (
    <details className={card + ' group'}>
      <Summary meta={number(a.requests) + ' requests'}>
        Lifetime statistics and recent visitors
      </Summary>
      <dl className={metrics + ' my-4'}>
        <Stat label="Total activity" current={a.total} />
        <Stat label="Requests" current={a.requests} />
        <Stat label="Errors" current={a.errors} />
        <Stat
          label="Error rate"
          current={a.requests ? a.errors / a.requests : null}
          format={rate}
        />
        <Stat
          label="Mean latency"
          current={a.requests ? a.duration_ms / a.requests : null}
          format={ms}
        />
      </dl>
      <div className="grid gap-4 lg:grid-cols-2">
        <div
          onMouseEnter={() => hold(a.visitors)}
          onMouseLeave={(e) => {
            if (!e.currentTarget.matches(':focus-within')) hold(null)
          }}
          onFocus={() => hold(a.visitors)}
          onBlur={(e) => {
            if (!e.currentTarget.contains(e.relatedTarget)) hold(null)
          }}
        >
          <h3 className="font-semibold">
            Recent visitors {held ? '· Paused' : ''}
          </h3>
          {(held || a.visitors || []).map((e) => (
            <p key={e.user_id} className="mt-2">
              <Visitor id={e.user_id} /> · {e.action} · {wib(e.wall)} WIB
            </p>
          ))}
        </div>
        <div>
          <h3 className="font-semibold">Events by action</h3>
          {Object.entries(a.actions || {})
            .sort((a, b) => b[1] - a[1])
            .map(([name, n]) => (
              <p key={name} className="mt-2">
                {name} · {number(n)}
              </p>
            ))}
        </div>
      </div>
    </details>
  )
}

function Coverage({ coverage }) {
  const { endpoints, total, missing, missing_actions } = coverage
  return (
    <section className={card}>
      <h2 className={sectionTitle}>Coverage</h2>
      {total ? (
        <div className="my-4 flex flex-wrap items-center gap-x-5 gap-y-2">
          <strong className="whitespace-nowrap text-3xl font-semibold tracking-tight text-teal-800">
            {percent(endpoints / total)}
          </strong>
          <div className="flex-[1_1_14rem]">
            <p>
              <b>
                {number(endpoints)} of {number(total)}
              </b>{' '}
              configured endpoints exercised
            </p>
            <div className="mt-2 h-2 overflow-hidden rounded-full bg-slate-100">
              <div
                className="h-full rounded-full bg-teal-600"
                style={{ width: (endpoints / total) * 100 + '%' }}
              />
            </div>
          </div>
        </div>
      ) : (
        <p className="my-3 text-slate-600">No configured endpoints.</p>
      )}
      <div className="grid items-start gap-x-8 lg:grid-cols-2">
        {[
          ['Unexercised endpoints', missing],
          ['Unexercised actions', missing_actions],
        ].map(([label, items]) =>
          items.length ? (
            <details
              key={label}
              className="group border-t border-slate-200 pt-1"
            >
              <Summary meta={number(items.length)}>{label}</Summary>
              <ul className="max-h-60 divide-y divide-slate-200 overflow-auto rounded-lg bg-slate-50 px-3 font-mono text-xs">
                {items.map((name, i) => (
                  <li className="py-2" key={i}>
                    {name}
                  </li>
                ))}
              </ul>
            </details>
          ) : (
            <p
              key={label}
              className="flex justify-between border-t border-slate-200 pt-3 text-slate-600"
            >
              {label}
              <span>None</span>
            </p>
          ),
        )}
      </div>
    </section>
  )
}

const streamIcons = {
  Connecting: LoaderCircle,
  Live: Radio,
  Reconnecting: WifiOff,
}

export function Overview({ changeRange, configPath, filters, stream, health, refreshHealth }) {
  const minutes = Number(filters.minutes)
  const [refresh, reload] = useState(0)
  const [targets, setTargets] = useState(readTargets)
  const delay = minutes === 1 ? 5000 : minutes >= 60 ? 60000 : 15000
  const report = useRows('report?' + new URLSearchParams(filters), refresh, delay)
  const { data, status } = stream
  const StreamIcon = streamIcons[status]
  const r = report.rows
  const c = r?.current
  const p = r?.previous
  const worker = health.rows?.[0]
  const href = (extra = {}) =>
    '#report?' + new URLSearchParams({ ...filters, end: r.end, ...extra })
  const alerts = []
  if (report.error && r) alerts.push(['Refresh failed. Showing the last report.', '#live'])
  if (status === 'Reconnecting')
    alerts.push(['Live stream reconnecting', '#live'])
  if (health.error) alerts.push(['Worker snapshot unavailable', '#health'])
  if (worker?.blocked)
    alerts.push([number(worker.blocked) + ' blocked actions', '#blocked'])
  if (worker?.overdue)
    alerts.push([
      number(worker.overdue) +
        ' overdue decisions · oldest ' +
        worker.oldest_delay,
      '#health',
    ])
  if (r) {
    if (Date.now() - Date.parse(r.end) > (minutes >= 60 ? 90000 : 30000))
      alerts.push(['Report data is stale', href()])
    if (r.anomalies?.length) alerts.push([number(r.anomalies.length) + ' unusual intervals', '#anomalies'])
    if (c.errors)
      alerts.push([
        number(c.errors) +
          (c.errors === 1 ? ' failure' : ' failures') +
          (c.error_rate * 100 > targets.error
            ? ' · ' +
              rate(c.error_rate) +
              ' error rate exceeds ' +
              number(targets.error) +
              '%'
            : ''),
        href({ failed: 1 }),
      ])
    if (c.p95_ms > targets.p95)
      alerts.push([
        'P95 latency · ' + ms(c.p95_ms) + ' exceeds ' + ms(targets.p95),
        href(),
      ])
    const uncertain = c.reasons.find((x) => x.reason === 'uncertain')
    if (uncertain)
      alerts.push([
        number(uncertain.count) + ' uncertain writes',
        href({ outcome: 'uncertain' }),
      ])
    const bad = c.endpoints.filter((e) => exceeds(e, targets))
    if (bad.length)
      alerts.push([
        (bad.length === 1
          ? 'Endpoint above target'
          : bad.length + ' endpoints above target') +
          ' · ' +
          bad[0].name,
        href({ endpoint: bad[0].name }),
      ])
  }
  return (
    <>
      <header className="flex flex-wrap items-center justify-between gap-3">
        <h1 className={title}>Overview</h1>
        <div className="flex flex-wrap items-center gap-2">
          <button
            className={button}
            disabled={report.loading || health.loading}
            onClick={() => { reload(refresh + 1); refreshHealth() }}
          >
            <RefreshCw size={15} aria-hidden="true" /> Refresh
          </button>
        </div>
        <div className="flex w-full flex-wrap items-center gap-x-5 gap-y-2 text-slate-600 [&_b]:font-semibold [&_b]:text-slate-900">
          <span>
            All traffic <b><Count value={status === 'Live' ? data.bins?.at(-1)?.Total : null} /> req/s</b>
          </span>
          <span>
            Population <b>{number(data.population)}</b>
          </span>
          {c && !c.requests && <a className={link} href="#events">No HTTP traffic in this window</a>}
          <span className="inline-flex items-center gap-1.5">
            Open sessions <b><Count value={data.open_sessions} /></b>
            <span role="status" title={'Session stream: ' + status}>
              <StreamIcon
                size={17}
                aria-hidden="true"
                className={
                  status === 'Live'
                    ? 'text-teal-700'
                    : status === 'Connecting'
                      ? 'motion-safe:animate-spin'
                      : 'text-amber-800'
                }
              />
              <span className="sr-only">Session stream: {status}</span>
            </span>
          </span>
        </div>
      </header>
      {!!alerts.length && (
        <div
          role="status"
          className="flex flex-col gap-x-6 rounded-xl bg-amber-600/10 px-4 py-2 text-amber-800 lg:flex-row"
        >
          <h2 className="flex shrink-0 items-center gap-2 self-start py-2 font-semibold">
            <TriangleAlert size={18} aria-hidden="true" /> Needs attention
          </h2>
          <ul className="min-w-0 grow divide-y divide-amber-600/25">
            {alerts.map(([label, url]) => (
              <li key={label}>
                <a
                  className="flex items-center justify-between gap-3 rounded-md px-2 py-2 font-medium hover:bg-amber-600/10 hover:underline"
                  href={url}
                >
                  {label}
                  <ArrowRight
                    className="shrink-0"
                    size={16}
                    aria-hidden="true"
                  />
                </a>
              </li>
            ))}
          </ul>
        </div>
      )}
      <WorldEvents world={data.world} />
      <section className={card}>
        <header className={heading}>
          <div className="mr-auto flex items-center gap-3">
            <h2 className={sectionTitle}>Performance</h2>
            <select
              aria-label="Performance time range"
              className="cursor-pointer rounded-md border border-slate-300 bg-white py-1.5 pl-2.5 text-xs font-medium"
              value={filters.minutes}
              onChange={(e) => changeRange({ minutes: e.target.value })}
            >
              {times.map((m) => (
                <option key={m} value={m}>Last {Number(m) < 60 ? m + ' min' : Number(m) / 60 + ' h'}</option>
              ))}
            </select>
          </div>
          {r && (
            <small className={note}>
              {p ? 'Compared with previous window' : 'Comparison unavailable'} · {wib(r.end)} WIB
            </small>
          )}
        </header>
        {r ? (
          <>
            <dl
              className={
                metrics +
                ' gap-y-5 [&_dt]:font-medium [&_dd]:tracking-tight sm:[&_dd]:text-2xl'
              }
            >
              <Stat
                label="Requests / second"
                current={roundedRps(c.rps)}
                previous={roundedRps(p?.rps)}
              />
              <Stat
                label="Error rate"
                current={c.error_rate}
                previous={p?.error_rate}
                format={rate}
                unit=" pp"
              />
              {[50, 95, 99].map((n) => (
                <Stat
                  key={n}
                  label={'P' + n + ' latency'}
                  current={c['p' + n + '_ms']}
                  previous={p?.['p' + n + '_ms']}
                  format={ms}
                  unit=" ms"
                />
              ))}
            </dl>
            <dl
              className={
                metrics +
                ' mt-5 border-t border-slate-200 pt-4 [&_dd]:text-base!'
              }
            >
              <Stat label="Requests" current={c.requests} />
              <Stat label="Failures" current={c.errors} />
              <Stat label="Business rejections" current={c.rejected} />
              <Stat label="Active visitors" current={c.visitors} />
              <Stat label="Requesting visitors" current={c.requesting} />
            </dl>
            <div className="mt-3 flex flex-wrap gap-x-5 gap-y-1 text-xs text-slate-600">
              <span>
                {number(c.requesting ? c.requests / c.requesting : null)}{' '}
                requests per requesting visitor
              </span>
              <span>{number(r.runtime.in_flight)} in flight</span>
              <a className={link} href="#health">
                Peak worker lag {ms(worker?.max_lag_ms)} (60s)
              </a>
            </div>
            <Targets targets={targets} setTargets={setTargets} />
          </>
        ) : (
          <Message state={report} />
        )}
      </section>
      {r && (
        <>
          <section className={card}>
            <header className={heading}>
              <h2 className={sectionTitle}>Request trends</h2>
              <small className={note}>WIB · {minutes * 2}s intervals</small>
            </header>
            <TrendCharts
              filters={filters}
              rows={r.series}
              minutes={minutes}
              end={r.end}
              targets={targets}
            />
          </section>
          <div className="grid gap-4 xl:grid-cols-2">
            <States worker={worker} report={r} filters={filters} />
            <FunnelPreview configPath={configPath} filters={filters} refresh={report.updated} />
          </div>
          <Outcomes report={r} filters={filters} />
          <Endpoints report={r} targets={targets} limit={5} href={href} />
          <Coverage coverage={r.coverage} />
          <Workload current={c} href={href} />
          <details className={card + ' group'}>
            <Summary
              meta={
                <>
                  {r.runtime.rss_mb != null && number(Math.round(r.runtime.rss_mb)) + ' MiB RAM · '}
                  {health.updated ? wib(health.updated) + ' WIB' : 'Waiting for worker snapshot'}
                </>
              }
            >
              Simulator resources
            </Summary>
            <WorkerResources report={r} worker={worker} />
          </details>
        </>
      )}
      <Lifetime data={data} />
    </>
  )
}
