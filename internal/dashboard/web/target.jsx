import { useEffect, useRef, useState } from 'react'
import { ArrowLeft, ArrowRight, Pause, Play, Server, Waypoints } from 'lucide-react'
import { L, tr, number, button, card, link, table, title } from './common'
import { wib } from './metrics'

const heading = 'text-lg font-semibold tracking-tight'
const time = (e) => wib(e.At).slice(-8)
const success = (e) => e.Status >= 200 && e.Status < 300
const status = (e) =>
  success(e) ? 'text-teal-800' : e.Status >= 500 || !e.Status ? 'text-red-700' : 'text-amber-800'
const label = (s) => s.replaceAll(/[-_]/g, ' ')
const activity = {
  'POST /register': 'Registration',
  'POST /login': 'Sign-in',
  'POST /refresh': 'Session refresh',
  'POST /me/tickets': 'Ticket purchase',
  'POST /me/topups': 'Wallet top-up',
  'POST /me/feedback': 'Trip feedback',
  'GET /me/tickets': 'Ticket history',
  'GET /service': 'Service check',
  'GET /routes': 'Corridor list',
  'GET /plan': 'Journey plan',
  'GET /me': 'Account check',
  'DELETE /me/favorite': 'Favorite removal',
}
function describe(e) {
  if (e.Response?.from && e.Response?.to)
    return (
      tr(e.Path === '/plan' ? 'Plan' : 'Ticket') +
      ' · ' +
      label(e.Response.from) +
      ' → ' +
      label(e.Response.to)
    )
  const [, area, id, kind] = e.Path.split('/')
  return (
    activity[e.Method + ' ' + e.Path] ? tr(activity[e.Method + ' ' + e.Path]) :
    (area === 'routes'
      ? tr(kind ? 'Vehicles' : 'Corridor') + ' · ' + id
      : area === 'stops'
        ? tr(kind ? 'Arrivals' : 'Bus stop') + ' · ' + label(id)
        : area === 'me'
          ? tr('Favorite update')
          : tr('Request'))
  )
}

function Exchange({ e, paused }) {
  return (
    <>
      <div className="grid items-center gap-4 py-5 md:grid-cols-[1fr_2fr_1fr]">
        <div>
          <h2 className={heading + ' flex items-center gap-2'}>
            <Waypoints className="text-teal-700" size={21} />
            Entropy
          </h2>
          <a className={link} href={'#users/' + e.Visitor + '/events'}>
            <L>Visitor</L> #{e.Visitor}
          </a>{' '}
          · {label(e.Persona)}
          <p className="text-slate-600">{e.Action}</p>
        </div>
        <div key={e.ID} className="text-center font-mono text-xs sm:text-sm">
          <div className={e.Method === 'GET' ? 'text-blue-700' : 'text-fuchsia-700'}>
            <b>{e.Method}</b> {e.Path || tr('Unmatched route')}
            <div className="flex items-center">
              <span className="trace-line" />
              <ArrowRight size={18} />
            </div>
          </div>
          <div className={status(e)}>
            <div className="flex items-center">
              <ArrowLeft size={18} />
              <span className="trace-line returning" />
            </div>
            <b>{e.Status || tr('Interrupted')}</b> · {e.MS.toFixed(1)} ms · {e.Bytes} B
          </div>
        </div>
        <div className="md:text-right">
          <h2 className={heading + ' flex items-center gap-2 md:justify-end'}>
            <Server size={20} className="text-teal-700" />
            TransJakarta API
          </h2>
          <p className="capitalize">{describe(e)}</p>
          <p className="text-slate-600">{time(e)} WIB</p>
        </div>
      </div>
      {paused && e.Response && (
        <div className="pb-3">
          <L>Public response fields</L> <code className="text-xs">{JSON.stringify(e.Response)}</code>
        </div>
      )}
      {paused && (
        <p className="border-t border-slate-200 pt-3 text-slate-600">
          <L>Request</L> <code>{e.ID}</code> · {wib(e.At)} WIB · <L>Server processing time and response body size.</L>{' '}
          <a className={link} href={'#users/' + e.Visitor + '/events'}>
            <L>Explore visitor history</L>
          </a>
        </p>
      )}
    </>
  )
}

