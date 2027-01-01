import { useState } from 'react'
import { Pause, Play, Square } from 'lucide-react'
import { Summary, button, card, link, title, number, percent } from './common'
import { simulation } from './simulation'

const sectionTitle = 'mr-auto text-base font-semibold tracking-tight'
const note = 'text-xs text-slate-600'
const label = name => name.replaceAll('_', ' ')
function calendar(event) {
  if (event.annual) return 'Every ' + new Date('2000-' + event.annual + 'T00:00Z').toLocaleDateString('en-GB', { day: 'numeric', month: 'long', timeZone: 'UTC' })
  if (event.monthly) return 'Monthly on day ' + event.monthly
  const days = event.days?.join(', ')
  if (event.dates) return [event.dates.join(' to '), days].filter(Boolean).join(' · ')
  return days || 'Daily'
}
const duration = seconds => seconds % 60 ? seconds + 's' : seconds / 60 + 'm'

function Intensity({ event, now }) {
  if (event.intensity == null) return null
  const start = Date.parse(event.start)
  const length = (Date.parse(event.end) - start) / 1000
  const up = event.ramp_up * 100 / length
  const down = 100 - event.decay * 100 / length
  const x = Math.min(100, ((now - start) / 1000 / length) * 100)
  const phase = x < up ? 'Building' : x > down ? 'Fading' : 'At peak'
  return (
    <div className="mt-3 max-w-sm text-teal-800">
      <p className="flex justify-between gap-2 text-xs font-medium">
        <span>{event.paused_at ? 'At pause' : phase}</span><span>{percent(event.intensity)} intensity</span>
      </p>
      <svg aria-hidden="true" className="mt-1 h-10 w-full" viewBox="0 0 100 32" preserveAspectRatio="none">
        <path d={`M0 30 L${up} 3 H${down} L100 30Z`} fill="currentColor" fillOpacity=".1" />
        <path d={`M0 30 L${up} 3 H${down} L100 30`} fill="none" stroke="currentColor" strokeWidth="2" vectorEffect="non-scaling-stroke" />
        <path d={`M${x} 0 V32`} stroke="currentColor" strokeWidth="2" vectorEffect="non-scaling-stroke" />
      </svg>
    </div>
  )
}

export function WorldEvents({ world, onChange, disabled }) {
  if (!world?.events) return null
  const detailed = !!onChange
  // The snapshot carries timestamps in the scenario timezone.
  const clock = value => value.slice(11, 16)
  const endClock = event => event.end.slice(0,10) !== event.start.slice(0,10) && clock(event.end) === '00:00' ? '24:00' : clock(event.end)
  return (
    <section className={card}>
      <header className="flex items-center gap-3">
        <h2 className={sectionTitle}>{detailed ? 'Current events' : 'World events'}</h2>
        {!detailed && <a className={link} href="#world">Manage events</a>}
      </header>
      {!world.events.length && <p className={note}>No active world events</p>}
      {world.events.map(event => {
        const paused = !!event.paused_at
        const now = Date.parse(event.paused_at || world.simulation_time)
        const minutes = Math.ceil((Date.parse(event.end) - now) / 60000)
        const remaining = minutes < 60 ? minutes + 'm' : Math.floor(minutes / 60) + 'h' + (minutes % 60 ? ' ' + minutes % 60 + 'm' : '')
        const name = label(event.name)
        const status = <span className={paused ? 'text-amber-800' : 'text-teal-800'}>{paused ? 'Paused' : 'Active'}</span>
        const details = (
          <div className="space-y-1">
            <p className={note}>
              {event.personas?.map(label).join(', ') || 'All visitors'} · {percent(event.reach)} expected reach
            </p>
            <h4 className="font-semibold">{paused ? 'Effects suspended' : 'Expected outcome'}</h4>
            {event.expected_outcome && <p>{event.expected_outcome}</p>}
            {!paused && event.response_end && <p className="mt-1 text-slate-600">{now < Date.parse(event.response_end)
              ? 'Earlier check-ins possible until ' + clock(event.response_end)
              : 'Early check-in window closed'}</p>}
            {!paused && event.effects.map((effect, index) => (
              <p key={index} className="mt-1 text-slate-600">{effect.action} · Selection weight ×{number(effect.conditional ? effect.multiply : 1 + (effect.multiply - 1) * (event.intensity ?? 1))} {effect.conditional ? 'if its rule matches' : 'when eligible'}</p>
            ))}
            {!event.expected_outcome && !event.response_end && !event.effects.length &&
              <p>No early check-ins or weight changes configured.</p>}
          </div>
        )
        if (!detailed) return (
          <details key={event.name} className="group mt-2 border-t border-slate-200">
            <Summary meta={<>{status} · {remaining} remaining{event.intensity != null && !paused && ' · ' + percent(event.intensity) + ' intensity'}</>}>
              <span className="block first-letter:uppercase">{name}</span>
            </Summary>
            <div className="px-2 pb-2">{details}</div>
          </details>
        )
        return (
          <article key={event.name} className="mt-4 grid gap-4 border-t border-slate-200 pt-4 [overflow-wrap:anywhere] sm:grid-cols-2 xl:grid-cols-[2fr_3fr_auto]">
            <div>
              <div className="flex flex-wrap items-baseline gap-x-3">
                <h3 className="text-base font-semibold first-letter:uppercase">{name}</h3>
                <span className="text-xs font-semibold">{status}</span>
              </div>
              <p className="font-medium">{remaining} remaining</p>
              <p className={note}>{event.manual ? 'Manual' : 'Scheduled'} · {paused ? 'Paused at ' + clock(event.paused_at) : clock(event.start) + '–' + endClock(event)} {world.timezone}</p>
              <Intensity event={event} now={now} />
            </div>
            {details}
            {onChange && <div className="flex flex-wrap items-start gap-2">
              <button className={button + ' min-h-10'} disabled={disabled}
                aria-label={(paused ? 'Resume ' : 'Pause ') + name}
                onClick={() => onChange(event, paused ? 'resume' : 'pause')}>
                {paused ? <Play size={15} aria-hidden /> : <Pause size={15} aria-hidden />}
                {paused ? 'Resume' : 'Pause'}
              </button>
              <button className={button + ' min-h-10 enabled:text-red-800'} disabled={disabled}
                aria-label={'Stop ' + name} onClick={() => onChange(event, 'end')}>
                <Square size={14} aria-hidden /> Stop
              </button>
            </div>}
          </article>
        )
      })}
    </section>
  )
}

