import { Inspector as DecisionInspector } from "./schedule"
import { useEffect, useRef, useState } from 'react'
import {
  ArrowLeft,
  ArrowRight,
  Check,
  ChevronRight,
  Copy,
  Download,
  Pause,
  Play,
  Radio,
  RefreshCw,
  Search,
  X,
} from 'lucide-react'
import { L, button, card, link, title, number, ms, useRows, Message, Summary, tr } from './common'
import { roundedRps, wib, wibTime } from './metrics'

const controls = 'flex flex-wrap items-center gap-2'
const action = 'cursor-pointer font-medium text-teal-800 hover:underline underline-offset-4'
const muted = 'text-xs text-slate-600'
const field = 'min-w-0 max-w-full rounded-md border border-slate-300 bg-white px-3 py-2'
const fail = 'text-red-800',
  warn = 'text-amber-800',
  good = 'text-teal-800'
const seconds = (n) =>
  n < 1000
    ? ms(Math.round(n * 10) / 10)
    : n < 60000
      ? number(Math.round(n / 100) / 10) + ' s'
      : Math.floor(n / 60000) + 'm ' + (Math.floor(n / 1000) % 60) + 's'
const relative = (t, end) => {
  const delta = Date.parse(t) - Date.parse(end)
  return Math.abs(delta) < 1000 ? tr('Now') : delta > 0 ? tr('In {{duration}}', { duration: seconds(delta) }) : tr('{{duration}} ago', { duration: seconds(-delta) })
}
const eventKey = (e) => e.user_id + '-' + e.generation
const failed = (e) => e.failed || e.requests?.some((r) => r.failed)
const rejected = (e) => e.rejected || e.requests?.some((r) => r.rejected)
const tone = (e) =>
  failed(e) ? fail : rejected(e) ? warn : e.outcome === 'success' ? good : 'text-slate-600'
const person = (id) => ({ type: 'Visitor', user_id: id })
const session = (e) => ({ type: 'Session', user_id: e.user_id, session_id: e.session_id })
const event = (e) => ({
  type: 'Event',
  user_id: e.user_id,
  session_id: e.session_id,
  generation: e.generation,
  record: e,
})

function State({ value }) {
  const color = ['Active', 'Completed', 'Live'].includes(value)
    ? good
    : ['Restricted', 'Interrupted'].includes(value)
      ? warn
      : 'text-slate-600'
  return (
    <span className={'inline-flex items-center gap-2 font-medium ' + color}>
      <span className="size-2 rounded-full bg-current" />
      {tr(value)}
    </span>
  )
}

