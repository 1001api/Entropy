import { useEffect, useRef, useState } from 'react'
import { Activity, X } from 'lucide-react'
import { button, card, link, number, Message, Summary, useRows } from './common'
import { dateTime, wib } from './metrics'

const muted = 'text-xs text-slate-600'
const tone = {
  Paused: 'text-amber-800',
  Stopped: 'text-slate-600',
  Active: 'text-teal-800',
  Quiet: 'text-blue-700',
  Delayed: 'text-amber-800',
  Stalled: 'text-red-800',
  Exhausted: 'text-slate-600',
}
const sorted = (obj) => Object.entries(obj).sort((a, b) => b[1] - a[1])
const rangeLabel = (m) => (m < 60 ? m + 'm' : m / 60 + 'h')
const shortTime = (t) => wib(t).slice(11)
function duration(ms) {
  const s = Math.max(0, Math.ceil(ms / 1000))
  return s >= 3600
    ? Math.floor(s / 3600) + 'h ' + (Math.floor(s / 60) % 60) + 'm'
    : (s >= 60 ? Math.floor(s / 60) + 'm ' : '') + (s % 60) + 's'
}

export function Inspector({ id }) {
  const data = useRows('users/' + id, null, 5000)
  const u = data.rows
  if (!u || data.error) return <Message state={data} />
  const d = u.decision
  if (!d) return <p className={muted}>No active schedule for this visitor.</p>
  return (
    <section className="space-y-3 rounded-xl bg-slate-50 p-4">
      <h3 className="font-semibold">Decision inspector · #{id}</h3>
      <p>
        {u.persona || 'No persona'} · {d.routine} · {u.phase}
      </p>
      <p>
        {u.reason || 'No recorded reason'}
        {d.goal && <b> · Goal {d.goal}</b>}
      </p>
      {u.virtual_due && (
        <p className={muted}>
          Due {wib(u.due)} WIB
          <br />
          Simulation {dateTime(u.virtual_due, u.timezone)} {u.timezone} · {u.next_routine}
          <br />
          Next check · {u.next_check}
        </p>
      )}
      <dl className="grid grid-cols-3 gap-2">
        {['engagement', 'fatigue', 'frustration', 'habit', 'satisfaction'].map((k) => (
          <div key={k}>
            <dt className={muted + ' capitalize'}>{k}</dt>
            <dd className="text-lg">{number(d[k])}</dd>
          </div>
        ))}
      </dl>
      {d.rewards && (
        <>
          <h4 className="font-semibold">Learned category multipliers</h4>
          {sorted(d.rewards).map(([category, reward]) => (
            <div key={category} className="flex justify-between gap-3">
              <span>{category}</span>
              <b>{number(Math.exp(reward))}×</b>
            </div>
          ))}
        </>
      )}
      <h4 className="font-semibold">Action probabilities</h4>
      <p className={muted}>
        If choosing freely now, before authentication. Sleep, routines, pending actions and
        sequences can override this draw.
        {" "}<a className={link} href="#docs/action-probabilities" target="_blank" rel="noopener">How probabilities work</a>
      </p>
      {sorted(d.weights).map(([k, v]) => (
        <div key={k}>
          <div className="flex justify-between gap-3">
            <span>{k}</span>
            <b>{v < 0.001 ? '<0.1' : (v * 100).toFixed(1)}%</b>
          </div>
          <div className="mt-1 h-1 rounded-full bg-slate-200">
            <div style={{ width: v * 100 + '%' }} className="h-full rounded-full bg-teal-700" />
          </div>
        </div>
      ))}
      {!!Object.keys(d.unavailable).length && (
        <h4 className="font-semibold">Unavailable actions</h4>
      )}
      {Object.entries(d.unavailable).map(([k, v]) => (
        <div key={k} className="flex justify-between gap-2">
          <span>{k}</span>
          <span className="text-right text-slate-600">{v}</span>
        </div>
      ))}
      <a className={link + ' inline-block'} href={'#users/' + id + '/events'}>
        Visitor history
      </a>
    </section>
  )
}

