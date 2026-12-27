import { useState } from 'react'
import {
  CartesianGrid,
  Legend,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import { card, button, Message, ms, number, useRows } from './common'
import { roundedRps, wib } from './metrics'

const ranges = ['1', '5', '15', '60', '360']
const colors = ['var(--color-teal-700)', 'var(--color-blue-700)']

export function Runs({ page }) {
  const [refresh, setRefresh] = useState(0)
  const history = useRows('runs', refresh)
  const runs = history.rows || []
  const [selectedID, setSelectedID] = useState('')
  const [baselineID, setBaselineID] = useState()
  const [minutes, setMinutes] = useState('15')
  const comparing = page === 'compare'
  const selected = runs.find((run) => String(run.id) === String(selectedID)) || runs.at(-1)
  const others = runs.filter((run) => run !== selected)
  const baseline =
    baselineID == null ? others.at(-1) : others.find((run) => String(run.id) === baselineID)
  const reportPath = (run) =>
    comparing && run
      ? 'report?' +
        new URLSearchParams({
          minutes,
          since: run.started_at,
          ...(run.ended_at ? { end: run.ended_at } : {}),
        })
      : ''
  const currentReport = useRows(reportPath(selected), refresh)
  const baseReport = useRows(reportPath(baseline), refresh)
  const baseSeries = baseReport.rows?.series || []
  const chart = (currentReport.rows?.series || []).map((row, index) => ({
    ...row,
    baseline_rps: baseSeries[index]?.rps,
    baseline_p95_ms: baseSeries[index]?.p95_ms,
  }))
  if (!history.rows) return <Message state={history} />
  return (
    <div className={card + ' space-y-6'}>
      <section aria-label="Run history">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
          <h2 className="text-base font-semibold">This dashboard session</h2>
          <button className={button} onClick={() => setRefresh((value) => value + 1)}>
            Refresh
          </button>
        </div>
        {!runs.length ? (
          <p className="py-4 text-slate-600">No runs recorded in this dashboard session.</p>
        ) : (
          !comparing && (
            <div className="overflow-auto">
              <table className="w-full text-left text-sm [&_th]:bg-slate-50 [&_th]:px-3 [&_th]:py-2 [&_td]:border-t [&_td]:border-slate-200 [&_td]:px-3 [&_td]:py-2.5">
                <thead>
                  <tr>
                    <th scope="col">Run</th>
                    <th scope="col">Started</th>
                    <th scope="col">Ended</th>
                    <th scope="col">Lifecycle</th>
                    <th scope="col">State</th>
                  </tr>
                </thead>
                <tbody>
                  {[...runs].reverse().map((run) => (
                    <tr key={run.id} className={selected?.id === run.id ? 'bg-teal-100' : ''}>
                      <td>
                        <button
                          type="button"
                          className="font-medium text-teal-800 underline underline-offset-2"
                          onClick={() => setSelectedID(String(run.id))}
                        >
                          Run {run.id}
                        </button>
                      </td>
                      <td>{wib(run.started_at)} WIB</td>
                      <td>{run.ended_at ? wib(run.ended_at) + ' WIB' : 'In progress'}</td>
                      <td>{run.events?.map((event) => event.label).join(' · ')}</td>
                      <td>{run.state}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )
        )}
      </section>
      {selected && (
        <section aria-label="Run comparison" className="border-t border-slate-200 pt-5">
          {comparing && (
            <>
              <div className="flex flex-wrap items-end gap-3">
                <label className="grid min-w-0 gap-1 text-xs font-medium text-slate-700">
                  Selected run
                  <select
                    className="min-h-10 min-w-0 max-w-full rounded-md border border-slate-300 bg-white px-3 text-sm"
                    value={selected?.id || ''}
                    onChange={(event) => {
                      setSelectedID(event.target.value)
                      setBaselineID(undefined)
                    }}
                  >
                    {runs.map((run) => (
                      <option value={run.id} key={run.id}>
                        Run {run.id} · {wib(run.started_at)}
                      </option>
                    ))}
                  </select>
                </label>
                <label className="grid min-w-0 gap-1 text-xs font-medium text-slate-700">
                  Baseline run
                  <select
                    className="min-h-10 min-w-0 max-w-full rounded-md border border-slate-300 bg-white px-3 text-sm"
                    value={baseline?.id || ''}
                    onChange={(event) => setBaselineID(event.target.value)}
                  >
                    <option value="">No baseline</option>
                    {runs
                      .filter((run) => run.id !== selected.id)
                      .map((run) => (
                        <option value={run.id} key={run.id}>
                          Run {run.id} · {wib(run.started_at)}
                        </option>
                      ))}
                  </select>
                </label>
                <label className="grid min-w-0 gap-1 text-xs font-medium text-slate-700">
                  Window
                  <select
                    className="min-h-10 min-w-0 max-w-full rounded-md border border-slate-300 bg-white px-3 text-sm"
                    value={minutes}
                    onChange={(event) => setMinutes(event.target.value)}
                  >
                    {ranges.map((range) => (
                      <option value={range} key={range}>
                        {range} {range === '1' ? 'minute' : 'minutes'}
                      </option>
                    ))}
                  </select>
                </label>
                <p className="pb-2 text-sm text-slate-600">
                  {baseline
                    ? `Run ${selected.id} against run ${baseline.id}`
                    : `Run ${selected.id}`}
                </p>
              </div>
              {currentReport.rows?.series?.length ? (
                <div className="mt-4 grid gap-5 lg:grid-cols-2">
                  {['rps', 'p95_ms'].map((metric, i) => (
                    <section
                      key={metric}
                      aria-label={
                        metric === 'rps'
                          ? 'Requests per second comparison'
                          : 'P95 latency comparison'
                      }
                    >
                      <h3 className="mb-1 text-sm font-semibold">
                        {metric === 'rps' ? 'Requests per second' : 'P95 latency'}
                      </h3>
                      <ResponsiveContainer width="100%" height={210}>
                        <LineChart data={chart} margin={{ top: 8, right: 8, bottom: 2, left: 0 }}>
                          <CartesianGrid
                            stroke="var(--color-slate-200)"
                            strokeDasharray="3 3"
                            vertical={false}
                          />
                          <XAxis
                            dataKey="time"
                            tickFormatter={(time) => wib(time).slice(11, 16)}
                            tick={{ fontSize: 11 }}
                          />
                          <YAxis allowDecimals={metric !== 'rps'} tick={{ fontSize: 11 }} width={54} />
                          <Tooltip
                            labelFormatter={(time) => wib(time) + ' WIB'}
                            formatter={(value) =>
                              metric === 'p95_ms' ? [ms(value)] : [number(roundedRps(value))]
                            }
                          />
                          <Legend />
                          <Line
                            dataKey={metric}
                            name={'Run ' + selected.id}
                            stroke={colors[0]}
                            strokeWidth={2}
                            dot={{ r: 2 }}
                            connectNulls={false}
                            isAnimationActive={false}
                          />
                          {baseline && (
                            <Line
                              dataKey={metric === 'rps' ? 'baseline_rps' : 'baseline_p95_ms'}
                              name={'Run ' + baseline.id + ' baseline'}
                              stroke={colors[1]}
                              strokeWidth={2}
                              strokeDasharray="5 4"
                              dot={{ r: 2 }}
                              connectNulls={false}
                              isAnimationActive={false}
                            />
                          )}
                        </LineChart>
                      </ResponsiveContainer>
                    </section>
                  ))}
                </div>
              ) : (
                <p className="mt-4 text-slate-600" role="status">
                  {currentReport.error
                    ? 'Run metrics unavailable. Reports retain up to six hours of activity.'
                    : 'Loading run metrics…'}
                </p>
              )}
              {baseline && baseReport.error && (
                <p role="alert">
                  Baseline unavailable. Only the last six hours of requests are retained.
                </p>
              )}
              <p className="mt-3 text-xs text-slate-600">
                Series align at the end of each run. Times on the axis refer to the selected run.
              </p>
            </>
          )}
          <h2 className="mt-4 font-semibold">Run {selected.id} timeline</h2>
          <ol
            className="mt-5 grid gap-2 border-t border-slate-200 pt-3 sm:grid-cols-2 lg:grid-cols-4"
            aria-label="Lifecycle timeline"
          >
            {selected.events?.map((event, index) => (
              <li key={index} className="text-sm">
                <span className="font-medium">{event.label}</span>
                <span className="block text-xs text-slate-600">{wib(event.time)} WIB</span>
              </li>
            ))}
          </ol>
        </section>
      )}
    </div>
  )
}
