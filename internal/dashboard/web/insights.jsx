import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  Legend,
  CartesianGrid,
  ResponsiveContainer,
  Scatter,
  ScatterChart,
  Tooltip,
  Treemap,
  XAxis,
  YAxis,
} from 'recharts'
import { Fragment } from 'react'
import { L, card, link, ms, number, tr } from './common'
import { wib, wibTime } from './metrics'

const palette = ['#0f766e', '#2563eb', '#c2410c', '#7c3aed', '#be123c', '#4d7c0f']
const frame = 'h-56 min-w-0'
const axis = {
  axisLine: false,
  tickLine: false,
  tick: { fill: 'var(--color-slate-600)', fontSize: 11 },
}
const drill = (report, filters = {}) =>
  '#report?' +
  new URLSearchParams({
    ...report?.filters,
    minutes: report?.minutes,
    end: report?.end,
    ...filters,
  })

export function States({ report, worker }) {
  const keys = [
    ...new Set(report?.state_history?.flatMap((row) => Object.keys(row.states || {})) || []),
  ]
  return (
    <section className={card}>
      <h2 className="mb-1 text-base font-semibold"><L>Visitor states</L></h2>
      {worker && (
        <p className="my-3 flex flex-wrap gap-x-4 gap-y-1 text-sm">
          <span>
            <L>Active</L> <b>{number(worker.active)}</b>
          </span>
          <span>
            <L>Inactive</L> <b>{number(worker.inactive)}</b>
          </span>
          <a href="#blocked" className={link}>
            <L>With blocked actions</L> {number(worker.restricted)}
          </a>
        </p>
      )}
      <p className="mb-3 text-xs text-slate-600">
        <L>Last observed activity by visitor within this window.</L>
      </p>
      {report?.states?.length ? (
        <div className="grid gap-3">
          <ul className="grid content-start grid-cols-2 gap-x-4 gap-y-2 text-sm">
            {report.states.map((s, i) => (
              <li className="flex justify-between gap-3" key={s.name}>
                <span className="truncate">
                  <i
                    className="mr-2 inline-block size-2.5 rounded-full"
                    style={{ background: palette[keys.indexOf(s.name) % palette.length] }}
                  />
                  {s.name}
                </span>
                <b>{number(s.visitors)}</b>
              </li>
            ))}
          </ul>
          <div className={frame} aria-label={tr('Visitor state history')}>
            <ResponsiveContainer>
              <AreaChart
                data={report.state_history}
                margin={{ top: 5, right: 5, bottom: 5, left: -22 }}
              >
                <CartesianGrid vertical={false} stroke="var(--color-slate-200)" />
                <XAxis {...axis} dataKey="time" tickFormatter={(v) => wibTime(v, 'short')} />
                <YAxis {...axis} />
                <Tooltip labelFormatter={(v) => wib(v) + ' WIB'} />
                {keys.map((key, i) => (
                  <Area
                    key={key}
                    dataKey={(r) => r.states?.[key] || 0}
                    name={key}
                    stackId="states"
                    fill={palette[i % palette.length]}
                    stroke={palette[i % palette.length]}
                    isAnimationActive={false}
                  />
                ))}
              </AreaChart>
            </ResponsiveContainer>
          </div>
        </div>
      ) : (
        <p className="text-sm text-slate-600"><L>No visitor activity in this window.</L></p>
      )}
    </section>
  )
}

