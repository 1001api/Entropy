import { useEffect, useMemo, useRef, useState } from 'react'
import { ArrowDown, ArrowRight, ArrowUp, ChevronRight, X } from 'lucide-react'
import { L, Count, Visitor, button, link, number, table, tr } from './common'
import { buildFlow } from './journeys.js'

const field = 'rounded-md border border-slate-300 bg-white px-2 py-2 text-sm'
const share = (n) => number(Math.round(n * 1000) / 10) + '%'
const nodeName = (node) => node.action ?? tr(node.name)
const pathName = (edge) => nodeName(edge.from) + ' ' + tr('to') + ' ' + nodeName(edge.to)
const matches = (edge, id) => [edge.id, edge.from.id, edge.to.id].includes(id)

function Diagram({ flow, active, preview, select }) {
  const { columns, links, height } = flow
  const [previous, remember] = useState(links)
  useEffect(() => {
    const timer = setTimeout(() => remember(links), 550)
    return () => clearTimeout(timer)
  }, [links])
  const fading = previous.filter((old) => !links.some((e) => e.id === old.id))
  const width = Math.max(2, columns.length) * 224 - 88
  const peak = Math.max(1, ...links.map((e) => e.count))
  function interactive(item, description) {
    return {
      role: 'button',
      tabIndex: 0,
      'aria-label': description,
      onMouseEnter: () => preview(item.id),
      onMouseLeave: () => preview(null),
      onFocus: () => preview(item.id),
      onBlur: () => preview(null),
      onClick: () => select(item.id),
      onKeyDown: (e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault()
          select(item.id)
        }
      },
    }
  }
  const emphasis = (item) =>
    !active || item.id === active || links.some((e) => matches(e, active) && matches(e, item.id))
  return (
    <div className="overflow-x-auto">
      <svg
        role="group"
        aria-label={tr('Session paths by step')}
        className="mx-auto w-full journey"
        style={{ minWidth: width * 0.89, maxWidth: width * 1.18 }}
        viewBox={`0 0 ${width} ${height}`}
      >
        {[...links, ...fading]
          .sort((a, b) => a.id.localeCompare(b.id))
          .map((edge) => {
            const { from, to, count, id } = edge
            const gone = fading.includes(edge)
            const desc = pathName(edge) + ' · ' + tr('{{count}} sessions', { count: number(count) })
            const x = from.x + 128
            const d = `M ${x} ${from.y} C ${x + 48} ${from.y}, ${to.x - 48} ${to.y}, ${to.x} ${to.y}`
            return (
              <g
                key={id}
                {...(!gone && interactive(edge, desc))}
                fill="none"
                stroke={to.action === null ? 'var(--color-slate-300)' : 'var(--color-teal-700)'}
                opacity={gone ? 0 : !active ? 0.38 : matches(edge, active) ? 0.9 : 0.09}
                pointerEvents={gone ? 'none' : 'stroke'}
              >
                <title>{desc}</title>
                <path d={d} strokeWidth={gone ? 0 : Math.max(2, (34 * count) / peak)} />
                <path d={d} stroke="transparent" strokeWidth="14" />
              </g>
            )
          })}
        {columns.map((column, i) => (
          <text key={i} x={column[0].x + 8} y={18} fontSize="13" className="fill-slate-600">
            <L>Step</L> {i + 1}
          </text>
        ))}
        {columns.flat().map((node) => {
          const desc = nodeName(node) + ' · ' + tr('{{count}} sessions', { count: number(node.count) })
          const focused = active === node.id
          return (
            <g
              key={node.id}
              {...interactive(node, desc)}
              style={{ transform: `translate(${node.x}px,${node.y - 24}px)` }}
              opacity={emphasis(node) ? 1 : 0.45}
            >
              <title>{desc}</title>
              <rect
                width="128"
                height="48"
                rx="6"
                className={node.action === null ? 'fill-slate-100' : 'fill-teal-100'}
                stroke={focused ? 'var(--color-teal-700)' : 'none'}
              />
              <foreignObject width="128" height="48">
                <div className="px-2.5 py-1 text-[13px]">
                  <div className="truncate font-medium">{nodeName(node)}</div>
                  <div className="text-slate-700">
                    <Count value={node.count} />
                  </div>
                </div>
              </foreignObject>
            </g>
          )
        })}
      </svg>
    </div>
  )
}

