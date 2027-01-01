import test from 'node:test'
import assert from 'node:assert/strict'
import { buildSync } from 'esbuild'

const { outputFiles } = buildSync({
  stdin: {
    contents: `import { WorldEvents, WorldPage } from './world'
      import { renderToStaticMarkup } from 'react-dom/server.edge'
      export default (world, state) => renderToStaticMarkup(state
        ? <WorldPage state={state} stream={{data: {world}, status: 'Live'}} />
        : <WorldEvents world={world} />)`,
    loader: 'jsx', resolveDir: process.cwd(),
  },
  jsx: 'automatic', format: 'esm', bundle: true, write: false,
  define: { 'process.env.NODE_ENV': '"production"' },
})
const { default: render } = await import('data:text/javascript;base64,' + Buffer.from(outputFiles[0].contents).toString('base64'))

test('world events follow simulation time and explain configured effects without a forecast', () => {
  assert.equal(render({}), '')
  assert.match(render({ events: [] }), /No active world events/)
  const at = time => '2026-03-02T' + time + ':00+07:00'
  const world = {
    timezone: 'Asia/Jakarta', simulation_time: at('16:42'),
    events: [{
      name: 'heavy_rain', start: at('16:30'), end: at('18:00'),
      response_end: at('16:50'), reach: 0.6,
      effects: [{ action: 'transit.route_status', multiply: 3 }],
    }],
  }
  const html = render(world)
  for (const text of ['heavy rain', '1h 18m remaining', '60% expected reach', 'until 16:50', 'transit.route_status', '×3 when eligible']) {
    assert.ok(html.includes(text), html)
  }
  world.simulation_time = at('16:50')
  assert.match(render(world), /Early check-in window closed/)
})

test('library distinguishes manual triggers and shows the current weight on the active curve', () => {
  const event = {
    name: 'alert', chance: 0, duration: 3600, min_duration: 1800, ramp_up: 600, decay: 600,
    reach: 1, effects: [{ action: 'transit.route_status', multiply: 3 }],
  }
  const world = { event_templates: [event], events: [], simulation_time: '2026-03-02T10:05:00Z' }
  assert.match(render(world, 'paused'), /aria-label="Trigger alert" disabled/)
  const idle = render(world, 'running')
  assert.match(idle, /Manual only/)
  assert.doesNotMatch(idle, /Random start| disabled=/)
  world.events.push({ ...event, start: '2026-03-02T10:00:00Z', end: '2026-03-02T11:00:00Z', intensity: 0.5, manual: true })
  const overview = render(world)
  assert.doesNotMatch(overview, /<details|<button/)
  assert.match(overview, /Manage events/)
  assert.match(overview, /55m remaining/)
  assert.match(overview, /Building.*50% intensity.*<svg/)
  const active = render(world, 'running')
  for (const text of ['50% intensity', '×2 when eligible', 'Pause alert', 'Stop alert', 'aria-label="Trigger alert" disabled']) {
    assert.ok(active.includes(text), active)
  }
  world.events[0].paused_at = world.simulation_time
  world.simulation_time = '2026-03-02T12:00:00Z'
  const paused = render(world, 'running')
  assert.match(paused, /Resume alert/)
  assert.match(paused, /Stop alert/)
  assert.match(paused, /55m remaining/)
  assert.doesNotMatch(paused, /×2 when eligible/)
  assert.match(render(world), /Paused.*At pause.*50% intensity/)
})

test('annual fare events display their date and midnight boundary', () => {
  const event = {name: 'anniversary', annual: '06-22', between: ['00:00', '24:00'], chance: 1, duration: 86400, reach: 1, effects: []}
  assert.match(render({event_templates: [event], events: []}, 'running'), /Every 22 June · 00:00–24:00/)
})

test('monthly and limited schedules show their calendar constraints', () => {
  const event = {between: ['08:00', '20:00'], chance: 1, reach: 1, effects: []}
  const html = render({event_templates: [
    {...event, name: 'payday', monthly: 25},
    {...event, name: 'ramadan', dates: ['2027-02-08', '2027-03-09']}
  ], events: []}, 'running')
  assert.match(html, /Monthly on day 25/)
  assert.match(html, /2027-02-08 to 2027-03-09/)
})
