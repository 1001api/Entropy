import { test } from 'node:test'
import assert from 'node:assert/strict'
import { dateTime, intervals, roundedRps, wib } from './metrics.js'

test('dates use dd/mm/yyyy and preserve the simulation time zone', () => {
  const time = '2025-12-31T17:02:03Z'
  assert.equal(wib(time), '01/01/2026 00:02:03')
  assert.equal(dateTime(time, 'UTC'), '31/12/2025 17:02:03')
})

test('charts preserve WIB gaps and distinguish business rejections from errors', () => {
  const row = { executions: 100, success_rate: 0.58, rejection_rate: 0.41 }
  const data = intervals(
    [
      { ...row, label: '2025-12-31T17:00:00Z' },
      { ...row, label: '2025-12-31T23:58:00+07:00' },
    ],
    'minute',
  )
  assert.equal(data[17].success, 58)
  assert.deepEqual(data[18], { label: '31/12/2025 23:59' })
  assert.equal(data[19].errors, 1)
})

test('WIB chart intervals span day and year boundaries', () => {
  const rows = [
    {
      label: '2025-12-31T17:00:00Z',
      executions: 1,
      success_rate: 1,
      rejection_rate: 0,
    },
  ]
  for (const [grain, previous] of [
    ['hour', '31/12/2025 23:00'],
    ['day', '31/12/2025 00:00'],
  ]) {
    const data = intervals(rows, grain)
    assert.equal(data.length, 20)
    assert.equal(data[18].label, previous)
    assert.equal(data[19].success, 1)
  }
})

test('request rates round to whole numbers without inventing a comparison', () => {
  assert.equal(roundedRps(46.917), 47)
  assert.equal(roundedRps(46.4), 46)
  assert.equal(roundedRps(undefined), undefined)
})