export function JourneyFlow({ sessions }) {
  const flow = useMemo(() => buildFlow(sessions), [sessions])
  const [selected, pin] = useState(null)
  const [hover, preview] = useState(null)
  const [expanded, expand] = useState(null)
  const [search, query] = useState('')
  const [visible, show] = useState(50)
  const [step, filter] = useState('')
  const [exits, limit] = useState(false)
  const [sort, order] = useState({ key: 'count', direction: -1 })
  const inspector = useRef(null)
  const selection =
    flow.links.find((e) => e.id === selected) || flow.columns.flat().find((n) => n.id === selected)

  function choose(id) {
    pin(id)
    preview(null)
    expand(null)
    query('')
    filter('')
    limit(false)
    if (id) inspector.current.focus()
  }
  const rows = useMemo(
    () =>
      flow.rows
        .filter(
          (r) =>
            (!selection || matches(r.link, selection.id)) &&
            (!step || r.target.step === +step) &&
            (!exits || r.target.action === null) &&
            [r.source, r.target].some((n) =>
              nodeName(n).toLowerCase().includes(search.trim().toLowerCase()),
            ),
        )
        .sort((a, b) => sort.direction * (a[sort.key] - b[sort.key])),
    [flow, selection, step, exits, search, sort],
  )
  const current = rows.find((r) => r.id === expanded)
  const active =
    (flow.links.some((e) => matches(e, hover)) && hover) || selection?.id || current?.link.id
  if (!flow.rows.length)
    return (
      <p className="mt-4 text-slate-600"><L>No transitions in this window. Try a longer time range.</L></p>
    )
  return (
    <>
      <p className="mt-4 text-xs text-slate-600">
        <L>First five steps of paths with transitions. Wider lines mean more sessions. Select a step
        action or line to inspect it.</L>
      </p>
      <Diagram flow={flow} active={active} preview={preview} select={choose} />
      <div className="mt-4 border-t border-slate-200 pt-4">
        <div className="flex flex-wrap items-center gap-3">
          <h3 ref={inspector} tabIndex={-1} className="font-semibold">
            <L>Inspect transitions</L>{' '}
            <span className="font-normal text-slate-600">({number(rows.length)})</span>
          </h3>
          {selection && (
            <button className={button + ' max-w-full'} onClick={() => choose(null)}>
              {selection.from ? pathName(selection) : nodeName(selection)} · <L>Step</L>{' '}
              {(selection.from || selection).step + 1} <X size={14} aria-label={tr('Clear selection')} />
            </button>
          )}
        </div>
        <div className="my-3 flex flex-wrap items-center gap-3">
          <input
            type="search"
            className={field + ' min-w-0 max-w-full'}
            placeholder={tr('Search actions')}
            aria-label={tr('Search actions')}
            value={search}
            onChange={(e) => query(e.target.value)}
          />
          <select
            className={field}
            aria-label={tr('Transition step')}
            value={step}
            onChange={(e) => filter(e.target.value)}
          >
            <option value=""><L>All steps</L></option>
            {[1, 2, 3, 4].map((i) => (
              <option key={i} value={i}>
                <L>Step</L> {i} <L>to</L> {i + 1}
              </option>
            ))}
          </select>
          <label className="flex items-center gap-2">
            <input type="checkbox" checked={exits} onChange={(e) => limit(e.target.checked)} />
            <L>Exits only</L>
          </label>
        </div>
        <p className="mb-2 text-xs text-slate-600">
          <L>Share is the percentage of observed next steps from the same action at that step, before
          filters.</L>
        </p>
        <div className="max-h-96 overflow-auto">
          <table className={table}>
            <thead className="sticky top-0">
              <tr>
                <th><L>Transition</L></th>
                <th><L>Step</L></th>
                {['count', 'share'].map((key) => {
                  const Icon = sort.direction === 1 ? ArrowUp : ArrowDown
                  return (
                    <th
                      key={key}
                      className="text-right"
                      aria-sort={
                        sort.key !== key
                          ? 'none'
                          : sort.direction === 1
                            ? 'ascending'
                            : 'descending'
                      }
                    >
                      <button
                        className="inline-flex cursor-pointer items-center gap-1"
                        onClick={() =>
                          order({ key, direction: sort.key === key ? -sort.direction : -1 })
                        }
                      >
                        {tr(key === 'count' ? 'Sessions' : 'Share')}
                        {sort.key === key && <Icon size={13} />}
                      </button>
                    </th>
                  )
                })}
              </tr>
            </thead>
            <tbody>
              {rows.slice(0, visible).map((r) => (
                <Transition
                  key={r.id}
                  row={r}
                  open={r === current}
                  toggle={() => expand(r === current ? null : r.id)}
                  preview={preview}
                  rows={flow.rows}
                />
              ))}
            </tbody>
          </table>
          {rows.length > visible && (
            <button className={button + ' mt-2'} onClick={() => show(visible + 50)}>
              <L>Show more transitions</L>
            </button>
          )}
          {!rows.length && (
            <p className="py-4 text-slate-600">
              <L>No matching transitions.</L>{' '}
              <button className={link} onClick={() => choose(null)}>
                <L>Reset inspector</L>
              </button>
            </p>
          )}
        </div>
      </div>
    </>
  )
}