function Traffic({ data, live, minutes = 1 }) {
  const [hover, set] = useState()
  if (!data?.bins) return null
  const bins = data.bins
  const peak = Math.max(...bins.map((b) => b.Total))
  const sum = (k) => bins.reduce((n, b) => n + b[k], 0)
  const time = (i) => wibTime(Date.parse(data.end) - (60 - i) * minutes * 1000)
  const point = bins[hover]
  return (
    <figure
      className="space-y-2 pb-2"
      aria-label={tr(live ? 'HTTP requests per second' : 'Filtered events over time')}
    >
      <figcaption className="flex flex-wrap items-baseline gap-x-5 gap-y-1">
        <strong className="text-xl">
          {tr('{{count}} {{kind}}', { count: number(sum('Total')), kind: tr(live ? 'requests' : 'events') })}
        </strong>
        {live && <span>{tr('{{count}} req/s avg', { count: number(roundedRps(sum('Total') / 60)) })}</span>}
        <span className={good}>
          {tr('{{count}} {{kind}}', { count: number(sum('Total') - sum('Errors') - sum('Rejected')), kind: tr(live ? 'successful' : 'other') })}
        </span>
        <span className={warn}>{tr('{{count}} rejected', { count: number(sum('Rejected')) })}</span>
        <span className={fail}>{tr('{{count}} errors', { count: number(sum('Errors')) })}</span>
        <span className={muted + ' ml-auto'}>
          {point
            ? time(hover) +
              tr(' · {{total}} total · {{errors}} errors · {{rejected}} rejected', { total: point.Total, errors: point.Errors, rejected: point.Rejected })
            : tr('Peak {{count}} / {{seconds}}s', { count: number(peak), seconds: minutes })}
        </span>
      </figcaption>
      <div
        className="flex h-20 items-end border-b border-slate-300"
        tabIndex={0}
        aria-label={tr('Use arrow keys to inspect intervals')}
        onKeyDown={(e) => {
          if (['ArrowLeft', 'ArrowRight'].includes(e.key)) {
            e.preventDefault()
            set(Math.min(59, Math.max(0, (hover ?? 59) + (e.key === 'ArrowLeft' ? -1 : 1))))
          }
        }}
        onBlur={() => set()}
        onMouseLeave={() => set()}
      >
        {!peak ? (
          <p className={muted + ' m-auto'}>
            {tr('No {{kind}} in this time range', { kind: tr(live ? 'requests' : 'matching events') })}
          </p>
        ) : (
          bins.map((b, i) => (
            <div
              key={i}
              className={
                'flex h-full flex-1 flex-col-reverse px-px ' + (i === hover ? 'bg-slate-100' : '')
              }
              onMouseEnter={() => set(i)}
            >
              <div
                className="bg-teal-600"
                style={{ height: (100 * (b.Total - b.Errors - b.Rejected)) / peak + '%' }}
              />
              <div className="bg-amber-600" style={{ height: (100 * b.Rejected) / peak + '%' }} />
              <div
                className="rounded-t-sm bg-red-700"
                style={{ height: (100 * b.Errors) / peak + '%' }}
              />
            </div>
          ))
        )}
      </div>
      <div className={muted + ' flex justify-between'}>
        <span>{time(0)} WIB</span>
        <span>{minutes === 1 ? <L>Last 60 seconds</L> : tr('{{count}} minutes', { count: minutes })}</span>
        <span>{time(60)}</span>
      </div>
    </figure>
  )
}

function Result({ e }) {
  return (
    <span className={'font-medium ' + tone(e)}>
      {e.status || ''} {e.outcome === e.action ? '—' : e.outcome?.replaceAll('_', ' ')}
    </span>
  )
}

function Latency({ e }) {
  return (
    <span className="inline-flex items-center justify-end gap-2 whitespace-nowrap">
      {e.duration_ms > 0 && (
        <span className="hidden h-1.5 w-12 rounded bg-slate-200 lg:block" title={tr('Scale up to 1 second')}>
          <span
            className={
              'block h-full rounded ' + (e.duration_ms >= 1000 ? 'bg-amber-600' : 'bg-teal-600')
            }
            style={{ width: Math.min(100, Math.max(3, e.duration_ms / 10)) + '%' }}
          />
        </span>
      )}
      {seconds(e.duration_ms)}
    </span>
  )
}

function Events({ rows, open, end, live }) {
  return (
    <div className="divide-y divide-slate-200">
      <div className="event-line bg-slate-50 font-medium text-slate-600">
        <span><L>Time · WIB</L></span>
        <span><L>Visitor</L></span>
        <span><L>Action / endpoint</L></span>
        <span><L>Outcome</L></span>
        <span className="text-right"><L>Duration</L></span>
      </div>
      {rows.map((e) => (
        <div
          key={eventKey(e)}
          className={
            'event-line relative hover:bg-slate-50 focus-within:bg-slate-50 ' + (live ? 'arrival' : '')
          }
        >
          <span title={wib(e.wall)}>
            {wibTime(e.wall)}
            <small className={'block ' + muted}>{relative(e.wall, end)}</small>
          </span>
          <button
            className={action + ' relative z-10 justify-self-start'}
            onClick={() => open(person(e.user_id))}
          >
            #{e.user_id}
          </button>
          <button
            className="cursor-pointer text-left font-semibold after:absolute after:inset-0"
            onClick={() => open(event(e))}
          >
            {e.action}
            <span className={'block font-normal ' + muted}>
              {e.requests?.length
                ? e.requests.length + ' parallel requests'
                : [e.method, e.endpoint].filter(Boolean).join(' ') || e.activity}
            </span>
          </button>
          <Result e={e} />
          <Latency e={e} />
        </div>
      ))}
    </div>
  )
}

