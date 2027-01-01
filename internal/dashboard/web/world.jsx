import { useState } from 'react'
import { Play } from 'lucide-react'
import { button, card, link, title, number, percent } from './common'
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
        <span>{phase}</span><span>{percent(event.intensity)} intensity</span>
      </p>
      <svg aria-hidden="true" className="mt-1 h-10 w-full" viewBox="0 0 100 32" preserveAspectRatio="none">
        <path d={`M0 30 L${up} 3 H${down} L100 30Z`} fill="currentColor" fillOpacity=".1" />
        <path d={`M0 30 L${up} 3 H${down} L100 30`} fill="none" stroke="currentColor" strokeWidth="2" vectorEffect="non-scaling-stroke" />
        <path d={`M${x} 0 V32`} stroke="currentColor" strokeWidth="2" vectorEffect="non-scaling-stroke" />
      </svg>
    </div>
  )
}

export function WorldEvents({ world, onEnd, disabled, readOnly }) {
  if (!world?.events) return null
  const now = Date.parse(world.simulation_time)
  // The snapshot carries timestamps in the scenario timezone.
  const clock = value => value.slice(11, 16)
  const endClock = event => event.end.slice(0,10) !== event.start.slice(0,10) && clock(event.end) === '00:00' ? '24:00' : clock(event.end)
  return (
    <section className={card}>
      <header className="flex items-center gap-3">
        <h2 className={sectionTitle}>{onEnd || readOnly ? 'Active events' : 'World events'}</h2>
        {!onEnd && !readOnly && <a className={link} href="#world">View events</a>}
      </header>
      {!world.events.length && <p className={note}>No active world events</p>}
      {world.events.map(event => {
        const minutes = Math.ceil((Date.parse(event.end) - now) / 60000)
        const remaining = minutes < 60 ? minutes + 'm' : Math.floor(minutes / 60) + 'h ' + minutes % 60 + 'm'
        return (
          <article key={event.name} className="mt-3 grid gap-3 border-t border-slate-200 pt-3 [overflow-wrap:anywhere] sm:grid-cols-[2fr_3fr]">
            <div>
              <h3 className="font-semibold text-teal-800 first-letter:uppercase">
                {label(event.name)} · {event.manual ? 'Manual' : 'Scheduled'}
              </h3>
              <p className="flex flex-wrap gap-x-3">
                <span>{clock(event.start)}–{endClock(event)} {world.timezone}</span>
                <span>{remaining} remaining</span>
              </p>
              <p className={note}>
                {event.personas?.join(', ').replaceAll('_', ' ') || 'All visitors'} · <span className="inline-block">{percent(event.reach)} expected reach</span>
              </p>
              <Intensity event={event} now={now} />
              {onEnd && <button type="button" className={button + ' mt-3'} disabled={disabled}
                aria-label={'End ' + label(event.name)} onClick={() => onEnd(event)}>End event</button>}
            </div>
            <div>
              <h4 className="font-semibold">Expected outcome</h4>
              {event.expected_outcome && <p>{event.expected_outcome}</p>}
              {event.response_end && <p className="mt-1 text-slate-600">{now < Date.parse(event.response_end)
                ? 'Earlier check-ins possible until ' + clock(event.response_end)
                : 'Early check-in window closed'}</p>}
              {event.effects.map((effect, index) => (
                <p key={index} className="mt-1 text-slate-600">{effect.action} · Selection weight ×{number(effect.conditional ? effect.multiply : 1 + (effect.multiply - 1) * (event.intensity ?? 1))} {effect.conditional ? 'if its rule matches' : 'when eligible'}</p>
              ))}
              {!event.expected_outcome && !event.response_end && !event.effects.length &&
                <p>No early check-ins or weight changes configured.</p>}
            </div>
          </article>
        )
      })}
    </section>
  )
}

function EventTemplate({ event, active, disabled, onTrigger }) {
  const [length, setLength] = useState(duration(event.duration))
  return (
    <article className="grid gap-3 border-t border-slate-200 py-4 last:pb-0 md:grid-cols-[1fr_1.2fr_auto]">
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
      {onTrigger && <form className="flex items-end gap-2 self-center" onSubmit={e => {
        e.preventDefault()
        onTrigger(event, length)
      }}>
        <label className={note}>Duration
          <input required className="mt-1 block h-9 w-20 rounded-md border border-slate-300 px-2 text-sm text-slate-900"
            aria-label={'Duration for ' + label(event.name)} value={length} onChange={e => setLength(e.target.value)}
            disabled={active || disabled} />
        </label>
        <button className={button + ' h-9 enabled:bg-teal-100! enabled:text-teal-900!'}
          aria-label={'Trigger ' + label(event.name)} disabled={active || disabled}>
          <Play size={14} aria-hidden="true" />{active ? 'Active' : 'Trigger'}
        </button>
      </form>}
    </article>
  )
}

export function WorldPage({ current, state, stream, readOnly }) {
  const { world } = stream.data
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const disabled = pending || state !== 'running' || stream.status !== 'Live'
  async function change(event, length) {
    setPending(true)
    setError('')
    setMessage('Updating the simulation…')
    try {
      const params = { current, name: event.name }
      if (length) params.duration = length
      else params.start = event.start
      await simulation(length ? 'trigger-event' : 'end-event', params)
      setMessage((length ? 'Triggered ' : 'Ended ') + label(event.name) + '.')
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
      {error && <p role="alert" className="text-red-800">{error}</p>}
      <p role="status" className="text-teal-800 empty:hidden">{message}</p>
      <WorldEvents world={world} readOnly={readOnly} onEnd={readOnly ? null : event => change(event)} disabled={disabled} />
      <section className={card}>
        <h2 className={sectionTitle}>Event library</h2>
        {!world ? <p>Waiting for the simulation…</p> : !world.event_templates?.length ? (
          <p className="mt-2">Add <code>simulation.events</code> to the selected YAML and start the simulation.
            {' '}<a className={link} href="#docs/yaml-reference">View YAML reference</a></p>
        ) : (
          <>
            <p className="mb-4 mt-1 max-w-3xl text-slate-600">
              {readOnly ? 'Events run automatically in this read-only demo. Some events also change service on the bundled transit network.' : (
                <>
                  {state !== 'running' ? 'Start or resume the simulation to trigger events. ' : ''}
                  Triggering bypasses the schedule and can increase traffic immediately. Use simulated durations such as 30m or 2h.
                </>
              )} Times use {world.timezone}.
            </p>
            {world.event_templates.map(event => <EventTemplate key={event.name} event={event}
              active={world.events.some(item => item.name === event.name)} disabled={disabled} onTrigger={readOnly ? null : change} />)}
          </>
        )}
      </section>
    </>
  )
}