export function Outcomes({ report }) {
  return (
    <section className={card}>
      <h2 className="mb-3 text-base font-semibold"><L>Action outcomes</L></h2>
      {report?.action_outcomes?.length ? (
        <>
          <div className={frame}>
            <ResponsiveContainer>
              <BarChart
                data={report.action_outcomes}
                layout="vertical"
                margin={{ left: 12, right: 12 }}
              >
                <CartesianGrid horizontal={false} stroke="var(--color-slate-200)" />
                <XAxis {...axis} type="number" />
                <YAxis {...axis} type="category" dataKey="name" width={120} />
                <Tooltip />
                <Legend />
                <Bar
                  dataKey="success"
                  onClick={(entry) => {
                    if (entry.payload?.name)
                      location.hash = drill(report, { action: entry.payload.name })
                  }}
                  stackId="outcome"
                  fill="#0f766e"
                  name={tr('Success')}
                  isAnimationActive={false}
                />
                <Bar
                  dataKey="error"
                  onClick={(entry) => {
                    if (entry.payload?.name)
                      location.hash = drill(report, { action: entry.payload.name })
                  }}
                  stackId="outcome"
                  fill="#b91c1c"
                  name={tr('Errors')}
                  isAnimationActive={false}
                />
                <Bar
                  dataKey="rejected"
                  onClick={(entry) => {
                    if (entry.payload?.name)
                      location.hash = drill(report, { action: entry.payload.name })
                  }}
                  stackId="outcome"
                  fill="#b45309"
                  name={tr('Rejected')}
                  isAnimationActive={false}
                />
              </BarChart>
            </ResponsiveContainer>
          </div>
          <ul className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
            {report.action_outcomes.map((r) => (
              <li key={r.name}>
                <a className={link} href={drill(report, { action: r.name })}>
                  {tr('Inspect {{name}}', { name: r.name })}
                </a>
              </li>
            ))}
          </ul>
        </>
      ) : (
        <p className="text-sm text-slate-600"><L>No completed actions in this window.</L></p>
      )}
    </section>
  )
}

function Heatmap({ report, rows }) {
  const max = Math.max(1, ...rows.map((r) => r.p95_ms || 0))
  const cells = new Map(rows.map((r) => [r.weekday + ':' + r.hour, r]))
  return (
    <div className="overflow-auto">
      <div className="grid min-w-[38rem] grid-cols-[2.5rem_repeat(24,minmax(1.2rem,1fr))] gap-1 text-[10px]">
        <span />
        {Array.from({ length: 24 }, (_, h) => (
          <span className="text-center text-slate-600" key={h}>
            {h % 3 === 0 ? h : ''}
          </span>
        ))}
        {['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'].map((day, d) => (
          <Fragment key={day}>
            <span className="py-1 text-slate-600">{tr(day)}</span>
            {Array.from({ length: 24 }, (_, h) => {
              const v = cells.get(d + ':' + h)
              const intensity = v ? Math.min(0.85, 0.12 + (0.73 * v.p95_ms) / max) : 0
              return (
                <a
                  key={h}
                  className="min-h-5 rounded-sm outline-offset-1 focus-visible:outline-2 focus-visible:outline-teal-700"
                  href={v ? drill(report, { weekday: d, hour: h }) : undefined}
                  title={
                    tr(day) +
                    ' ' +
                    h +
                    ':00 · ' +
                    (v ? tr('{{count}} requests · P95 {{latency}}', { count: number(v.count), latency: ms(v.p95_ms) }) : tr('No requests'))
                  }
                  style={{
                    backgroundColor: v
                      ? `color-mix(in srgb, #0f766e ${intensity * 100}%, transparent)`
                      : 'var(--color-slate-100)',
                  }}
                />
              )
            })}
          </Fragment>
        ))}
      </div>
    </div>
  )
}