function EventTemplate({ event, active, disabled, onTrigger }) {
  const [length, setLength] = useState(duration(event.duration))
  return (
    <article className="grid gap-4 border-t border-slate-200 py-4 last:pb-0 sm:grid-cols-2 xl:grid-cols-[2fr_3fr_auto]">
      <div>
        <h3 className="font-semibold first-letter:uppercase">{label(event.name)}</h3>
        <p className="mt-1 text-slate-600">{event.personas?.map(label).join(', ') || 'All visitors'} · {percent(event.reach)} reach</p>
        <p className={note}>{event.chance === 0 ? 'Manual only' :
          calendar(event) + ' · ' + event.between.join('–') + ' · ' + percent(event.chance) + ' chance'}</p>
        {event.chance > 0 && event.min_duration && <p className={note}>Random start · {duration(event.min_duration)}–{duration(event.duration)}</p>}
      </div>
      <div className="space-y-1">
        {event.expected_outcome && <p>{event.expected_outcome}</p>}
        {event.effects.map((effect, index) => (
          <p className="text-slate-600" key={index}>{effect.action} · ×{effect.multiply} {effect.conditional ? 'if its rule matches' : 'at peak'}</p>
        ))}
        <p className={note}>{[
          event.spread && 'Check-ins over ' + duration(event.spread),
          event.ramp_up && 'Build ' + duration(event.ramp_up),
          event.decay && 'Fade ' + duration(event.decay),
        ].filter(Boolean).join(' · ')}</p>
      </div>
      <form className="flex flex-wrap items-end gap-2 self-center" onSubmit={e => {
        e.preventDefault()
        onTrigger(event, 'trigger', length)
      }}>
        <label className={note}>Duration
          <input required className="mt-1 block h-10 w-20 rounded-md border border-slate-300 px-2 text-sm text-slate-900"
            aria-label={'Duration for ' + label(event.name)} value={length} onChange={e => setLength(e.target.value)}
            disabled={active || disabled} />
        </label>
        <button className={button + ' h-10 enabled:bg-teal-100! enabled:text-teal-900!'}
          aria-label={'Trigger ' + label(event.name)} disabled={active || disabled}>
          {!active && <Play size={14} aria-hidden="true" />}{active ? (active.paused_at ? 'Paused' : 'Active') : 'Trigger'}
        </button>
      </form>
    </article>
  )
}

export function WorldPage({ current, state, stream, demo }) {
  const { world } = stream.data
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const disabled = pending || state !== 'running' || stream.status !== 'Live'
  async function change(event, action, length) {
    setPending(true)
    setError('')
    setMessage('Updating the simulation…')
    try {
      const params = { current, name: event.name }
      if (length) params.duration = length
      else params.start = event.start
      await simulation(action + '-event', params)
      const verb = { trigger: 'Triggered', pause: 'Paused', resume: 'Resumed', end: 'Stopped' }
      setMessage(verb[action] + ' ' + label(event.name) + '.')
    } catch (e) {
      setError(e.message)
      setMessage('')
    } finally {
      setPending(false)
    }
  }
  return (
    <>
      <header className="flex flex-wrap items-center justify-between gap-2">
        <h1 className={title}>World events</h1>
        <a className={link} href="#runs">Run history</a>
      </header>
      {demo && <p className="font-medium text-amber-800">Event changes affect everyone watching this demo. Some events also change service on the bundled transit network.</p>}
      {error && <p role="alert" className="text-red-800">{error}</p>}
      <p role="status" className="text-teal-800 empty:hidden">{message}</p>
      <WorldEvents world={world} onChange={change} disabled={disabled} />
      <section className={card}>
        <h2 className={sectionTitle}>Event library</h2>
        {!world ? <p>Waiting for the simulation…</p> : !world.event_templates?.length ? (
          <p className="mt-2">Add <code>simulation.events</code> to the selected YAML and start the simulation.
            {' '}<a className={link} href="#docs/yaml-reference">View YAML reference</a></p>
        ) : (
          <>
            <p className="mb-4 mt-1 max-w-3xl text-slate-600">
              {state !== 'running' ? 'Start or resume the simulation to manage events. ' : ''}
              Trigger starts an event immediately and can increase traffic. Enter a simulated duration such as 30m or 2h. Times use {world.timezone}.
            </p>
            {world.event_templates.map(event => <EventTemplate key={event.name} event={event}
              active={world.events.find(item => item.name === event.name)} disabled={disabled} onTrigger={change} />)}
          </>
        )}
      </section>
    </>
  )
}
