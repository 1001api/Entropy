import {
  usePlotArea,
  Bar,
  BarChart,
  ReferenceLine,
  CartesianGrid,
  Legend,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import { roundedRps, wib, wibTime } from './metrics'
import { Expand, ms, number, percent, Summary, tr, L } from './common'

const axis = {
  axisLine: false,
  tickLine: false,
  tick: { fill: 'var(--color-slate-600)', fontSize: 11 },
  tickMargin: 6,
}
const colors = {
  rps: 'var(--color-teal-600)',
  error_rate: 'var(--color-red-700)',
  p50_ms: 'var(--color-teal-600)',
  p95_ms: 'var(--color-blue-700)',
  p99_ms: 'var(--color-fuchsia-700)',
  visitors: 'var(--color-amber-600)',
  open_sessions: 'var(--color-blue-700)',
  in_flight: 'var(--color-teal-600)',
}

function IntervalLinks({rows,hash}) {
  const area=usePlotArea()
  if(!area || !rows.length)return null
  const width=area.width/rows.length
  return rows.map((r,i)=><a key={i} href={hash(i)} tabIndex={-1} aria-label={tr('Inspect {{time}} WIB', { time: wib(r.time) })}>
    <rect x={area.x+i*width} y={area.y} width={width} height={area.height} fill="transparent"/>
  </a>)
}

function Plot({
  filters,
  rows,
  minutes,
  end,
  targets,
  title,
  keys,
  type = 'line',
  format = number,
}) {
  const Chart = type === 'bar' ? BarChart : LineChart
  const hash = (i) =>
    '#report?' + new URLSearchParams({ ...filters, minutes, end, bucket: i })
  return (
    <section className="min-w-0 fullscreen:bg-white fullscreen:p-5" aria-label={title}>
      <header className="flex items-center justify-between gap-2">
        <h3 className="text-sm font-semibold">{title}</h3>
        <Expand label={title} />
      </header>
      <div className="h-[190px] [:fullscreen>&]:h-[80vh]"><ResponsiveContainer width="100%" height="100%">
        <Chart
          className="cursor-pointer [&_g]:pointer-events-none [&_a]:pointer-events-auto"
          data={rows}
          syncId="overview-report"
          margin={{ top: 8, right: 8, bottom: 2, left: 0 }}
        >
          <CartesianGrid
            stroke="var(--color-slate-200)"
            strokeDasharray="3 3"
            vertical={false}
          />
          <XAxis
            {...axis}
            scale="band"
            dataKey="time"
            minTickGap={28}
            tickFormatter={(t) => wibTime(t, minutes < 60 ? 'medium' : 'short')}
          />
          <YAxis {...axis} allowDecimals={keys[0] !== 'rps'} width={58} tickFormatter={format} />
          <Tooltip
            labelFormatter={(t) => wib(t) + ' WIB'}
            formatter={(v, name) => [format(v), name]}
            isAnimationActive={false}
          />
          <Legend iconSize={8} />
          {keys.map((key) =>
            type === 'bar' ? (
              <Bar
                key={key}
                dataKey={key}
                name={'RPS'}
                fill={colors[key]}
                maxBarSize={20}
                isAnimationActive="auto"
                animationDuration={350}
                animationEasing="ease-out"
              />
            ) : (
              <Line
                key={key}
                dataKey={key}
                name={
                  key.startsWith('p')
                    ? key.slice(0, 3).toUpperCase()
                    : tr(key.replace('_', ' '))
                }
                stroke={colors[key]}
                strokeWidth={2}
                dot={{ r: 1.8 }}
                connectNulls={false}
                isAnimationActive="auto"
                animationDuration={350}
                animationEasing="ease-out"
              />
            ),
          )}
          {keys.includes('p95_ms') && (
            <ReferenceLine
              y={targets.p95}
              stroke="var(--color-amber-600)"
              strokeDasharray="5 4"
              ifOverflow="extendDomain"
            />
          )}
          {keys.includes('error_rate') && (
            <ReferenceLine
              y={targets.error / 100}
              stroke="var(--color-amber-600)"
              strokeDasharray="5 4"
              ifOverflow="extendDomain"
            />
          )}
          <IntervalLinks rows={rows} hash={hash}/>
        </Chart>
      </ResponsiveContainer></div>
    </section>
  )
}

export function TrendCharts({ rows = [], minutes, end, targets, filters }) {
  const props = { rows, minutes, end, targets, filters }
  return (
    <>
      <div className="grid gap-5 lg:grid-cols-2">
        <Plot
          {...props}
          title={tr('Requests per second')}
          keys={['rps']}
          format={(value) => number(roundedRps(value))}
          type="bar"
        />
        <Plot
          {...props}
          title={tr('Latency (ms)')}
          keys={['p50_ms', 'p95_ms', 'p99_ms']}
        />
        <Plot
          {...props}
          title={tr('Error rate')}
          keys={['error_rate']}
          format={percent}
        />
        <Plot
          {...props}
          title={tr('Active visitors per interval and concurrency')}
          keys={['visitors', 'open_sessions', 'in_flight']}
        />
      </div>
      <details className="group mt-3">
        <Summary meta={tr('Dashed lines show alert targets')}>
          <L>Inspect an interval</L>
        </Summary>
        <div className="mt-2 grid max-h-72 gap-x-5 overflow-auto sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {rows.map((r, i) => (
            <a
              className="flex items-center justify-between gap-2 border-t border-slate-200 px-1 py-2.5 text-teal-800 hover:bg-slate-50 hover:underline"
              key={i}
              href={
                '#report?' + new URLSearchParams({ ...filters, minutes, end, bucket: i })
              }
            >
              <span>{wibTime(r.time)}</span>
              <span className="text-xs text-slate-600">{tr('{{count}} requests', { count: number(r.requests) })}</span>
            </a>
          ))}
        </div>
      </details>
    </>
  )
}