// Shared interchanges use the same schematic coordinates across all corridors.
const points = {
  'blok-m': [222, 270],
  asean: [222, 242],
  senayan: [222, 213],
  semanggi: [222, 183],
  'dukuh-atas': [222, 157],
  'bundaran-hi': [222, 133],
  monas: [222, 105],
  harmoni: [195, 78],
  kota: [195, 43],
  'pinang-ranti': [505, 261],
  cawang: [421, 222],
  pancoran: [331, 222],
  kuningan: [292, 183],
  grogol: [148, 125],
  pluit: [118, 43],
  ragunan: [292, 298],
  'tegal-mampang': [292, 260],
  'rasuna-said': [292, 161],
  galunggung: [267, 136],
  'pulo-gadung': [506, 105],
  pulomas: [435, 105],
  senen: [348, 105],
  gambir: [279, 105],
  kalideres: [23, 125],
  'rawa-buaya': [82, 125],
  ciledug: [23, 242],
  'puri-beta': [70, 242],
  swadarma: [109, 242],
  kebayoran: [148, 242],
  tendean: [274, 242],
  pemuda: [421, 145],
  matraman: [348, 145],
  manggarai: [304, 145],
  'kampung-melayu': [348, 190],
  'budi-utomo': [323, 80],
  ancol: [286, 43],
  pgc: [421, 260],
  'pasar-rebo': [421, 280],
  'kampung-rambutan': [421, 301],
  'lebak-bulus': [100, 298],
  'pondok-indah': [125, 265],
  'pasar-baru': [244, 78],
  'tanjung-priok': [505, 43],
  sunter: [421, 43],
  'pulo-gebang': [560, 190],
  'walikota-jakarta-timur': [501, 190],
  jatinegara: [454, 190],
  jis: [365, 17],
  kemayoran: [379, 74],
}
const names = [
  'blok-m',
  'monas',
  'kota',
  'pluit',
  'kalideres',
  'ciledug',
  'puri-beta',
  'pancoran',
  'tegal-mampang',
  'ragunan',
  'senen',
  'sunter',
  'grogol',
  'ancol',
  'pulo-gadung',
  'kampung-melayu',
  'tanjung-priok',
  'lebak-bulus',
]
const colors = ['#e45b68', '#279ec2', '#ba80dc', '#da8e22', '#159b86', '#5289d6', '#d969ac']
function Network({ lines, rows, focus, select }) {
  const counts = {}
  const failures = new Set()
  for (const e of rows) {
    const [, area, id] = e.Path.split('/')
    if (!success(e) && id) failures.add(id)
    if (id && (area === 'routes' || area === 'stops')) counts[id] = (counts[id] || 0) + 1
  }
  const branch = lines.find((l) => l.id === '13B')?.stops.slice(0, -1) || []
  const current = lines.find((l) => l.id === focus)
  return (
    <section className={card}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className={heading}><L>Network demand</L></h2>
        <select
          aria-label={tr('Filter by corridor or stop')}
          className={button + ' max-w-full'}
          value={focus}
          onChange={(e) => select(e.target.value)}
        >
          <option value=""><L>All corridors</L></option>
          <optgroup label={tr('Corridor requests')}>
            {lines.map((l) => (
              <option key={l.id} value={l.id}>
                {l.id} · {l.name}
              </option>
            ))}
          </optgroup>
          <optgroup label={tr('Stop requests')}>
            {Object.keys(points)
              .sort()
              .map((s) => (
                <option key={s} value={s}>
                  {label(s)}
                </option>
              ))}
          </optgroup>
        </select>
      </div>
      <svg
        viewBox="0 0 585 328"
        className="mx-auto my-2 w-full max-h-80"
        role="img"
        aria-label={tr('TransJakarta corridor schematic. Select a stop or corridor using the filter.')}
      >
        {lines.map((l) => {
          // Draw 13B beside 13 along their shared segment.
          const stops = l.stops.map((s) => {
            const [x, y] = points[s]
            return l.id === '13B' && branch.includes(s) ? [x, y + 6] : [x, y]
          })
          const color = failures.has(l.id)
            ? 'var(--color-red-700)'
            : l.id === '13B'
              ? '#e39236'
              : colors[(+l.id - 1) % colors.length]
          const active = !focus || focus === l.id || l.stops.includes(focus)
          return (
            <g
              key={l.id}
              opacity={active ? 1 : 0.14}
              className="cursor-pointer"
              onClick={() => select(l.id)}
            >
              <title>
                {l.id} · {l.name} · {tr('{{count}} requests', { count: counts[l.id] || 0 })} · {tr('{{count}} buses', { count: l.buses.length })}
              </title>
              <polyline
                points={stops.join(' ')}
                stroke={color}
                strokeWidth={focus === l.id ? 6 : Math.min(5, 2 + (counts[l.id] || 0) / 3)}
                strokeLinejoin="round"
                fill="none"
              />
              {l.buses.map((p, i) => {
                const at = p * (stops.length - 1),
                  j = Math.min(Math.floor(at), stops.length - 2)
                const [x, y] = stops[j].map((v, k) => v + (stops[j + 1][k] - v) * (at - j))
                return <circle key={i} cx={x} cy={y} r="3" fill={color} className="stroke-white" />
              })}
            </g>
          )
        })}
        {Object.entries(points).map(([s, [x, y]]) => (
          <g
            key={s}
            transform={'translate(' + x + ' ' + y + ')'}
            className="cursor-pointer"
            onClick={() => select(s)}
          >
            <title>
              {label(s)} · {tr('{{count}} stop requests', { count: counts[s] || 0 })}
            </title>
            <circle
              r={Math.min(18, 8 + (counts[s] || 0))}
              className={failures.has(s) ? 'fill-red-700' : 'fill-teal-600'}
              opacity={counts[s] || focus === s ? 0.32 : 0}
            />
            {branch.includes(s) && <path d="M0 0v6" strokeWidth="5" className="stroke-slate-800" />}
            <circle
              r={focus === s ? 6 : 3.5}
              className="fill-white stroke-slate-800"
              strokeWidth="1.6"
            />
            {names.includes(s) && (
              <text
                y={s === 'puri-beta' || s === 'tegal-mampang' ? 20 : y < 270 ? -10 : 17}
                x={x < 40 ? -10 : 0}
                textAnchor={x < 40 ? 'start' : 'middle'}
                className="fill-slate-900 stroke-white text-[14px] sm:text-[12px] font-semibold capitalize"
                strokeWidth="4"
                paintOrder="stroke"
              >
                {label(s)}
              </text>
            )}
          </g>
        ))}
      </svg>
      <p className="text-xs text-slate-600">
        <L>Thicker lines and halos show direct corridor and stop requests. Dots show scheduled buses every
        10 seconds.</L>
      </p>
      {current && (
        <p className="mt-2">
          {current.id} · {current.stops.map(label).join(' → ')}
          <br />
          {tr('{{count}} buses', { count: current.buses.length })} · {current.reason || tr(current.alert ? 'Service disruption' : 'Regular service')}
        </p>
      )}
      {!current &&
        lines
          .filter((l) => l.alert)
          .map((l) => (
            <p className="mt-2 text-amber-800" key={l.id}>
              {l.reason || tr('Service disruption')} · <L>Corridor</L> {l.id} · {l.name}
            </p>
          ))}
    </section>
  )
}