export function Anomalies({ report }) {
  const anomalies = report?.anomalies || []
  return (
    <section className={card}>
      <h2 className="mb-3 text-base font-semibold"><L>Latency spikes</L></h2>
      <p className="mb-3 max-w-prose text-sm text-slate-600">
        <L>With four or more intervals with positive P95, flag intervals with at least three requests and P95 at least twice the median P95 and 100 ms above it.</L>
        {" "}<a className={link} href="#docs/rates-percentiles-and-anomalies"><L>See the calculation</L></a>
      </p>
      {anomalies.length ? (
        <ul className="divide-y divide-slate-200">
          {anomalies.map((a) => (
            <li className="flex flex-wrap items-center justify-between gap-2 py-2" key={a.bucket}>
              <span>
                {wib(a.time)} WIB · P95 {ms(a.p95_ms)} <L>vs baseline</L> {ms(a.baseline_p95_ms)} ·{' '}
                {tr('{{count}} requests', { count: number(a.requests) })}
              </span>
              <a className={link} href={drill(report, { bucket: a.bucket })}>
                <L>Inspect requests</L>
              </a>
            </li>
          ))}
        </ul>
      ) : (
        <p className="text-sm text-slate-600"><L>No latency spikes detected for this window.</L></p>
      )}
    </section>
  )
}

export function Insights({ report, page }) {
  const features = report?.current?.features || []
  const load = (report?.load || []).filter((r) => r.p95_ms != null)
  if (page === 'anomalies') return <Anomalies report={report} />
  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <section className={card + ' lg:col-span-2'}>
        <h2 className="mb-3 text-base font-semibold"><L>Latency by weekday and hour · WIB</L></h2>
        {report?.heatmap?.length ? (
          <Heatmap report={report} rows={report.heatmap} />
        ) : (
          <p className="text-sm text-slate-600"><L>No requests in this window.</L></p>
        )}
        <p className="mt-2 text-xs text-slate-600">
          <L>Cell color shows P95 latency; hover or focus a cell for request count.</L>
        </p>
      </section>
      <section className={card}>
        <h2 className="mb-3 text-base font-semibold"><L>Latency and load</L></h2>
        {load.length ? (
          <div className={frame}>
            <ResponsiveContainer>
              <ScatterChart margin={{ top: 8, right: 12, bottom: 5, left: 0 }}>
                <CartesianGrid stroke="var(--color-slate-200)" />
                <XAxis {...axis} type="number" dataKey="in_flight" name={tr('In flight')} />
                <YAxis
                  {...axis}
                  type="number"
                  dataKey="p95_ms"
                  name={tr('P95 latency')}
                  tickFormatter={(v) => number(v)}
                />
        <Tooltip formatter={(v, n) => [n === tr('P95 latency') ? ms(v) : number(v), n]} />
                <Scatter
                  onClick={(point) => {
                    if (point.payload)
                      location.hash = drill(report, { bucket: point.payload.bucket })
                  }}
                  data={load}
                  fill="#0f766e"
                />
              </ScatterChart>
            </ResponsiveContainer>
          </div>
        ) : (
          <p className="text-sm text-slate-600">
            <L>Runtime samples are available while the simulator is running.</L>
          </p>
        )}
      </section>
      <section className={card}>
        <h2 className="mb-3 text-base font-semibold"><L>Traffic by feature</L></h2>
        {features.length ? (
          <div className={frame}>
            <ResponsiveContainer>
              <Treemap
                onClick={(node) => {
                  if (node.name) location.hash = drill(report, { feature: node.name })
                }}
                data={features.map((f, i) => ({
                  name: f.name || tr('Other'),
                  size: f.count,
                  fill: palette[i % palette.length],
                }))}
                dataKey="size"
                nameKey="name"
                stroke="var(--color-white)"
                content={({ x, y, width, height, name, size, fill }) =>
                  width > 42 && height > 28 ? (
                    <g>
                      <rect
                        x={x}
                        y={y}
                        width={width}
                        height={height}
                        fill={fill}
                        stroke="var(--color-white)"
                      />
                      <text x={x + 7} y={y + 17} fill="white" fontSize="12">
                        {name}
                      </text>
                      <text x={x + 7} y={y + 32} fill="white" fontSize="11">
                        {number(size)}
                      </text>
                    </g>
                  ) : null
                }
              />
            </ResponsiveContainer>
          </div>
        ) : (
          <p className="text-sm text-slate-600"><L>No feature traffic in this window.</L></p>
        )}
      </section>
    </div>
  )
}
