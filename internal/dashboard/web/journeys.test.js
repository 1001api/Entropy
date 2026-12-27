import test from 'node:test'
import assert from 'node:assert/strict'
import { buildFlow } from './journeys.js'

test('shares count observed next steps including recorded exits, capped at step five', () => {
  const { rows, columns } = buildFlow([
    { actions: ['a', 'a', 'b', 'c', 'd', 'e'], exited: true },
    { actions: ['a'], exited: true },
    { actions: ['a'] },
    { actions: null },
  ])
  assert.equal(columns.length, 5)
  assert.equal(rows.length, 5)
  assert.equal(rows.find((r) => r.target.action === null).share, 0.5)
  assert.equal(rows.find((r) => r.target.name === 'b').share, 1)
})

test('grouping keeps all transitions and stable identities across refreshes', () => {
  const data = Array.from({ length: 9 }, (_, i) => ({ actions: ['a', 'b' + i], user_id: i + 1 }))
  data.push({ actions: ['a'], exited: true })
  const { rows, columns, links } = buildFlow(data)
  assert.equal(columns[1].length, 6)
  assert.equal(columns[1].at(-1).name, 'Exit')
  assert.equal(rows.length, 10)
  assert.equal(links.find((l) => l.to.name === 'Others').count, 5)
  assert.deepEqual(
    buildFlow(data.reverse()).links.map((l) => l.id),
    links.map((l) => l.id),
  )
})

test('changing volume does not swap action positions', () => {
  const a = { actions: ['start', 'a'] }
  const b = { actions: ['start', 'b'] }
  const positions = (sessions) => buildFlow(sessions).columns[1].map(({ id, y }) => [id, y])
  assert.deepEqual(positions([a, b, b]), positions([a, a, b]))
})