function Journey({ rows, open }) {
  const start = Date.parse(rows[0].wall) - rows[0].duration_ms
  const span = Math.max(1, Date.parse(rows.at(-1).wall) - start)
  return (
    <div>
      <p className={muted + ' mb-3'}>
        {tr('Wall time · {{duration}} on this page. Gaps include scheduled waits and worker delays.', { duration: seconds(span) })}
      </p>
      {rows.map((e, i) => {
        const offset = Math.max(0, Date.parse(e.wall) - start - e.duration_ms)
        const gap = i ? offset + start - Date.parse(rows[i - 1].wall) : 0
        return (
          <div key={eventKey(e)} className="border-t border-slate-200 py-3">
            {gap > 0 && <p className={muted + ' mb-1'}>{tr('{{duration}} between actions', { duration: seconds(gap) })}</p>}
            <button
              className="w-full cursor-pointer text-left hover:bg-slate-50"
              onClick={() => open(event(e))}
            >
              <span className={controls}>
                <span className={muted}>{wibTime(e.wall)}</span>
                <b className={action}>{e.action}</b>
                <Result e={e} />
                <span className="ml-auto">{seconds(e.duration_ms)}</span>
              </span>
              <span className="mt-2 block h-2 bg-slate-100">
                <span
                  className={'block h-full min-w-px bg-current ' + tone(e)}
                  style={{
                    marginLeft: Math.min(99.7, (offset / span) * 100) + '%',
                    width: Math.min(100, (100 * e.duration_ms) / span) + '%',
                  }}
                />
              </span>
            </button>
            {e.requests?.map((r, j) => (
              <div className="mt-2 pl-4 text-xs" key={j}>
                {r.method} {r.endpoint} <Result e={r} /> · {seconds(r.duration_ms)}
                <div
                  className={'mt-1 h-1 bg-current ' + tone(r)}
                  style={{
                    width: Math.max(0.4, (100 * r.duration_ms) / Math.max(1, e.duration_ms)) + '%',
                  }}
                />
              </div>
            ))}
          </div>
        )
      })}
    </div>
  )
}

function Pager({ offset, move, more, loading }) {
  return (
    (more || offset > 0) && (
      <div className={controls + ' mt-4 justify-end'}>
        <button className={button} disabled={!offset || loading} onClick={() => move(offset - 20)}>
          <L>Previous</L>
        </button>
        Page {offset / 20 + 1}
        <button className={button} disabled={!more || loading} onClick={() => move(offset + 20)}>
          <L>Next</L>
        </button>
      </div>
    )
  )
}

function DownloadPage({ rows, name }) {
  const [url, set] = useState()
  useEffect(() => {
    if (!rows?.length) return
    const href = URL.createObjectURL(
      new Blob([JSON.stringify(rows, null, 2)], { type: 'application/json' }),
    )
    set(href)
    return () => URL.revokeObjectURL(href)
  }, [rows])
  return (
    !!rows?.length && (
      <a className={button} href={url} download={'entropy-' + name + '.json'}>
        <Download size={15} /> <L>Page JSON</L>
      </a>
    )
  )
}

