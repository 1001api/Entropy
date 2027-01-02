import { useEffect, useRef, useState } from 'react'
import { ChevronDown, Maximize2, Minimize2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { formatLocale, i18n } from './i18n'

export const tr = (source, values) => i18n.t(`ui|${source}`, { keySeparator: false, defaultValue: source, ...values })

export function L({ children }) {
  const { t } = useTranslation()
  const raw = String(children)
  const source = raw.replace(/\s+/g, ' ').trim()
  const leading = raw.match(/^\s*/)?.[0] || ''
  const trailing = raw.match(/\s*$/)?.[0] || ''
  return leading + t(`ui|${source}`, { keySeparator: false, defaultValue: source }) + trailing
}

let numberFormatter = new Intl.NumberFormat(formatLocale(), { maximumFractionDigits: 3 })
i18n.on('languageChanged', () => {
  numberFormatter = new Intl.NumberFormat(formatLocale(), { maximumFractionDigits: 3 })
})

export function Summary({ children, meta }) {
  return (
    <summary className="px-2 grid min-h-10 w-full cursor-pointer list-none grid-cols-[1fr_auto] items-center gap-3 py-2 rounded-md text-left font-medium text-teal-800 hover:bg-slate-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-teal-700">
      <span className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
        <span>{children}</span>
        {meta && <span className="text-xs text-slate-600">{meta}</span>}
      </span>
      <ChevronDown
        aria-hidden="true"
        size={16}
        className="motion-safe:transition-transform group-open:rotate-180"
      />
    </summary>
  )
}

export const button =
  'inline-flex items-center justify-center gap-2 rounded-md border border-slate-300 bg-white px-3 py-2 text-sm font-medium text-slate-700 enabled:cursor-pointer enabled:hover:bg-slate-50 enabled:active:bg-slate-100 disabled:bg-slate-100 disabled:text-slate-600'
export const link =
  'font-medium text-teal-800 underline decoration-teal-600/50 underline-offset-3 hover:text-teal-950 hover:decoration-current'
export const title = 'text-2xl font-semibold tracking-tight text-slate-950'
export const card = 'min-w-0 rounded-2xl bg-white p-3 shadow-sm sm:p-5'
export const table =
  'w-full text-left text-[13px] [&_th]:bg-slate-50 [&_th]:font-medium [&_th]:text-slate-600 [&_tbody_tr:hover]:bg-slate-50 [&_tr>*]:px-1.5 sm:[&_tr>*]:px-3 [&_tr>*]:py-2 [&_tr>*:last-child]:text-right'

export const number = (value) =>
  value == null
    ? '-'
    : numberFormatter.format(value)
export function Count({ value }) {
  const [shown, set] = useState(value)
  const current = useRef(value)
  useEffect(() => {
    const from = current.current
    if (from === value) return
    function show(n) {
      current.current = n
      set(n)
    }
    if (from == null || value == null || matchMedia('(prefers-reduced-motion: reduce)').matches) {
      show(value)
      return
    }
    const start = performance.now()
    let frame
    function update(now) {
      const t = Math.min(1, Math.max(0, (now - start) / 350))
      show(Math.round(value + (from - value) * (1 - t) ** 3))
      if (t < 1) frame = requestAnimationFrame(update)
    }
    frame = requestAnimationFrame(update)
    return () => cancelAnimationFrame(frame)
  }, [value])
  return number(shown)
}

export const percent = (value) => number(value * 100) + '%'
export const ms = (value) => (value == null ? '-' : number(value) + ' ms')
export function useRows(path, refresh, delay) {
  const [tick, reload] = useState(0)
  const [state, set] = useState({})
  useEffect(() => {
    if (!path) return
    const controller = new AbortController()
    set((prev) =>
      prev.path === path ? { ...prev, loading: true } : { loading: true },
    )
    fetch('/api/' + path, { signal: controller.signal })
      .then((response) => {
        if (!response.ok) throw Error()
        return response.json()
      })
      .then((rows) => set({ path, rows, updated: new Date() }))
      .catch(() => {
        if (!controller.signal.aborted)
          set((prev) => delay != null && prev.path === path
            ? { ...prev, loading: false, error: true }
            : { error: true })
      })
    return () => controller.abort()
  }, [path, refresh, tick])
  useEffect(() => {
    if (!delay || state.loading || !path) return
    const resume = () => {
      if (!document.hidden) reload((n) => n + 1)
    }
    const timer = setTimeout(resume, delay)
    document.addEventListener('visibilitychange', resume)
    return () => {
      clearTimeout(timer)
      document.removeEventListener('visibilitychange', resume)
    }
  }, [state, delay, path])
  return state
}

export function Grains({ value, change }) {
  const { t } = useTranslation()
  const labels = ['minute', 'hour', 'day']
  return (
    <div
      className="inline-flex rounded-lg bg-slate-100 p-1"
      role="group"
      aria-label={t('messages.interval')}
    >
      {labels.map((g) => (
        <button
          className="cursor-pointer rounded-md px-2 py-1.5 text-[13px] font-medium text-slate-600 hover:text-teal-800 aria-pressed:bg-white aria-pressed:font-semibold aria-pressed:ring-1 aria-pressed:ring-teal-700 aria-pressed:text-teal-800 aria-pressed:shadow-xs sm:px-3"
          key={g}
          aria-pressed={value === g}
          onClick={() => change(g)}
        >
          {t(`intervals.${g}`)}
        </button>
      ))}
    </div>
  )
}
export function Message({ state }) {
  const { t } = useTranslation()
  if (state.error)
    return (
      <p className="my-4 text-red-800" role="alert">
        {t('messages.snapshotUnavailable')}
      </p>
    )
  return (
    <p className="my-4 text-slate-600" role="status">
      {state.rows ? t('messages.noRecords') : t('messages.loading')}
    </p>
  )
}

export function Visitor({ id }) {
  return (
    <a className={link} href={'#users/' + id + '/events'}>
      {id}
    </a>
  )
}

export function useStream(key, enabled) {
  const [data, set] = useState({})
  const [status, connect] = useState('Connecting')
  useEffect(() => {
    set({})
    if (!enabled) return
    const stream = new EventSource('/api/events/stream')
    stream.onmessage = (e) => {
      set(JSON.parse(e.data))
      connect('Live')
    }
    stream.onerror = () => connect('Reconnecting')
    return () => stream.close()
  }, [key, enabled])
  return { data, status }
}

export function Expand({ label }) {
  const { t } = useTranslation()
  const [expanded, setExpanded] = useState(false)
  const [error, setError] = useState(false)
  useEffect(() => {
    const reset = () => { if (!document.fullscreenElement) setExpanded(false) }
    document.addEventListener('fullscreenchange', reset)
    return () => document.removeEventListener('fullscreenchange', reset)
  }, [])
  if (!document.fullscreenEnabled) return null
  const Icon = expanded ? Minimize2 : Maximize2
  const text = expanded ? t('messages.exitFullscreen') : t('messages.fullscreen', { label })
  return (
    <button type="button" className="inline-flex size-9 cursor-pointer items-center justify-center rounded-md text-slate-600 hover:bg-slate-100"
      title={text} aria-label={text} onClick={async (event) => {
        try {
          if (expanded) await document.exitFullscreen()
          else await event.currentTarget.closest('section').requestFullscreen()
          setExpanded(!!document.fullscreenElement)
        } catch { setError(true) }
      }}>
      {error ? t('messages.unavailable') : <Icon size={16} aria-hidden="true" />}
    </button>
  )
}
