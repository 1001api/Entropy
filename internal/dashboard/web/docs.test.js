import test from 'node:test'
import assert from 'node:assert/strict'
import { buildSync } from 'esbuild'

async function loadDocs() {
  const { outputFiles } = buildSync({
    stdin: {
      contents: `import { Docs } from './docs'
        import { renderToStaticMarkup } from 'react-dom/server.edge'
        export default path => renderToStaticMarkup(<Docs path={path} />)`,
      loader: 'jsx', resolveDir: process.cwd(),
    },
    jsx: 'automatic', format: 'esm', bundle: true, write: false,
    define: { 'process.env.NODE_ENV': '"production"' },
  })
  const { default: render } = await import('data:text/javascript;base64,' + Buffer.from(outputFiles[0].contents).toString('base64'))
  return render
}

const render = await loadDocs()

test('every docs link renders its own guide', () => {
  const home = render('docs')
  const links = new Map([...home.matchAll(/href="#(docs\/[^"]+)"[^>]*>([^<]+)/g)].map(([, path, name]) => [path, name]))
  assert.ok(links.size >= 20)
  for (const [path, name] of links) assert.ok(render(path).includes('>' + name + '</h1>'), path)
})

test('the six worked examples agree with the documented inputs', () => {
  const example = slug => render('docs/' + slug).match(/<figure[\s\S]*?<\/figure>/)[0].replace(/<[^>]*>/g, '')
  assert.match(example('action-probabilities'), /71\.4%.*23\.8%.*4\.8%/)
  assert.match(example('feedback-across-a-visit'), /21\.5%.*fatigue 0\.024.*frustration 0\.2.*leave odds 0\.274/)
  assert.match(example('time-and-scheduling'), /2\.5 simulated hours.*median proposed delay is 9/)
  assert.match(example('population-and-randomness'), /2 of 10/)
  assert.match(example('counting-and-conversion'), /60%.*66\.7%.*40%/)
  assert.match(example('rates-percentiles-and-anomalies'), /P95220 ms.*Latency spike.*Threshold 190 ms/)
})

test('reference includes nested YAML keys and every simulation control', () => {
  const yaml = render('docs/yaml-reference')
  for (const key of ['think_time.from', 'think_median', 'zipf_exponent', 'return_interval', 'modifiers[].multiply', 'append.KEY.limit', 'metrics.NAME.add']) {
    assert.ok(yaml.includes(key), key)
  }
  const api = render('docs/api-reference')
  for (const action of ['select', 'create', 'start', 'stop', 'pause', 'resume', 'restart', 'speed', 'trigger-event', 'pause-event', 'resume-event', 'end-event', 'skip', 'reset']) {
    assert.ok(api.includes('POST /api/simulation/' + action), action)
  }
})