function Timeline({ data, minutes, frozen }) {
  const [focus, setFocus] = useState(null)
  const now = Date.parse(data.now)
  const past = Math.min(minutes, 360) * 60000
  const ahead = minutes * 60000
  const peak = Math.max(1, ...data.past, ...data.future)
  const bins = [...data.past, ...data.future].map((count, i) => {
    const width = (i < 15 ? past : ahead) / 15
    const start = now + (i - 15) * width
    return {
      count,
      label:
        shortTime(start) +
        ' – ' +
        shortTime(start + width) +
        ' WIB · ' +
        count +
        (i < 15 ? ' recorded' : ' scheduled'),
    }
  })
  return (
    <div className="space-y-2">
      <div className="flex justify-between gap-2 text-xs font-medium">
        <span className="text-teal-800">Recorded · {rangeLabel(past / 60000)}</span>
        <span>{frozen ? 'Snapshot' : 'Now'}</span>
        <span className="text-blue-700">Scheduled · {rangeLabel(minutes)}</span>
      </div>
      <div className="relative flex h-24 items-end border-b border-slate-200 bg-linear-to-t from-slate-50 to-transparent before:absolute before:inset-y-0 before:left-1/2 before:border-l before:border-slate-300">
        {bins.map(({ count, label }, i) => (
          <button
            key={i}
            aria-label={label}
            onFocus={() => setFocus(i)}
            onBlur={() => setFocus(null)}
            onMouseEnter={() => setFocus(i)}
            onMouseLeave={() => setFocus(null)}
            onClick={() => setFocus(i)}
            className="flex h-full flex-1 cursor-pointer items-end px-px hover:bg-slate-100 focus:bg-slate-100 sm:px-0.5"
          >
            <span
              className={'w-full rounded-t-sm ' + (i < 15 ? 'bg-teal-700' : 'text-blue-700')}
              style={{
                height: count ? Math.max(4, (count / peak) * 100) + '%' : '2px',
                opacity: count ? 1 : 0.18,
                backgroundImage:
                  i >= 15
                    ? 'repeating-linear-gradient(135deg,currentColor 0 3px,transparent 3px 5px)'
                    : undefined,
              }}
            />
          </button>
        ))}
      </div>
      <div className={'flex justify-between ' + muted}>
        <span>{shortTime(now - past)}</span>
        <span>{shortTime(now)} WIB</span>
        <span>
          {minutes === 1440 ? '+1d ' : ''}
          {shortTime(now + ahead)}
        </span>
      </div>
      <p className={muted}>
        {focus === null
          ? 'Wall time · Recorded since opening this world. Each scheduled visitor contributes one upcoming decision. Requests may vary.'
          : bins[focus].label}
      </p>
    </div>
  )
}

