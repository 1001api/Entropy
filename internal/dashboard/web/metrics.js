import { utcMinute, utcHour, utcDay } from 'd3-time'

const formatter = (timeZone) => new Intl.DateTimeFormat('en-GB', {
  timeZone,
  dateStyle: 'short',
  timeStyle: 'medium',
})

const jakarta = formatter('Asia/Jakarta')

export function dateTime(value, timeZone) {
  const format = timeZone && timeZone !== 'Asia/Jakarta' ? formatter(timeZone) : jakarta
  return format.format(new Date(value)).replace(',', '')
}

export const wib = (value) => dateTime(value, 'Asia/Jakarta')

export const roundedRps = (value) => value == null ? value : Math.round(value)

export function intervals(rows, grain) {
  const interval = { minute: utcMinute, hour: utcHour, day: utcDay }[grain]
  const buckets = new Map(rows.map((row) => [Date.parse(row.label), row]))
  const end = new Date(rows[0].label)
  // Offset from the API bucket to keep daily points aligned to midnight WIB.
  return Array.from({ length: 20 }, (_, i) => {
    const time = interval.offset(end, i - 19)
    const row = buckets.get(+time)
    const label = wib(time).slice(0, 16)
    if (!row) return { label }
    const success = Math.round(row.success_rate * row.executions)
    const rejected = Math.round(row.rejection_rate * row.executions)
    return {
      ...row,
      label,
      success,
      rejected,
      errors: row.executions - success - rejected,
    }
  })
}
