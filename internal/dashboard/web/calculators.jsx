import { useState } from 'react'
import { L, number, tr } from './common'

function Slider({ label, value, set, min = 0, max = 1, step = 0.05, unit = '' }) {
  return <label className="grid grid-cols-[1fr_auto] items-center gap-1 text-sm font-medium">
    {label}
    <span className="text-teal-800">{number(value)}{unit}</span>
    <input type="range" className="col-span-2 h-7 w-full cursor-pointer accent-teal-700"
      min={min} max={max} step={step} value={value} aria-label={label}
      onChange={e => set(e.target.valueAsNumber)} />
  </label>
}

export function Fatigue() {
  const [minutes, setMinutes] = useState(5)
  const [initial, setInitial] = useState(0.4)
  const fatigue = 0.03 * 2 ** (-minutes / 15)
  const frustration = initial * 2 ** (-minutes / 5)
  const leave = 0.05 + frustration + fatigue
  const chance = 100 * leave / (leave + 1)
  return <figure className="calculator">
    <figcaption><L>How time between decisions changes the next draw</L></figcaption>
    <Slider label={tr('Simulated minutes elapsed')} value={minutes} set={setMinutes} max={60} step={1} />
    <Slider label={tr('Starting frustration')} value={initial} set={setInitial} max={2} />
    <div aria-hidden="true" className="h-3 overflow-hidden rounded bg-slate-200">
      <div className="h-full bg-teal-600" style={{ width: chance + '%' }} />
    </div>
    <output><L>Chance of leaving </L><b>{number(+chance.toFixed(1))}%</b>{' '}
      {tr('with fatigue {{fatigue}}, frustration {{frustration}} and leave odds {{odds}}.', {
        fatigue: number(fatigue), frustration: number(frustration), odds: number(leave),
      })}</output>
    <small><L>Starts at 0.03 fatigue. Assumes engagement 0.5, attention 1 and at least one positive action score.</L></small>
  </figure>
}

export function Timing() {
  const [speed, setSpeed] = useState(10)
  const [engagement, setEngagement] = useState(0.5)
  const hours = (5 - 4 * engagement) / 1.2
  return <figure className="calculator">
    <figcaption><L>When will the visitor return?</L></figcaption>
    <Slider label={tr('Engagement')} value={engagement} set={setEngagement} />
    <Slider label={tr('Simulation speed')} value={speed} set={setSpeed} min={1} max={120} step={1} unit="×" />
    <output>
      <b>{tr('{{hours}} simulated hours', { hours: number(hours) })}</b>{' '}
      {tr('of scale after one visit. The median proposed delay is {{minutes}} wall minutes.', {
        minutes: number(60 * hours * Math.log(2) ** 1.25 / speed),
      })}
    </output>
    <small>{tr('At this speed, a fixed 30-minute simulated delay takes {{minutes}} wall minutes. This example omits activity weighting, sleep, routine adjustments and scheduling lag.', { minutes: number(30 / speed) })}</small>
  </figure>
}

export function Latency() {
  const [input, setInput] = useState('40, 60, 220')
  const values = input.split(',').map(s => /^\d+(\.\d+)?$/.test(s.trim()) ? Number(s) : NaN)
  const valid = values.every(v => Number.isFinite(v) && v <= 1e9)
  values.sort((a, b) => a - b)
  const rank = p => Math.ceil(values.length * p / 100)
  const p95 = values[rank(95) - 1]
  // The fourth interval participates in its own baseline.
  const baseline = [60, 80, 100, p95].sort((a, b) => a - b)
  const median = (baseline[1] + baseline[2]) / 2
  const threshold = Math.max(2 * median, median + 100)
  return <figure className="calculator">
    <figcaption><L>Test a latency spike</L></figcaption>
    <label className="block text-sm"><L>Request durations in ms, separated by commas</L>
      <input className="mt-2 block w-full rounded-md border border-slate-300 bg-white px-3 py-2"
        value={input} onChange={e => setInput(e.target.value)} maxLength={1000} aria-invalid={!valid} />
    </label>
    {!valid ? <div role="alert"><L>Enter durations from 0 to 1,000,000,000 ms, such as 40, 60, 220.</L></div> : <>
      <dl className="grid grid-cols-3 gap-2 text-sm">
        {[50, 95, 99].map(p => <div key={p}>
          <dt>P{p}</dt>
          <dd className="text-lg font-semibold">{number(values[rank(p) - 1])} ms</dd>
          <dd>{tr('Rank {{rank}} of {{total}}', { rank: rank(p), total: values.length })}</dd>
        </div>)}
      </dl>
      <output>{p95 === 0 ? tr('No alert. Four positive P95 values are required.') : <>
        <b>{tr(values.length < 3 ? 'No alert. Fewer than three attempts.' : p95 >= threshold ? 'Latency spike.' : 'Below threshold.')}</b>
        {' '}{tr('Median {{median}} ms · Threshold {{threshold}} ms', { median: number(median), threshold: number(threshold) })}
      </>}</output>
    </>}
    <small><L>The three other intervals have P95 values of 60, 80 and 100 ms. Try removing 60 from the input or changing 220 to 190.</L></small>
  </figure>
}

export function Population() {
  const [size, setSize] = useState(10)
  const [share, setShare] = useState(25)
  const first = Math.floor(size * (share / 100))
  return <figure className="calculator">
    <figcaption><L>Allocate two personas</L></figcaption>
    <Slider label={tr('Visitors')} value={size} set={setSize} min={1} max={50} step={1} />
    <Slider label={tr('First persona share')} value={share} set={setShare} max={100} step={1} unit="%" />
    <div className="flex gap-px" aria-hidden="true">
      {Array.from({ length: size }, (_, i) => <span key={i} className={'h-5 grow ' + (i < first ? 'bg-teal-600' : 'bg-blue-700')} />)}
    </div>
    <output><b>{tr('{{first}} of {{total}}', { first, total: size })}</b>{' '}
      {tr('assigned to the first persona. The other {{rest}} go to the second.', { rest: size - first })}</output>
    <small><L>Each mark represents one ID. The second persona receives the remaining share. Try increasing the population by one at a time.</L></small>
  </figure>
}

export function Conversion() {
  const [cart, setCart] = useState(3)
  const [orders, setOrders] = useState(2)
  return <figure className="calculator">
    <figcaption><L>Follow five sessions from view to checkout</L></figcaption>
    <Slider label={tr('Added to cart')} value={cart} set={n => {
      setCart(n)
      setOrders(Math.min(n, orders))
    }} max={5} step={1} />
    <Slider label={tr('Checked out')} value={orders} set={setOrders} max={cart} step={1} />
    <output><L>Cart conversion </L><b>{cart * 20}%</b><L> · Checkout from cart </L><b>{cart ? number(+(100 * orders / cart).toFixed(1)) + '%' : tr('undefined')}</b><L> · Overall </L><b>{orders * 20}%</b></output>
    <small><L>Only sessions that added to cart can check out. When no one reaches the cart, there is no group to measure checkout conversion against.</L></small>
  </figure>
}
