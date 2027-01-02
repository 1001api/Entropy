import { useEffect, useState } from 'react'
import { L, button, tr } from './common'

const fields = ['persona', 'action', 'endpoint', 'outcome']
export const times = ['1', '5', '15', '60', '360']

export function Filters({ filters = {}, change, configPath }) {
  const [draft, setDraft] = useState(filters)
  const [saved, setSaved] = useState([])
  const [name, setName] = useState('')
  const [selectedName, setSelectedName] = useState('')
  const key = 'sim.saved-views.' + configPath
  useEffect(() => setDraft(filters), [filters, configPath])
  useEffect(() => {
    try {
      const views = JSON.parse(localStorage.getItem(key) || '[]')
      setSaved(
        views.filter(
          (v) =>
            typeof v?.name === 'string' &&
            times.includes(v.filters?.minutes) &&
            Object.entries(v.filters).every(
              ([key, value]) => [...fields, 'minutes'].includes(key) && typeof value === 'string',
            ),
        ),
      )
    } catch {
      setSaved([])
    }
  }, [key])
  function persist(next) {
    setSaved(next)
    try {
      localStorage.setItem(key, JSON.stringify(next))
    } catch {
      /* Keep saved views for this page. */
    }
  }
  return (
    <form
      className="min-w-0 border-b border-slate-200 pb-4"
      aria-label={tr('Dashboard filters')}
      onSubmit={(event) => {
        event.preventDefault()
        change(Object.fromEntries(Object.entries(draft).filter(([, value]) => value)))
      }}
    >
      <div className="flex min-w-0 flex-wrap items-end gap-3">
        <label className="grid min-w-0 gap-1 text-xs font-medium text-slate-700">
          <L>Time range</L>
          <select
            className="min-h-10 max-w-full rounded-md border border-slate-300 bg-white px-2.5 text-sm"
            value={draft.minutes}
            onChange={(event) => {
              setSelectedName('')
              change({ ...filters, minutes: event.target.value })
            }}
          >
            {times.map((minutes) => (
              <option key={minutes} value={minutes}>
                {tr(minutes === '1' ? '{{count}} minute' : '{{count}} minutes', { count: minutes })}
              </option>
            ))}
          </select>
        </label>
        <label className="grid min-w-32 max-w-sm flex-1 gap-1 text-xs font-medium text-slate-700">
          <L>Saved view</L>
          <select
            className="min-h-10 min-w-0 max-w-full rounded-md border border-slate-300 bg-white px-2.5 text-sm"
            value={selectedName}
            onChange={(event) => {
              setSelectedName(event.target.value)
              const view = saved.find((item) => item.name === event.target.value)
              if (view)
                change(Object.fromEntries(Object.entries(view.filters).filter(([, v]) => v)))
            }}
          >
            <option value=""><L>Choose a view</L></option>
            {saved.map((view) => (
              <option value={view.name} key={view.name}>
                {view.name}
              </option>
            ))}
          </select>
        </label>
      </div>
      <details className="group mt-3">
        <summary className="min-h-10 cursor-pointer wrap-anywhere rounded-md py-2 text-sm font-medium text-teal-800 underline underline-offset-2 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-teal-700">
          <L>Optional filters</L>
          {fields.some((field) => filters[field])
            ? ' · ' +
              fields
                .filter((field) => filters[field])
                .map((field) => tr(field) + ' ' + filters[field])
                .join(' · ')
            : ''}
        </summary>
        <div className="grid min-w-0 gap-3 pt-2 sm:grid-cols-2 xl:grid-cols-4">
          {fields.map((field) => (
            <label
              className="grid min-w-0 gap-1 text-xs font-medium capitalize text-slate-700"
              key={field}
            >
              <L>{field}</L>
              <input
                className="min-h-10 min-w-0 w-full rounded-md border border-slate-300 bg-white px-2.5 text-sm"
                placeholder={tr(field === 'endpoint' ? 'GET /products' : 'Exact name')}
                value={draft[field] || ''}
                onChange={(event) => setDraft({ ...draft, [field]: event.target.value })}
              />
            </label>
          ))}
        </div>
        <div className="mt-3 flex min-w-0 flex-wrap items-end gap-3">
          <label className="grid min-w-0 flex-1 gap-1 text-xs font-medium text-slate-700">
            <L>Name this view</L>
            <input
              className="min-h-10 min-w-0 w-full rounded-md border border-slate-300 bg-white px-2.5 text-sm"
              value={name}
              onChange={(event) => setName(event.target.value)}
            />
          </label>
          <button
            className={button}
            type="button"
            disabled={!name.trim()}
            onClick={() => {
              const clean = name.trim()
              persist([
                ...saved.filter((view) => view.name !== clean),
                { name: clean, filters: draft },
              ])
              setName('')
              setSelectedName(clean)
            }}
          >
            <L>Save view</L>
          </button>
          {!!selectedName && (
            <button
              className={button}
              type="button"
              onClick={() => {
                persist(saved.filter((item) => item.name !== selectedName))
                setSelectedName('')
              }}
            >
              <L>Delete selected</L>
            </button>
          )}
          <button className={button} type="submit">
            <L>Apply filters</L>
          </button>
          <button
            className={button}
            type="button"
            onClick={() => {
              setSelectedName('')
              change({ minutes: filters.minutes })
            }}
          >
            <L>Clear filters</L>
          </button>
        </div>
      </details>
    </form>
  )
}
