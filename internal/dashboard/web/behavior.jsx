import { useState } from 'react'
import { JourneyFlow } from './journeys.jsx'
import { Pause, Play, RefreshCw } from 'lucide-react'
import { wib } from './metrics'
import { Visitor, button, card, link, number, percent, useRows, Message } from './common'

const days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun']
const note = 'text-xs text-slate-600'
const heading = 'mb-3 text-base font-semibold tracking-tight'
const field = 'rounded-md border border-slate-300 bg-white px-2.5 py-2 text-sm text-slate-900'

function useBehavior(filters, refresh, page, configPath, delay) {
  const key = 'sim.funnel.' + configPath
  const [steps, setSteps] = useState(() => {
    try {
      const saved = JSON.parse(localStorage.getItem(key))
      if (Array.isArray(saved) && saved.every((s) => typeof s === 'string')) return saved
    } catch {}
  })
  const q = new URLSearchParams({ ...filters, page })
  if (page === 'preview') q.set('preview', '1')
  if (steps) for (const step of steps.length ? steps : ['']) q.append('step', step)
  const state = useRows('behavior?' + q, refresh, delay)
  function change(next) {
    setSteps(next)
    try {
      localStorage.setItem(key, JSON.stringify(next))
    } catch {}
  }
  return [state, change]
}

function Funnel({ data, change }) {
  const [draft, setDraft] = useState('')
  const { steps, counts, missed } = data.funnel
  const choices = data.actions.map((a) => a.name)
  return (
    <section className={card}>
      <p className="max-w-prose text-slate-600">
        Each session must complete the actions in order. The final step is the goal for Overview and
        Personas. Changes are saved in this browser for this configuration.
        {" "}<a className={link} href="#docs/counting-and-conversion">How conversion is calculated</a>
      </p>
      <form
        className="my-4 flex flex-wrap gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          if (draft.trim()) change([...(steps || []), draft.trim()])
          setDraft('')
        }}
      >
        <label className="sr-only" htmlFor="funnel-action">
          Action name
        </label>
        <input
          id="funnel-action"
          className={field + ' min-w-0 basis-full sm:flex-1'}
          list="behavior-actions"
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          placeholder="Choose or type an action"
        />
        <button className={button} disabled={!draft.trim()}>
          Add step
        </button>
        <datalist id="behavior-actions">
          {choices.map((a) => (
            <option key={a} value={a} />
          ))}
        </datalist>
        <button type="button" className={button} onClick={() => change(null)}>
          Use suggested path
        </button>
      </form>
      {steps?.length ? (
        <ol className="divide-y divide-slate-200">
          {steps.map((action, i) => {
            const prior = i ? counts[i - 1] : data.session_count
            return (
              <li key={i} className="py-3">
                <div className="flex items-center gap-3">
                  <strong className="mr-auto">
                    {i + 1}. {action}
                  </strong>
                  <span>{number(counts[i])} sessions</span>
                  <button
                    type="button"
                    className={link}
                    aria-label={'Remove step ' + (i + 1)}
                    onClick={() => change(steps.filter((_, n) => n !== i))}
                  >
                    Remove
                  </button>
                </div>
                <div className="my-2 h-2 rounded bg-slate-100">
                  <div
                    className="h-full rounded bg-teal-700"
                    style={{ width: (100 * counts[i]) / Math.max(1, data.session_count) + '%' }}
                  />
                </div>
                {prior > counts[i] && (
                  <details>
                    <summary className="cursor-pointer text-teal-800">
                      {number(prior - counts[i])} sessions missed this step · inspect examples
                    </summary>
                    <ul className="mt-2 space-y-1">
                      {missed[i].map((x) => (
                        <li key={x.user_id + '-' + x.session_id}>
                          Visitor <Visitor id={x.user_id} /> · Session {x.session_id} · {x.reason}
                        </li>
                      ))}
                    </ul>
                  </details>
                )}
              </li>
            )
          })}
        </ol>
      ) : (
        <p className={note}>Add an action to start a funnel.</p>
      )}
    </section>
  )
}