export function Target({ visitor }) {
  const [data, setData] = useState({ rows: [], lines: [] })
  const [state, setState] = useState('Connecting…')
  const [paused, pause] = useState(false)
  const [selected, choose] = useState(null)
  const [focus, setFocus] = useState('')
  const [query, search] = useState('')
  const [filter, change] = useState('')
  const inspector = useRef(null)
  useEffect(() => {
    let source
    function connect() {
      source?.close()
      if (document.hidden || paused) return
      setState('Connecting…')
      source = new EventSource('/api/target')
      let previous
      source.onmessage = (msg) => {
        const batch = JSON.parse(msg.data)
        const rate = previous == null ? null : batch.total - previous
        previous = batch.total
        setData((old) => ({
          rows: [...(batch.events || []).reverse(), ...(rate == null ? [] : old.rows)].slice(0, 200),
          lines: batch.lines || old.lines,
          rate,
          total: batch.total,
        }))
        setState('Live')
      }
      source.onerror = () => {
        previous = undefined
        setState('Disconnected · retrying…')
      }
    }
    connect()
    document.addEventListener('visibilitychange', connect)
    return () => {
      source?.close()
      document.removeEventListener('visibilitychange', connect)
    }
  }, [paused])
  function select(value) {
    setFocus(value)
    choose(null)
    search('')
    change('')
  }
  function inspect(e) {
    pause(true)
    choose(e)
    inspector.current.focus()
  }
  const traffic = visitor ? data.rows.filter((e) => String(e.Visitor) === visitor) : data.rows
  const rows = traffic.filter((e) => !focus || e.Path.split('/')[2] === focus)
  const shown = rows.filter(
    (e) =>
      (!/^#\d+$/.test(query.trim()) || query.trim() === '#' + e.Visitor) &&
      (!filter ||
        (filter === 'errors'
          ? !success(e)
          : filter === 'reads'
            ? e.Method === 'GET'
            : e.Method !== 'GET')) &&
      [e.Path, e.Method, e.Action, e.Persona, e.Status, '#' + e.Visitor, describe(e)]
        .join(' ')
        .toLowerCase()
        .includes(query.trim().toLowerCase()),
  )
  const times = rows.map((e) => e.MS).sort((a, b) => a - b)
  const latest = selected || rows[0]
  return (
    <>
      <header className="flex flex-wrap items-center justify-between gap-2">
        <h1 className={title}><L>Target application</L></h1>
        {visitor && (
          <a href="#target" className={link}>
            {tr('Visitor #{{id}} · Show everyone', { id: visitor })}
          </a>
        )}
        <div className="flex items-center gap-3">
          <span role="status" className="text-teal-800">
            {tr(paused ? 'Paused' : state)}
          </span>
          <button
            className={button}
            onClick={() => {
              choose(null)
              pause(!paused)
            }}
          >
            {paused ? <Play size={15} /> : <Pause size={15} />}
            {tr(paused ? 'Resume' : 'Pause')}
          </button>
        </div>
      </header>
      <section
        ref={inspector}
        tabIndex={-1}
        className={card + ' scroll-mt-24 focus:outline-none'}
        aria-label={tr('HTTP exchange')}
      >
        <div className="flex flex-wrap justify-between gap-2 border-b border-slate-200 pb-3 text-slate-600">
          <b className="text-slate-900">
            {selected
              ? tr('Selected exchange')
              : focus
                ? tr('Requests for {{name}}', { name: label(focus) })
                : tr('Latest HTTP exchange')}
          </b>
          <span>
            {tr('{{count}} requests since startup', { count: number(data.total ?? 0) })}{' '}
            {data.rate != null && ' · ' + number(data.rate) + ' ' + tr('req/s')}
          </span>
        </div>
        {latest ? (
          <Exchange e={latest} paused={paused} />
        ) : (
          <p className="py-6">
            {tr(data.rows.length
              ? 'No requests match the filters.'
              : 'Waiting for Entropy riders to contact the API.')}
          </p>
        )}
        <div className="flex flex-wrap gap-x-6 gap-y-1 border-t border-slate-200 pt-3 text-slate-600">
          <span>
            {tr('{{count}} recent requests', { count: focus || visitor ? tr('{{first}} of {{total}}', { first: rows.length, total: data.rows.length }) : data.rows.length })}
          </span>
          <span>{tr('{{count}} visitors', { count: new Set(rows.map((e) => e.Visitor)).size })}</span>
          {!!rows.length && (
            <>
              <span>{((rows.filter(success).length * 100) / rows.length).toFixed(1)}% <L>successful</L></span>
              <span>{times[Math.ceil(times.length * 0.95) - 1].toFixed(1)} ms p95</span>
            </>
          )}
        </div>
      </section>
      <div className="grid gap-4 xl:grid-cols-[1.7fr_1fr]">
        <Network lines={data.lines} rows={traffic} focus={focus} select={select} />
        <section className={card}>
          <h2 className={heading}><L>Application activity</L></h2>
          <p className="mb-2 text-slate-600"><L>Select an action to inspect its exchange.</L></p>
          {!rows.length && <p>{focus ? tr('No recent activity for {{name}}.', { name: label(focus) }) : tr('No recent activity.')}</p>}
          {rows.slice(0, 6).map((e) => (
            <button
              key={e.ID}
              onClick={() => inspect(e)}
              className="grid w-full cursor-pointer grid-cols-[1fr_auto] items-center gap-x-2 border-t border-slate-200 py-2 text-left hover:bg-slate-50"
            >
              <b className="font-medium capitalize">{describe(e)}</b>
              <span className={status(e)}>{e.Status || tr('Interrupted')}</span>
              <span className="text-xs text-slate-600">
                #{e.Visitor} · {label(e.Persona)}
              </span>
              <span className="text-xs text-slate-600">{time(e)}</span>
            </button>
          ))}
        </section>
      </div>
      <section className={card}>
        <div className="mb-4 flex flex-wrap items-center gap-2">
          <h2 className={heading + ' mr-auto'}><L>HTTP requests</L> ({shown.length})</h2>
          {focus && (
            <button className={link + ' cursor-pointer'} onClick={() => select('')}>
              {tr('Clear {{name}} filter', { name: label(focus) })}
            </button>
          )}
          <input
            type="search"
            className={button + ' max-w-full cursor-text'}
            aria-label={tr('Search HTTP requests')}
            placeholder={tr('Path, visitor or action')}
            value={query}
            onChange={(e) => {
              choose(null)
              search(e.target.value)
            }}
          />
          <select
            className={button}
            aria-label={tr('Request type')}
            value={filter}
            onChange={(e) => {
              choose(null)
              change(e.target.value)
            }}
          >
            <option value=""><L>All requests</L></option>
            <option value="reads"><L>Reads</L></option>
            <option value="writes"><L>Writes</L></option>
            <option value="errors"><L>Failures</L></option>
          </select>
        </div>
        <div className="max-h-112 overflow-auto">
          <table
            className={
              table +
              ' whitespace-nowrap max-sm:[&_tr>*:nth-child(1)]:hidden max-sm:[&_tr>*:nth-child(3)]:hidden max-sm:[&_tr>*:nth-child(6)]:hidden max-sm:[&_tr>*:nth-child(4)]:whitespace-normal'
            }
          >
            <thead className="sticky top-0">
              <tr>
                {['Time (WIB)', 'Visitor', 'Persona', 'Request', 'Status', 'Server time'].map((k) => (
                  <th key={k}>{tr(k)}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {shown.map((e) => (
                <tr key={e.ID} className={selected === e ? 'bg-teal-100' : ''}>
                  <td>{time(e)}</td>
                  <td>
                    <a className={link} href={'#users/' + e.Visitor + '/events'}>
                      #{e.Visitor}
                    </a>
                  </td>
                  <td>{label(e.Persona)}</td>
                  <td>
                    <button
                      className={link + ' cursor-pointer font-mono text-left'}
                      onClick={() => inspect(e)}
                    >
                      {e.Method} {e.Path}
                    </button>
                  </td>
                  <td className={status(e)}>{e.Status || tr('Interrupted')}</td>
                  <td>{e.MS.toFixed(1)} ms</td>
                </tr>
              ))}
            </tbody>
          </table>
          {!shown.length && (
            <p className="p-3">{tr('No matching requests in the latest {{count}} exchanges.', { count: data.rows.length })}</p>
          )}
        </div>
      </section>
    </>
  )
}
