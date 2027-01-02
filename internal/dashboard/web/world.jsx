import { formatLocale } from './i18n'
import { useState } from 'react'
import { Pause, Play, Square } from 'lucide-react'
import { L, button, card, link, title, number, percent, tr } from './common'
import { simulation } from './simulation'

const sectionTitle = 'mr-auto text-base font-semibold tracking-tight'
const note = 'text-xs text-slate-600'
const label = name => name.replaceAll('_', ' ')
function calendar(event) {
  if (event.annual) return tr('Every {{date}}', { date: new Date('2000-' + event.annual + 'T00:00Z').toLocaleDateString(formatLocale(), { day: 'numeric', month: 'long', timeZone: 'UTC' }) })
  if (event.monthly) return tr('Monthly on day {{day}}', { day: event.monthly })
  const days = event.days?.join(', ')
  if (event.dates) return [event.dates.join(' to '), days].filter(Boolean).join(' · ')
  return days || tr('Daily')
}
const duration = seconds => seconds % 60 ? seconds + 's' : seconds / 60 + 'm'

function Intensity({ event, now }) {
  if (event.intensity == null) return null
  const start = Date.parse(event.start)
  const length = (Date.parse(event.end) - start) / 1000
  const up = event.ramp_up * 100 / length
  const down = 100 - event.decay * 100 / length
  const x = Math.min(100, ((now - start) / 1000 / length) * 100)
  const phase = tr(x < up ? 'Building' : x > down ? 'Fading' : 'At peak')
  return (
    <div className={event.paused_at ? 'col-span-full text-amber-800' : 'col-span-full text-teal-800'}>
      <p className="flex justify-between gap-2 text-xs font-medium">
        <span>{event.paused_at ? <L>At pause</L> : phase}</span><span>{percent(event.intensity)} <L>intensity</L></span>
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
  // The snapshot carries timestamps in the scenario timezone.
  const clock = value => value.slice(11, 16)
  const endClock = event => event.end.slice(0,10) !== event.start.slice(0,10) && clock(event.end) === '00:00' ? '24:00' : clock(event.end)
  return (
    <section className={card}>
      <header className="flex items-center gap-3">
        <h2 className={sectionTitle}>{onChange ? <L>Current events</L> : <L>World events</L>}</h2>
        {!onChange && <a className={link} href="#world"><L>Manage events</L></a>}
      </header>
      {!world.events.length && <p className={note}><L>No active world events</L></p>}
      {world.events.map(event => {
        const paused = !!event.paused_at
        const now = Date.parse(event.paused_at || world.simulation_time)
        const minutes = Math.ceil((Date.parse(event.end) - now) / 60000)
        const remaining = minutes < 60 ? minutes + 'm' : Math.floor(minutes / 60) + 'h' + (minutes % 60 ? ' ' + minutes % 60 + 'm' : '')
        const name = label(event.name)
        const status = <span className={paused ? 'text-amber-800' : 'text-teal-800'}>{paused ? <L>Paused</L> : <L>Active</L>}</span>
        const details = (
          <div className="space-y-1">
            <p className={note}>
              {event.personas?.map(label).join(', ') || tr('All visitors')} · {percent(event.reach)} <L>expected reach</L>
            </p>
            <h4 className="font-semibold">{paused ? <L>Effects suspended</L> : <L>Expected outcome</L>}</h4>
            {event.expected_outcome && <p>{event.expected_outcome}</p>}
            {!paused && event.response_end && <p className="mt-1 text-slate-600">{now < Date.parse(event.response_end)
              ? tr('Earlier check-ins possible until {{time}}', { time: clock(event.response_end) })
              : tr('Early check-in window closed')}</p>}
            {!paused && event.effects.map((effect, index) => (
              <p key={index} className="mt-1 text-slate-600">{effect.action} · <L>Selection weight</L> ×{number(effect.conditional ? effect.multiply : 1 + (effect.multiply - 1) * (event.intensity ?? 1))} <L>{effect.conditional ? 'if its rule matches' : 'when eligible'}</L></p>
            ))}
            {!event.expected_outcome && !event.response_end && !event.effects.length &&
              <p><L>No early check-ins or weight changes configured.</L></p>}
          </div>
        )
        return (
          <article key={event.name} className={'mt-4 grid gap-4 border-t border-slate-200 pt-4 [overflow-wrap:anywhere] ' +
            (onChange ? 'sm:grid-cols-2 xl:grid-cols-[2fr_3fr_auto]' : 'sm:grid-cols-[2fr_3fr]')}>
            <div>
              <div className="flex flex-wrap items-baseline gap-x-3">
                <h3 className="text-base font-semibold first-letter:uppercase">{name}</h3>
                <span className="text-xs font-semibold">{status}</span>
              </div>
              <p className="font-medium">{tr('{{duration}} remaining', { duration: remaining })}</p>
              <p className={note}>{event.manual ? <L>Manual</L> : <L>Scheduled</L>} · {paused ? <><L>Paused at</L> {clock(event.paused_at)}</> : clock(event.start) + '–' + endClock(event)} {world.timezone}</p>
            </div>
            {details}
            {onChange && <div className="flex flex-wrap items-start gap-2">
              <button className={button + ' min-h-10'} disabled={disabled}
                aria-label={tr('{{action}} {{name}}', { action: tr(paused ? 'Resume' : 'Pause'), name })}
                onClick={() => onChange(event, paused ? 'resume' : 'pause')}>
                {paused ? <Play size={15} aria-hidden /> : <Pause size={15} aria-hidden />}
                {paused ? <L>Resume</L> : <L>Pause</L>}
              </button>
              <button className={button + ' min-h-10 enabled:text-red-800'} disabled={disabled}
                aria-label={tr('Stop {{name}}', { name })} onClick={() => onChange(event, 'end')}>
                <Square size={14} aria-hidden /> <L>Stop</L>
              </button>
            </div>}
            <Intensity event={event} now={now} />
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
        <p className="mt-1 text-slate-600">{event.personas?.map(label).join(', ') || tr('All visitors')} · {percent(event.reach)} <L>reach</L></p>
        <p className={note}>{event.chance === 0 ? <L>Manual only</L> :
          <>{calendar(event)} · {event.between.join('–')} · {percent(event.chance)} <L>chance</L></>}</p>
        {event.chance > 0 && event.min_duration && <p className={note}><L>Random start</L> · {duration(event.min_duration)}–{duration(event.duration)}</p>}
      </div>
      <div className="space-y-1">
        {event.expected_outcome && <p>{event.expected_outcome}</p>}
        {event.effects.map((effect, index) => (
          <p className="text-slate-600" key={index}>{effect.action} · ×{effect.multiply} <L>{effect.conditional ? 'if its rule matches' : 'at peak'}</L></p>
        ))}
        <p className={note}>{[
          event.spread && tr('Check-ins over {{duration}}', { duration: duration(event.spread) }),
          event.ramp_up && tr('Build {{duration}}', { duration: duration(event.ramp_up) }),
          event.decay && tr('Fade {{duration}}', { duration: duration(event.decay) }),
        ].filter(Boolean).join(' · ')}</p>
      </div>
      <form className="flex flex-wrap items-end gap-2 self-center" onSubmit={e => {
        e.preventDefault()
        onTrigger(event, 'trigger', length)
      }}>
        <label className={note}><L>Duration</L>
          <input required className="mt-1 block h-10 w-20 rounded-md border border-slate-300 px-2 text-sm text-slate-900"
            aria-label={tr('Duration for {{name}}', { name: label(event.name) })} value={length} onChange={e => setLength(e.target.value)}
            disabled={active || disabled} />
        </label>
        <button className={button + ' h-10 enabled:bg-teal-100! enabled:text-teal-900!'}
          aria-label={tr('Trigger {{name}}', { name: label(event.name) })} disabled={active || disabled}>
          {!active && <Play size={14} aria-hidden="true" />}{active ? (active.paused_at ? <L>Paused</L> : <L>Active</L>) : <L>Trigger</L>}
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
    setMessage(tr('Updating the simulation…'))
    try {
      const params = { current, name: event.name }
      if (length) params.duration = length
      else params.start = event.start
      await simulation(action + '-event', params)
      const verb = { trigger: 'Triggered', pause: 'Paused', resume: 'Resumed', end: 'Stopped' }
      setMessage(tr('{{action}} {{name}}.', { action: tr(verb[action]), name: label(event.name) }))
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
        <h1 className={title}><L>World events</L></h1>
        <a className={link} href="#runs"><L>Run history</L></a>
      </header>
      {demo && <p className="font-medium text-amber-800"><L>Event changes affect everyone watching this demo. Some events also change service on the bundled transit network.</L></p>}
      {error && <p role="alert" className="text-red-800">{error}</p>}
      <p role="status" className="text-teal-800 empty:hidden">{message}</p>
      <WorldEvents world={world} onChange={change} disabled={disabled} />
      <section className={card}>
        <h2 className={sectionTitle}><L>Event library</L></h2>
        {!world ? <p><L>Waiting for the simulation…</L></p> : !world.event_templates?.length ? (
          <p className="mt-2"><L>Add </L><code><L>simulation.events</L></code> to the selected YAML and start the simulation.
            {' '}<a className={link} href="#docs/yaml-reference"><L>View YAML reference</L></a></p>
        ) : (
          <>
            <p className="mb-4 mt-1 max-w-3xl text-slate-600">
              {state !== 'running' && <L>Start or resume the simulation to manage events.</L>}{' '}
              <L>Trigger starts an event immediately and can increase traffic. Enter a simulated duration such as 30m or 2h. Times use</L> {world.timezone}.
            </p>
            {world.event_templates.map(event => <EventTemplate key={event.name} event={event}
              active={world.events.find(item => item.name === event.name)} disabled={disabled} onTrigger={change} />)}
          </>
        )}
      </section>
    </>
  )
}