function History({ item, open }) {
  const [offset, move] = useState(0)
  const journey = item.type === 'Session'
  const state = useRows(
    'users/' +
      item.user_id +
      '/events?explore=1&limit=20&offset=' +
      offset +
      (journey ? '&session=' + item.session_id : ''),
  )
  const data = state.rows
  if (!data) return <Message state={state} />
  return (
    <>
      {data.rows.length === 0 ? (
        <p><L>No recorded events.</L></p>
      ) : journey ? (
        <Journey rows={data.rows} open={open} />
      ) : (
        data.rows.map((e, i) => (
          <div key={eventKey(e)}>
            {(!i || e.session_id !== data.rows[i - 1].session_id) && (
              <div className="mt-4 bg-slate-50 p-2">
                {e.session_id ? (
                  <button className={action} onClick={() => open(session(e))}>
                    <L>Session</L> #{e.session_id} · <L>View journey</L>
                  </button>
                ) : (
                  <L>Outside a session</L>
                )}
              </div>
            )}
            <button
              className={
                controls +
                ' w-full cursor-pointer border-b border-slate-200 py-3 text-left hover:bg-slate-50'
              }
              onClick={() => open(event(e))}
            >
              <span className={muted}>{wib(e.wall)}</span>
              <span className={action}>{e.action}</span>
              <span className="ml-auto">
                <Result e={e} />
              </span>
            </button>
          </div>
        ))
      )}
      <div className={controls + ' mt-4 justify-between'}>
        <DownloadPage rows={data.rows} name={'visitor-' + item.user_id + '-' + offset} />
        <Pager offset={offset} move={move} more={data.more} loading={state.loading} />
      </div>
    </>
  )
}

function Facts({ values }) {
  return (
    <dl className="grid grid-cols-[auto_1fr] gap-x-5 gap-y-2">
      {Object.entries(values).map(([k, v]) => (
        <div key={k} className="contents">
          <dt className="text-slate-600">{tr(k)}</dt>
          <dd className="text-right font-medium">{v}</dd>
        </div>
      ))}
    </dl>
  )
}

function Profile({ id, open }) {
  const state = useRows('users?explore=1&search=' + id)
  const u = state.rows?.rows[0]
  if (!u) return state.rows ? <p><L>Visitor not found.</L></p> : <Message state={state} />
  return (
    <>
      <div className={controls}>
        <State value={u.state} />
        {u.persona || <L>No persona</L>}
        <button className={button + ' ml-auto'} onClick={() => open({ type: 'Following', user_id: id })}>
          <Radio size={16} /> <L>Follow live</L>
        </button>
      </div>
      <Facts
        values={{
          'Lifetime events': number(u.stats.Events),
          Sessions: number(u.stats.Sessions),
          'HTTP requests': number(u.stats.Requests),
          Failures: u.stats.Errors,
          Rejections: u.stats.Rejected,
          Generation: u.generation,
          'Last action': u.last || '—',
          'Pending action': u.pending || '—',
          'Scheduled (WIB)': u.active && u.due ? wib(u.due) : tr(u.state),
          'Blocked actions': u.blocked.join(', ') || tr('None'),
        }}
      />
      {!!u.session_id && (
        <button className={action} onClick={() => open(session(u))}>
          <L>Current session</L> #{u.session_id} · <L>View journey</L>
        </button>
      )}
      <DecisionInspector id={id} />
      <h3 className="font-semibold"><L>Life history · WIB</L></h3>
      <History item={person(id)} open={open} />
    </>
  )
}

function Details({ e }) {
  const [copied, set] = useState('')
  const json = JSON.stringify(e, null, 2)
  return (
    <>
      <div className={controls}>
        <b className="text-lg">{e.action}</b>
        <Result e={e} />
      </div>
      <Facts
        values={{
          Endpoint: [e.method, e.endpoint].join(' ').trim() || '—',
          'Wall time (WIB)': wib(e.wall),
          'Simulated (WIB)': wib(e.virtual),
          Duration: ms(e.duration_ms),
          'Scheduling lag': ms(e.lag_ms),
          Activity: e.activity || '—',
          Generation: e.generation,
          Step: e.step,
          Iteration: e.iteration,
          'More steps': tr(e.more ? 'Yes' : 'No'),
        }}
      />
      {e.requests?.length > 0 && (
        <div>
          <h3 className="font-semibold"><L>Parallel requests</L></h3>
          {e.requests.map((r, i) => (
            <div key={i} className="border-b border-slate-200 py-3">
              {r.method} {r.endpoint} <Result e={r} /> · {ms(r.duration_ms)}
            </div>
          ))}
        </div>
      )}
      <details className="group">
        <Summary><L>Raw JSON</L></Summary>
        <button
          className={button}
          onClick={async () => {
            try {
              await navigator.clipboard.writeText(json)
              set('Copied')
            } catch {
              set('Select the text to copy')
            }
          }}
        >
          {copied === 'Copied' ? <Check size={14} /> : <Copy size={14} />}
          {tr(copied || 'Copy JSON')}
        </button>
        <pre className="mt-2 whitespace-pre-wrap rounded-md bg-slate-50 p-3 text-xs">{json}</pre>
      </details>
    </>
  )
}