export function Schedule({ path, runState, refresh }) {
  const [minutes, range] = useState(60)
  const [persona, group] = useState('*')
  const [state, filter] = useState('')
  const [offset, page] = useState(0)
  const [expanded, expand] = useState(false)
  const [id, select] = useState(null)
  const dialog = useRef(null)
  const [clock, tick] = useState(Date.now)
  useEffect(() => {
    if (runState !== 'running') return
    const t = setInterval(() => tick(Date.now()), 1000)
    return () => clearInterval(t)
  }, [runState])
  const query = new URLSearchParams({ minutes, offset, state, current: path })
  if (persona !== '*') query.set('persona', persona)
  const result = useRows('schedule?' + query, runState + refresh, runState === 'running' ? 3000 : 15000)
  const d = result.rows
  if (!d || result.error)
    return (
      <div className={card}>
        <Message state={result} />
      </div>
    )
  const empty = d.status === 'Unstarted'
  const frozen = empty || d.status === 'Frozen'
  const status = frozen ? (runState === 'paused' ? 'Paused' : 'Stopped') : d.status
  const now = Date.parse(d.now) + (frozen ? 0 : Math.max(0, clock - result.updated))
  const remaining = Date.parse(d.next?.due) - now
  function inspect(n) {
    select(n)
    dialog.current.showModal()
  }
  const chooseState = (s) => {
    filter(s)
    page(0)
  }
  return (
    <section className={card + ' space-y-4'} aria-label="Decision schedule">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <h2 className={'flex items-center gap-2 text-lg font-semibold ' + tone[status]}>
              <Activity size={19} />
              {status}
            </h2>
            {d.next && (
              <button className={link} onClick={() => inspect(d.next.id)}>
                #{d.next.id} · {frozen
                  ? duration(remaining) + ' remaining at ' + (status === 'Paused' ? 'pause' : 'stop')
                  : (remaining > 0 ? 'Next decision in ' + duration(remaining) : 'Decision due') +
                    ' · ' + shortTime(d.next.due) + ' WIB'}
              </button>
            )}
          </div>
          <p className={muted + ' mt-1'}>
            {empty ? 'Choose Start to load the visitor schedule.' : (
              <>
                {number(d.total)} visitors · {frozen
                  ? 'Snapshot ' + wib(d.now) + ' WIB'
                  : d.overdue + ' overdue'} ·{' '}
                {d.last
                  ? 'Last decision ' + (frozen ? wib(d.last) + ' WIB' : duration(now - Date.parse(d.last)) + ' ago')
                  : 'No recorded decisions'}
              </>
            )}
          </p>
        </div>
        <div
          className="flex rounded-lg bg-slate-100 p-1"
          role="group"
          aria-label="Schedule horizon"
        >
          {[15, 60, 360, 1440].map((m, i) => (
            <button
              key={m}
              aria-pressed={m === minutes}
              onClick={() => range(m)}
              className="cursor-pointer rounded-md px-3 py-1.5 text-xs font-semibold aria-pressed:bg-white aria-pressed:text-teal-800 aria-pressed:shadow-sm"
            >
              {['15m', '1h', '6h', '24h'][i]}
            </button>
          ))}
        </div>
      </header>
      {d.status === 'Quiet' && (
        <p className={muted}>
          Waiting for {d.next.persona || 'visitor'} #{d.next.id} · {d.next.state} · {d.next.check}
        </p>
      )}
      {d.status === 'Exhausted' && <p>No visitor has a scheduled decision.</p>}
      {d.status === 'Stalled' && (
        <p role="alert">
          A decision is at least 30 seconds late and no decision has completed in 30 seconds. Check
          worker activity.
        </p>
      )}
      {empty ? (
        <div className="grid h-24 place-items-center rounded-lg bg-slate-50 text-sm text-slate-600">
          No schedule loaded
        </div>
      ) : (
        <Timeline data={d} minutes={minutes} frozen={frozen} />
      )}
      <details
        open={expanded}
        onToggle={(e) => expand(e.currentTarget.open)}
        className="group border-t border-slate-200 pt-2"
      >
        <Summary
          meta={
            (persona !== '*' ? (persona || 'No persona') + ' · ' : '') +
            sorted(d.states)
              .slice(0, 3)
              .map(([s, n]) => s + ' ' + n)
              .join(' · ')
          }
        >
          Population &amp; upcoming decisions
        </Summary>
        <div className="my-3 flex flex-wrap items-center gap-2">
          <select
            aria-label="Schedule persona"
            className={button}
            value={persona}
            onChange={(e) => {
              group(e.target.value)
              chooseState('')
            }}
          >
            <option value="*">All personas</option>
            {sorted(d.personas).map(([p, n]) => (
              <option key={p} value={p}>
                {p || 'No persona'} ({n})
              </option>
            ))}
          </select>
          {['', ...new Set([...Object.keys(d.states), ...(state ? [state] : [])])].map((s) => (
            <button
              key={s}
              aria-pressed={s === state}
              className={button + ' aria-pressed:bg-teal-100 aria-pressed:text-teal-900'}
              onClick={() => chooseState(s)}
            >
              {s || 'All states'} {s ? d.states[s] || 0 : ''}
            </button>
          ))}
        </div>
        {d.rows.map((a) => (
          <button
            key={a.id}
            onClick={() => inspect(a.id)}
            className="grid w-full cursor-pointer grid-cols-2 gap-2 border-t border-slate-200 px-2 py-3 text-left hover:bg-slate-50 lg:grid-cols-[1fr_1fr_1fr_1.5fr]"
          >
            <span className={link}>
              #{a.id} · {a.persona || 'No persona'}
            </span>
            <span>{a.state}</span>
            <span>
              {a.reason || '—'}
              <small className="block text-slate-600">{a.check}</small>
            </span>
            <span className="text-right">
              {!a.due ? '—' : frozen ? duration(Date.parse(a.due) - now) + ' remaining' : wib(a.due) + ' WIB'}
            </span>
          </button>
        ))}
        <div className="mt-3 flex flex-wrap items-center justify-end gap-2">
          <span className={muted}>{d.matches} visitors</span>
          <button className={button} disabled={!offset} onClick={() => page(offset - 10)}>
            Previous
          </button>
          <button
            className={button}
            disabled={offset + 10 >= d.matches}
            onClick={() => page(offset + 10)}
          >
            Next
          </button>
        </div>
      </details>
      <dialog
        ref={dialog}
        onClose={() => select(null)}
        className="m-auto max-h-[90dvh] w-[min(30rem,94vw)] rounded-2xl bg-white p-4 text-slate-900 backdrop:bg-black/60"
        aria-label="Visitor decision"
      >
        <button className={button + ' mb-2 ml-auto flex!'} onClick={() => dialog.current.close()}>
          <X size={15} /> Close
        </button>
        {id && <Inspector key={id} id={id} />}
      </dialog>
    </section>
  )
}