function Heatmap({ rows = [] }) {
  const max = Math.max(1, ...rows.flat().map((x) => x.count))
  return (
    <div
      className="mt-3 overflow-x-auto"
      tabIndex={0}
      aria-label="Activity counts by simulated weekday and hour"
    >
      <table className="min-w-[44rem] w-full border-separate border-spacing-1 text-center text-[11px]">
        <thead>
          <tr>
            <th className="text-left font-medium text-slate-600">Day</th>
            {Array.from({ length: 24 }, (_, h) => (
              <th key={h} className="font-normal text-slate-600">
                {h % 3 === 0 ? String(h).padStart(2, '0') : ''}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {days.map((day, d) => (
            <tr key={day}>
              <th scope="row" className="pr-2 text-left font-medium">
                {day}
              </th>
              {Array.from({ length: 24 }, (_, h) => {
                const cell = rows[d]?.[h] || { count: 0, requests: 0, avg_ms: null }
                return (
                  <td
                    key={h}
                    title={`${day} ${String(h).padStart(2, '0')}:00 · ${cell.count} actions${cell.avg_ms == null ? '' : ` · ${number(cell.avg_ms)} ms avg request latency`}`}
                    className="h-7 min-w-5 rounded-sm text-slate-950"
                    style={{
                      backgroundColor: `rgba(13, 148, 136, ${cell.count ? 0.12 + (0.72 * cell.count) / max : 0.045})`,
                    }}
                  >
                    {cell.count || ''}
                  </td>
                )
              })}
            </tr>
          ))}
        </tbody>
      </table>
      <p className={note + ' mt-2'}>
        Cell color shows actions. Hover a cell for its count and average request latency.
      </p>
    </div>
  )
}

function Histogram({ values, label, unit = '' }) {
  if (!values?.length) return <p className={note}>No sessions in this window.</p>
  const max = values.reduce((a, b) => Math.max(a, b), 0)
  const width = Math.max(1, Math.ceil((max + 1) / 8))
  const bins = Array.from({ length: Math.floor(max / width) + 1 }, (_, i) => ({
    from: i * width,
    to: Math.min(max, (i + 1) * width - 1),
    count: 0,
  }))
  values.forEach((v) => {
    const i = Math.floor(v / width)
    bins[i].count++
  })
  const peak = Math.max(1, ...bins.map((b) => b.count))
  return (
    <div
      className="mt-3 grid grid-cols-8 items-end gap-2"
      role="img"
      aria-label={`${label} histogram`}
    >
      {bins.map((b, i) => (
        <div key={i} className="min-w-0 text-center">
          <div className="flex h-24 items-end">
            <div
              title={`${b.count} sessions`}
              className="w-full rounded-t bg-teal-700"
              style={{ height: `${(b.count / peak) * 100}%` }}
            />
          </div>
          <div className="mt-1 truncate text-[10px] text-slate-600">
            {b.from}
            {unit}
            {b.to !== b.from ? `–${b.to}` : ''}
          </div>
          <div className="text-[10px] tabular-nums">{b.count}</div>
        </div>
      ))}
    </div>
  )
}

export function Behavior({ page, filters, refresh, configPath }) {
  const [seconds, interval] = useState(10)
  const [paused, pause] = useState(false)
  const [manual, reload] = useState(0)
  const journeys = page === 'journeys'
  const [state, change] = useBehavior(
    filters,
    refresh + manual,
    page,
    configPath,
    journeys ? (paused ? 0 : seconds * 1000) : undefined,
  )
  const data = state.rows
  if (!data && !journeys)
    return (
      <section className={card}>
        <Message state={state} />
      </section>
    )
  if (page === 'funnels') return <Funnel data={data} change={change} />
  if (page === 'personas')
    return (
      <section className={card}>
        <h2 className={heading}>Persona outcomes</h2>
        <p className={note}>
          Goal path ·{' '}
          <a href="#funnels" className={link}>
            {data.funnel.steps?.join(' → ') || 'Choose a path'}
          </a>
        </p>
        <div className="mt-3 overflow-auto">
          <table className="w-full text-left text-sm [&_td]:py-2 [&_th]:border-b [&_th]:pb-2 [&_th]:text-xs [&_th]:font-medium [&_th]:text-slate-600">
            <thead>
              <tr>
                <th>Persona</th>
                <th className="text-right">Sessions</th>
                <th className="text-right">Actions</th>
                <th className="text-right">Goal sessions</th>
                <th className="text-right">Goal rate</th>
              </tr>
            </thead>
            <tbody>
              {data.personas.map((p) => (
                <tr key={p.persona}>
                  <th className="font-medium">{p.persona || 'Unassigned'}</th>
                  <td className="text-right tabular-nums">{number(p.sessions)}</td>
                  <td className="text-right tabular-nums">{number(p.actions)}</td>
                  <td className="text-right tabular-nums">{number(p.goals)}</td>
                  <td className="text-right tabular-nums">
                    {p.sessions ? percent(p.goals / p.sessions) : '-'}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {!data.personas.length && (
            <p className="py-3 text-sm text-slate-600">No persona sessions in this window.</p>
          )}
        </div>
      </section>
    )
  if (page === 'patterns')
    return (
      <section className={card}>
        <h2 className={heading}>Activity by simulated weekday and hour</h2>
        <Heatmap rows={data.activity} />
        <div className="mt-5 grid gap-5 border-t border-slate-200 pt-4 lg:grid-cols-2">
          <div>
            <h3 className="text-sm font-semibold">Average request latency by hour</h3>
            <div className="mt-2 grid grid-cols-12 gap-1">
              {Array.from({ length: 24 }, (_, h) => {
                const vals = data.activity.map((day) => day[h])
                const count = vals.reduce((n, v) => n + v.requests, 0)
                const avg = count
                  ? vals.reduce((n, v) => n + v.avg_ms * v.requests, 0) / count
                  : null
                return (
                  <div
                    key={h}
                    className="text-center"
                    title={`${String(h).padStart(2, '0')}:00 · ${avg == null ? 'no requests' : number(avg) + ' ms'}`}
                  >
                    <div className="flex h-16 items-end">
                      <div
                        className="w-full rounded-t bg-blue-700"
                        style={{
                          height:
                            avg == null
                              ? '2px'
                              : `${Math.max(4, Math.min(100, (avg / Math.max(1, ...data.activity.flatMap((d) => d.map((x) => x.avg_ms || 0)))) * 100))}%`,
                        }}
                      />
                    </div>
                    <span className="text-[9px] text-slate-600">{h % 3 === 0 ? h : ''}</span>
                  </div>
                )
              })}
            </div>
          </div>
          <div>
            <h3 className="text-sm font-semibold">Traffic by action</h3>
            <ul className="mt-2 divide-y divide-slate-200">
              {data.actions.slice(0, 8).map((a) => (
                <li key={a.name} className="flex justify-between gap-3 py-1.5 text-sm">
                  <span className="min-w-0 break-all">{a.name}</span>
                  <span className="tabular-nums">{number(a.count)}</span>
                </li>
              ))}
            </ul>
          </div>
        </div>
      </section>
    )
  return (
    <div className="grid gap-4">
      <section className={card}>
        <header className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="text-base font-semibold">Session paths</h2>
            <p className={note}>
              {data &&
                (data.sessions_truncated
                  ? 'Latest 5,000 of ' + number(data.session_count)
                  : number(data.sessions.length))}{' '}
              {data && 'sessions · '}
              {paused && 'Paused · '}
              {state.updated && 'Updated ' + wib(state.updated).slice(11) + ' WIB'}
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <select
              className={field}
              aria-label="Refresh interval"
              value={seconds}
              onChange={(e) => interval(+e.target.value)}
            >
              {[5, 10, 30, 60].map((n) => (
                <option key={n} value={n}>
                  Every {n}s
                </option>
              ))}
            </select>
            <button
              className={button}
              onClick={() => {
                pause(!paused)
                if (paused) reload((n) => n + 1)
              }}
            >
              {paused ? <Play size={15} /> : <Pause size={15} />}
              {paused ? 'Resume' : 'Pause'}
            </button>
            <button
              className={button}
              aria-label="Refresh journeys"
              title="Refresh journeys"
              disabled={state.loading}
              onClick={() => reload((n) => n + 1)}
            >
              <RefreshCw size={16} className={state.loading ? 'motion-safe:animate-spin' : ''} />
            </button>
          </div>
        </header>
        {state.error && data && (
          <p role="alert" className="mt-2 text-red-800">
            Refresh failed. Showing the last snapshot. Try Refresh.
          </p>
        )}
        {data ? <JourneyFlow sessions={data.sessions} /> : <Message state={state} />}
      </section>
      {data && (
        <section className={card}>
          <h2 className={heading}>Session length</h2>
          <Histogram values={data.session_minutes} label="Session length in minutes" unit="m" />
          <h3 className="mt-5 text-sm font-semibold">Actions per session</h3>
          <Histogram values={data.actions_per_session} label="Actions per session" />
        </section>
      )}
    </div>
  )
}

export function FunnelPreview({ filters, refresh, configPath }) {
  const [state] = useBehavior(filters, refresh, 'preview', configPath)
  const funnel = state.rows?.funnel
  return (
    <section className={card}>
      <header className="mb-3 flex flex-wrap justify-between gap-2">
        <h2 className="text-base font-semibold">Goal path</h2>
        <a className={link} href="#funnels">
          Edit funnel
        </a>
      </header>
      {!funnel ? (
        <Message state={state} />
      ) : !funnel.steps?.length ? (
        <p className={note}>Choose an action in Conversion funnels.</p>
      ) : (
        <ol className="space-y-3">
          {funnel.steps.map((name, i) => (
            <li key={i}>
              <div className="mb-1 flex justify-between gap-3">
                <span>{name}</span>
                <b>{number(funnel.counts[i])} sessions</b>
              </div>
              <div className="h-2 rounded bg-slate-100">
                <div
                  className="h-full rounded bg-teal-700"
                  style={{ width: (100 * funnel.counts[i]) / Math.max(1, funnel.counts[0]) + '%' }}
                />
              </div>
            </li>
          ))}
        </ol>
      )}
    </section>
  )
}