function ResourceGroup({ title, items }) {
  return (
    <div className="border-t border-slate-200 py-3">
      <h3 className="mb-2 text-sm font-medium">{title}</h3>
      <dl className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
        {items.map(([label, value]) => (
          <div key={label}>
            <dt className="text-xs text-slate-600">{tr(label)}</dt>
            <dd className="mt-1 font-semibold tabular-nums">
              {typeof value === 'number' ? number(value) : value ?? '-'}
            </dd>
          </div>
        ))}
      </dl>
    </div>
  )
}

const size = (value) => value == null ? '-' : number(Math.round(value * 10) / 10) + ' MiB'

export function WorkerResources({ report, worker }) {
  const runtime = report?.runtime || {}
  return (
    <div className="px-2">
      <p className="mb-3 text-xs text-slate-600">
        {tr('{{count}} visitors', { count: number(runtime.population) })} · {tr('{{count}} open sessions', { count: number(runtime.open_sessions) })} ·{' '}
        {tr('{{size}} on disk', { size: size(runtime.database_mb) })}
      </p>
      <ResourceGroup title={tr('Memory')} items={[
        ['Process RAM (RSS)', size(runtime.rss_mb)],
        ['Peak RAM since start', size(runtime.peak_rss_mb)],
        ['Go runtime', size(runtime.go_memory_mb)],
        ['Allocated heap', size(runtime.heap_mb)],
        ['Live heap at last GC', size(runtime.live_heap_mb)],
      ]} />
      <p className="mb-3 text-xs text-slate-600">
        {runtime.rss_mb == null
          ? <L>Process RAM is unavailable on this host.</L>
          : <L>Process RAM includes the dashboard and database cache.</L>}{' '}
        <L>Heap and runtime figures overlap.</L>
      </p>
      <ResourceGroup title={tr('Execution')} items={[
        ['CPU', runtime.cpu_percent == null ? null : number(runtime.cpu_percent) + '%'],
        ['Busy workers', runtime.busy],
        ['Total workers', runtime.workers],
        ['Requests in flight', runtime.in_flight],
        ['Queued saves', runtime.queue],
      ]} />
      <ResourceGroup title={tr('Scheduling')} items={[
        ['Clock speed', runtime.speed == null ? null : number(runtime.speed) + '×'],
        ['Overdue', worker?.overdue],
        ['Oldest delay', worker?.oldest_delay],
        ['P99 dispatch lag (60s)', ms(worker?.p99_lag_ms)],
        ['Peak lag (60s)', ms(worker?.max_lag_ms)],
      ]} />
    </div>
  )
}