function Inspector({ target, stack, set, open, stream }) {
  const dialog = useRef()
  const { type, ...e } = stack.at(-1)
  useEffect(() => {
    dialog.current.querySelector('h2').focus()
  }, [stack.length])
  useEffect(() => {
    const el = dialog.current
    el.showModal()
    return () => el.close()
  }, [])
  return (
    <dialog
      ref={dialog}
      aria-label={tr('{{type}} details', { type: tr(type) })}
      onCancel={() => set([])}
      className={
        'fixed inset-y-0 right-0 left-auto m-0 h-dvh max-h-none w-full bg-white text-slate-900 backdrop:bg-black/40 ' +
        (type === 'Following' ? 'max-w-4xl' : 'max-w-xl')
      }
    >
      <header className={controls + ' sticky top-0 z-10 border-b border-slate-200 bg-white p-4'}>
        {stack.length > 1 && (
          <button className={button} aria-label={tr('Back')} onClick={() => set(stack.slice(0, -1))}>
            <ArrowLeft size={16} />
          </button>
        )}
        <h2 tabIndex={-1} className="text-lg font-semibold">
          {tr(type)} #
          {type === 'Visitor' || type === 'Following'
            ? e.user_id
            : type === 'Session'
              ? e.session_id
              : e.generation}
        </h2>
        <button className={button + ' ml-auto'} aria-label={tr('Close details')} onClick={() => set([])}>
          <X size={16} />
        </button>
      </header>
      {stack.map((item, i) => (
        <div
          key={i}
          hidden={i !== stack.length - 1}
          className="h-[calc(100dvh-72px)] space-y-5 overflow-auto p-5"
        >
          {target && item.user_id && <a className={link} href={'#target/'+item.user_id}>{tr('View recent HTTP requests for visitor #{{id}}', { id: item.user_id })}</a>}
          {item.type !== 'Visitor' && item.type !== 'Following' && (
            <div className={controls}>
              <button className={button} onClick={() => open(person(item.user_id))}>
                <L>Visitor</L> #{item.user_id}
              </button>
              {item.type === 'Event' && !!item.session_id && (
                <button className={button} onClick={() => open(session(item))}>
                  <L>Session</L> #{item.session_id}
                  <ChevronRight size={14} />
                </button>
              )}
            </div>
          )}
          {item.type === 'Visitor' ? (
            <Profile id={item.user_id} open={open} />
          ) : item.type === 'Following' ? (
            <Live
              stream={stream}
              follow={item.user_id}
              open={open}
              inspecting={i !== stack.length - 1}
            />
          ) : item.type === 'Session' ? (
            <History item={item} open={open} />
          ) : (
            <Details e={item.record} />
          )}
        </div>
      ))}
    </dialog>
  )
}

