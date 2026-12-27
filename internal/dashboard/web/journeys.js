const exit = null
const label = (action) => (action === exit ? 'Exit' : action)
const byCount = (a, b) => b.count - a.count || a.id.localeCompare(b.id)

export function buildFlow(sessions) {
  const steps = Array.from({ length: 5 }, () => new Map())
  const pairs = new Map()
  for (const session of sessions) {
    const actions = (session.actions || []).slice(0, 5)
    if (session.exited && actions.length < 5) actions.push(exit)
    if (actions.length < 2) continue
    let source
    actions.forEach((action, step) => {
      const column = steps[step]
      if (!column.has(action))
        column.set(action, {
          id: JSON.stringify([step, action]),
          step,
          action,
          name: label(action),
          count: 0,
          outgoing: 0,
        })
      const target = column.get(action)
      target.count++
      if (source) {
        source.outgoing++
        const id = JSON.stringify([step, source.action, action])
        if (!pairs.has(id)) pairs.set(id, { id, source, target, count: 0, visitors: new Set() })
        const pair = pairs.get(id)
        pair.count++
        if (pair.visitors.size < 4 && session.user_id) pair.visitors.add(session.user_id)
      }
      source = target
    })
  }

  const columns = steps
    .filter((c) => c.size)
    .map((column) => {
      const nodes = [...column.values()].filter((n) => n.action !== exit).sort(byCount)
      const last = column.get(exit)
      const limit = last ? 5 : 6
      if (nodes.length > limit) {
        const rest = nodes.splice(limit - 1)
        const step = rest[0].step
        const group = { id: 'others' + step, step, name: 'Others', count: 0 }
        for (const node of rest) {
          node.group = group
          group.count += node.count
        }
        nodes.push(group)
      }
      // Keep the visible actions in place when only traffic ranks change.
      nodes.sort((a, b) => a.id.localeCompare(b.id))
      if (last) nodes.push(last)
      return nodes
    })
  const height = Math.max(3, ...columns.map((c) => c.length)) * 62
  columns.forEach((column, step) => {
    column.forEach((node, i) => {
      node.x = 4 + step * 224
      node.y = 32 + ((i + 0.5) * height) / column.length
    })
  })
  const links = new Map()
  const rows = [...pairs.values()].sort(byCount)
  for (const row of rows) {
    row.share = row.count / row.source.outgoing
    const from = row.source.group || row.source
    const to = row.target.group || row.target
    const id = JSON.stringify([from.id, to.id])
    if (!links.has(id)) links.set(id, { id, from, to, count: 0 })
    row.link = links.get(id)
    row.link.count += row.count
  }
  return { columns, height: height + 36, rows, links: [...links.values()] }
}
