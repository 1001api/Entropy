import { createHash } from 'node:crypto'
import { readFileSync, writeFileSync } from 'node:fs'

const html = readFileSync('index.html', 'utf8')
writeFileSync('dist/index.html', html.replace(/\/assets\/main\.(css|js)/g, path => {
  const version = createHash('sha256').update(readFileSync('dist' + path)).digest('hex').slice(0, 16)
  return `${path}?v=${version}`
}))