function People({ rows, open }) {
  return (
    <div className="overflow-auto" tabIndex={0}>
      <div className="divide-y divide-slate-200 lg:hidden">
        {rows.map((u) => (
          <button
            className="grid w-full cursor-pointer grid-cols-[1fr_auto] items-center gap-1 py-3 text-left hover:bg-slate-50"
            key={u.user_id}
            onClick={() => open(person(u.user_id))}
          >
            <span className={action}>
              #{u.user_id} · {u.persona || <L>No persona</L>}
            </span>
            <State value={u.state} />
            <span>{u.pending || u.last || '—'}</span>
            <span className={muted + ' col-span-2'}>
              {tr('{{sessions}} sessions · {{events}} events · {{failures}} failures', { sessions: u.stats.Sessions, events: u.stats.Events, failures: u.stats.Errors })}
            </span>
          </button>
        ))}
      </div>
      <table className="hidden lg:table w-full text-left text-[13px] whitespace-nowrap [&_th]:bg-slate-50 [&_th]:font-medium [&_th]:text-slate-600 [&_tr>*]:px-3 [&_tr>*]:py-3 [&_tbody_tr:hover]:bg-slate-50">
        <thead>
          <tr>
            {[
              'Visitor / persona',
              'State',
              'Pending or last action',
              'Sessions',
              'Events',
              'Failures',
              'Next due · WIB',
            ].map((k) => (
              <th key={k}>{tr(k)}</th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-200">
          {rows.map((u) => (
            <tr key={u.user_id}>
              <td>
                <button className={action + ' block text-left'} onClick={() => open(person(u.user_id))}>
                  #{u.user_id}
                  <span className={'block ' + muted}>{u.persona || <L>No persona</L>}</span>
                </button>
              </td>
              <td>
                <State value={u.state} />
              </td>
              <td>
                {u.pending || u.last || '—'}
                {u.pending && <span className={'block ' + muted}><L>Pending</L></span>}
              </td>
              <td>{number(u.stats.Sessions)}</td>
              <td>{number(u.stats.Events)}</td>
              <td className={u.stats.Errors ? fail : ''}>{number(u.stats.Errors)}</td>
              <td>{u.active && u.due ? wib(u.due) : '—'}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function Sessions({ rows, open }) {
  return (
    <div className="divide-y divide-slate-200">
      {rows.map((s) => (
        <div
          key={s.user_id + '-' + s.session_id}
          className="flex flex-wrap items-center gap-x-6 gap-y-3 px-2 py-4 hover:bg-slate-50"
        >
          <div className="w-40">
            <button className={action} onClick={() => open(session(s))}>
              Session #{s.session_id}
            </button>
            <button className={'block ' + action} onClick={() => open(person(s.user_id))}>
              Visitor #{s.user_id}
            </button>
            <span className={muted}>{wib(s.started_at)} WIB</span>
          </div>
          <button
            onClick={() => open(session(s))}
            className="min-w-[min(100%,16rem)] flex-1 cursor-pointer space-y-2 text-left"
          >
            <span className={controls + ' text-[13px] font-medium'}>
              {s.stats.Preview?.map((label, i) => (
                <span className="inline-flex items-center gap-2" key={i}>
                  {i > 0 && <ArrowRight className="text-slate-600" size={14} />}
                  <span className={label === s.stats.FirstFailure ? fail : good}>{label}</span>
                </span>
              ))}
              {s.stats.Events > 4 && <span className={muted}>{tr('+{{count}} more', { count: s.stats.Events - 4 })}</span>}
            </span>
            <span className={muted}>
              {tr('{{events}} events · {{requests}} requests', { events: s.stats.Events, requests: s.stats.Requests })} ·{' '}
              <span className={s.stats.Errors ? fail : ''}>
                {tr(s.stats.Errors === 1 ? '{{count}} error' : '{{count}} errors', { count: s.stats.Errors })}
              </span>{' '}
              · {tr('{{count}} rejected', { count: s.stats.Rejected })}
            </span>
          </button>
          <div className="w-28">
            <State value={s.state} />
            <div title={s.ended_at ? wib(s.ended_at) + ' WIB' : tr('Still open')} className={muted}>
              {seconds(s.elapsed)}
            </div>
          </div>
          <button
            className={button}
            onClick={() => open(session(s))}
            aria-label={tr('Inspect session {{session}} for visitor {{visitor}}', { session: s.session_id, visitor: s.user_id })}
          >
            <ChevronRight size={16} />
          </button>
        </div>
      ))}
    </div>
  )
}

function Select({ label, options, value, change }) {
  return (
    <select
      aria-label={label}
      className={field}
      value={value || ''}
      onChange={(e) => change(e.target.value)}
    >
      <option value="">{label}</option>
      {options.map((v) => (
        <option key={v} value={v}>
          {tr(v === 'Short' ? 'Under 1 minute' : v === 'Long' ? '5 minutes or more' : v)}
        </option>
      ))}
    </select>
  )
}

function Live({ stream, follow, open, inspecting }) {
  const [paused, pause] = useState(false)
  const [focused, focus] = useState(false)
  const [mode, choose] = useState('All activity')
  const held = paused || inspecting || focused
  const [snapshot, freeze] = useState(stream.data)
  useEffect(() => {
    if (!held || !snapshot.end) freeze(stream.data)
  }, [held, stream.data, snapshot.end])
  const state = useRows(
    (follow ? 'users/' + follow + '/events' : 'events') + '?explore=1&limit=100',
    snapshot.end,
  )
  const [data, hold] = useState()
  useEffect(() => {
    if (!held || !data) hold(state.rows)
  }, [held, state.rows, data])
  const rows = data?.rows.filter((e) =>
    mode === 'Errors'
      ? failed(e)
      : mode === 'Rejections'
        ? rejected(e)
        : mode === 'Slow ≥ 1s'
          ? e.duration_ms >= 1000
          : true,
  )
  return (
    <>
      <div className={controls}>
        <State value={held ? 'Paused' : stream.status} />
        <span className="text-slate-600">
          {tr('{{count}} visitors in the last minute', { count: number(snapshot.active_visitors) })}
        </span>
        <button className={button + ' ml-auto'} onClick={() => pause(!paused)}>
          {paused ? <Play size={15} /> : <Pause size={15} />}
          {paused ? <L>Resume live</L> : <L>Pause feed</L>}
        </button>
      </div>
      {follow && <b>{tr('All traffic · feed limited to visitor #{{id}}', { id: follow })}</b>}
      <Traffic data={snapshot} live />
      <div className={controls}>
        {['All activity', 'Errors', 'Rejections', 'Slow ≥ 1s'].map((label) => (
          <button
            key={label}
            className="cursor-pointer rounded-md px-3 py-2 font-medium text-slate-600 hover:bg-slate-50 aria-pressed:bg-teal-100 aria-pressed:text-teal-900"
            aria-pressed={mode === label}
            onClick={() => choose(label)}
          >
            {label}
          </button>
        ))}
        <span className={muted + ' ml-auto'} role="status">
          {held && !paused
            ? tr('Paused while inspecting')
            : tr('Latest {{count}} events', { count: data?.rows.length || 0 })}
        </span>
      </div>
      <div
        onFocus={() => focus(true)}
        onBlur={(e) => {
          if (!e.currentTarget.contains(e.relatedTarget)) focus(false)
        }}
      >
        {!data ? (
          <Message state={state} />
        ) : rows.length ? (
          <Events rows={rows} end={data.end} open={open} live />
        ) : (
          <p className="py-6 text-slate-600">
            {data.rows.length ? <L>No matches in the latest 100 events.</L> : <L>Waiting for events…</L>}
          </p>
        )}
      </div>
    </>
  )
}

export function Explorer({ target, page, path, heading, stream, health, filters }) {
  const live = page === 'live',
    people = page === 'users',
    events = page === 'events'
  const id = path.split('/')[1]
  const [stack, set] = useState(id ? [person(Number(id))] : [])
  function open(item) {
    set((prev) => {
      const index = prev.findIndex(
        (v) =>
          v.type === item.type &&
          v.user_id === item.user_id &&
          v.session_id === item.session_id &&
          v.generation === item.generation,
      )
      return index < 0 ? [...prev, item] : prev.slice(0, index + 1)
    })
  }
  const [offset, move] = useState(0)
  const [query, update] = useState({})
  const [refresh, reload] = useState(0)
  function change(patch) {
    move(0)
    update({ ...query, ...patch })
  }
  const state = useRows(
    live
      ? ''
      : page + '?' + new URLSearchParams({ ...filters, ...query, explore: 1, limit: 20, offset }),
    refresh,
  )
  const data = state.rows
  const rows = data?.rows
  const population = stream.data.population
  const counts = health.rows?.[0]
  return (
    <section className="space-y-4">
      <div className={controls}>
        <h1 className={title}>{id ? <L>People</L> : heading}</h1>
        {people && (
          <span className="text-slate-600">
            {tr('{{count}} configured', { count: number(population) })} · {tr('{{count}} active', { count: number(counts?.active) })} ·{' '}
            {tr('{{count}} restricted', { count: number(counts?.restricted) })}
          </span>
        )}
        {!live && (
          <div className={controls + ' ml-auto'}>
            <button className={button} disabled={state.loading} onClick={() => reload(refresh + 1)}>
              <RefreshCw size={15} /> <L>Refresh</L>
            </button>
            <DownloadPage rows={rows} name={page + '-' + offset} />
          </div>
        )}
      </div>
      <div className={card + ' space-y-4'}>
        {live ? (
          <Live stream={stream} open={open} inspecting={!!stack.length} />
        ) : (
          <>
            <form
              className={controls}
              onSubmit={(e) => {
                e.preventDefault()
                change({ search: e.target.elements.search.value.trim() })
              }}
            >
              <label className="relative min-w-36 flex-1">
                <Search size={16} className="absolute top-3 left-3 text-slate-600" />
                <input
                  name="search"
                  type="search"
              aria-label={tr(events ? 'Search events' : 'Visitor ID')}
                  inputMode={events ? 'search' : 'numeric'}
                  pattern={events ? undefined : '[1-9][0-9]*'}
                  placeholder={tr(events ? 'Action, endpoint, status or visitor' : 'Visitor ID')}
                  className={field + ' w-full pl-9 placeholder:text-slate-600'}
                  onChange={(e) => {
                    if (!e.target.value && query.search) change({ search: '' })
                  }}
                />
              </label>
              <button className={button}><L>Search</L></button>
              {people && (
                <Select
                  label={tr('All personas')}
                  options={stream.data.world?.activities?.map((a) => a.persona) || []}
                  value={query.persona}
                  change={(persona) => change({ persona })}
                />
              )}
              {!events && (
                <Select
                  label={tr('All states')}
                  options={
                    people
                      ? ['Active', 'Idle', 'Restricted', 'Churned', 'Disabled']
                      : ['Active', 'Completed', 'Interrupted', 'Failed', 'Short', 'Long']
                  }
                  value={query.state}
                  change={(state) => change({ state })}
                />
              )}
              {people && (
                <Select
                  label={tr('Sort by ID')}
                  options={['Activity', 'Failures', 'Sessions']}
                  value={query.sort}
                  change={(sort) => change({ sort })}
                />
              )}
            </form>
            {events && <Traffic data={data} minutes={Number(filters.minutes)} />}
            {!data ? (
              <Message state={state} />
            ) : !rows.length ? (
              <p className="py-8 text-center text-slate-600">
                {tr('No {{page}} found. Try another filter or refresh.', { page: heading.toLowerCase() })}
              </p>
            ) : people ? (
              <People rows={rows} open={open} />
            ) : events ? (
              <Events rows={rows} end={data.end} open={open} />
            ) : (
              <Sessions rows={rows} open={open} />
            )}
            <Pager offset={offset} move={move} loading={state.loading} more={data?.more} />
          </>
        )}
      </div>
      {!!stack.length && (
        <Inspector target={target}
          stream={stream}
          stack={stack}
          open={open}
          set={(next) => {
            set(next)
            if (id && !next.length) location.hash = 'users'
          }}
        />
      )}
    </section>
  )
}