function Transition({ row, open, toggle, preview, rows }) {
  const { source, target, count, visitors } = row
  return (
    <>
      <tr
        className={open ? 'bg-teal-100' : ''}
        onMouseEnter={() => preview(row.link.id)}
        onMouseLeave={() => preview(null)}
      >
        <td>
          <button
            className="flex cursor-pointer items-center gap-2 text-left font-medium text-teal-800"
            aria-expanded={open}
            onClick={toggle}
            onFocus={() => preview(row.link.id)}
            onBlur={() => preview(null)}
          >
            <ChevronRight
              size={15}
              className={'shrink-0 motion-safe:transition-transform ' + (open ? 'rotate-90' : '')}
            />
            <span>{source.name}</span>
            <ArrowRight size={14} aria-label={tr('to')} className="shrink-0" />
            <span>{nodeName(target)}</span>
          </button>
        </td>
        <td className="whitespace-nowrap">
          {target.step} <L>to</L> {target.step + 1}
        </td>
        <td className="text-right">{number(count)}</td>
        <td>{share(row.share)}</td>
      </tr>
      {open && (
        <tr>
          <td colSpan={4}>
            <div className="text-left pb-2">
              <h4 className="font-medium">
                {tr('Next steps from {{name}}', { name: source.name })} · {tr('{{count}} sessions', { count: number(source.outgoing) })}
              </h4>
              {rows
                .filter((r) => r.source === source)
                .map((r) => (
                  <div key={r.id} className="mt-2 grid grid-cols-[1fr_2fr_4rem] items-center gap-3">
                    {nodeName(r.target)}
                    <div className="h-2 rounded bg-slate-100">
                      <div
                        className="h-full rounded bg-teal-700"
                        style={{ width: share(r.share) }}
                      />
                    </div>
                    <span className="text-right">{share(r.share)}</span>
                  </div>
                ))}
              {!!visitors.size && (
                <div className="mt-3 flex flex-wrap gap-3">
                  <L>Example visitors</L>{' '}
                  {[...visitors].map((id) => (
                    <Visitor key={id} id={id} />
                  ))}
                </div>
              )}
            </div>
          </td>
        </tr>
      )}
    </>
  )
}
