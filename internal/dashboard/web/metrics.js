import { utcMinute, utcHour, utcDay } from 'd3-time'
import { formatLocale } from './i18n.js'

const formatters = new Map()

export function dateTime(value, timeZone, timeStyle = 'medium', includeDate = true) {
  const zone = timeZone || 'Asia/Jakarta'
  const locale = formatLocale()
  const key = `${locale}:${zone}:${timeStyle}:${includeDate}`
  if (!formatters.has(key)) formatters.set(key, new Intl.DateTimeFormat(locale, {
    timeZone: zone,
    dateStyle: includeDate ? 'short' : undefined,
    timeStyle,
  }))
  const format = formatters.get(key)
  return format.format(new Date(value)).replace(',', '')
}

export const wib = (value) => dateTime(value, 'Asia/Jakarta')

export const wibTime = (value, style) => dateTime(value, 'Asia/Jakarta', style, false)

export const roundedRps = (value) => value == null ? value : Math.round(value)

export function intervals(rows, grain) {
  const interval = { minute: utcMinute, hour: utcHour, day: utcDay }[grain]
  const buckets = new Map(rows.map((row) => [Date.parse(row.label), row]))
  const end = new Date(rows[0].label)
  // Offset from the API bucket to keep daily points aligned to midnight WIB.
  return Array.from({ length: 20 }, (_, i) => {
    const time = interval.offset(end, i - 19)
    const row = buckets.get(+time)
    const label = dateTime(time, 'Asia/Jakarta', 'short')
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
