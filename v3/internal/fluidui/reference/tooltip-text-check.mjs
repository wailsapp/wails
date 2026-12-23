// Run: node reference/tooltip-text-check.mjs [output directory]
// Pinned shadcn/Radix plain text: body bounds, actual DOM line grouping and open reflow.
import assert from 'node:assert/strict'
import {createHash} from 'node:crypto'
import fs from 'node:fs/promises'
import http from 'node:http'
import path from 'node:path'
import {fileURLToPath} from 'node:url'
import {build} from 'esbuild'
import {chromium} from 'playwright'
import {softwareBrowserOptions, softwareRenderingMode} from './software-browser.mjs'

const here = path.dirname(fileURLToPath(import.meta.url))
const out = path.resolve(process.argv[2] ?? path.join(here, '../artifacts/tooltip-text/browser'))
await fs.mkdir(out, {recursive:true})
await fs.rm(path.join(out, 'summary.json'), {force:true})
const sources = {
  cases: await fs.readFile(path.join(here, '../testdata/tooltip-text.json')),
  fixture: await fs.readFile(path.join(here, 'tooltip-text-scene.tsx')),
  tooltip: await fs.readFile(path.join(here, 'generated/tooltip.tsx')),
  radixTooltip: await fs.readFile(path.join(here, 'node_modules/@radix-ui/react-tooltip/dist/index.mjs')),
  radixPopper: await fs.readFile(path.join(here, 'node_modules/@radix-ui/react-popper/dist/index.mjs')),
  css: await fs.readFile(path.join(here, 'generated/style.css')),
  font: await fs.readFile(path.join(here, '../assets/Inter.ttf')),
}
const cases = JSON.parse(sources.cases)
assert.deepEqual(cases.map(value => value.name), ['short', 'wrapped', 'narrow', 'spaces', 'nonbreaking',
  'whitespace-only', 'soft-hyphen-broken', 'soft-hyphen-unbroken'], 'expected eight shared plain-text fixtures')
const bundle = await build({
  stdin: {resolveDir:here, loader:'tsx', contents:`
    import {createRoot} from 'react-dom/client'
    import {TooltipTextScene} from './tooltip-text-scene'
    createRoot(document.getElementById('root')).render(<TooltipTextScene />)
  `}, bundle:true, write:false, jsx:'automatic', format:'esm',
  define:{'process.env.NODE_ENV':'"production"'},
})
const resources = new Map([
  ['/', ['text/html', '<!doctype html><link rel="stylesheet" href="/style.css"><div id="root"></div><script type="module" src="/app.js"></script>']],
  ['/app.js', ['text/javascript', bundle.outputFiles[0].contents]],
  ['/style.css', ['text/css', sources.css]],
  ['/assets/Inter.ttf', ['font/ttf', sources.font]],
])
const server = http.createServer((request, response) => {
  const resource = resources.get(new URL(request.url, 'http://localhost').pathname)
  if (!resource) { response.writeHead(404).end(); return }
  response.setHeader('Content-Type', resource[0])
  response.end(resource[1])
})

async function readTextLayout(page) {
  const popup = page.locator('[data-id="tooltip-popup"]')
  await popup.waitFor()
  return popup.evaluate(async node => {
    await document.fonts.ready
    await Promise.all(node.getAnimations().map(animation => animation.finished))
    await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))
    const text = node.querySelector('[data-id="tooltip-text"]').firstChild
    const lines = []
    const softHyphens = []
    for (let i = 0; i < text.length; i++) {
      const range = new Range()
      range.setStart(text, i)
      range.setEnd(text, i + 1)
      // After a chosen soft hyphen, Chromium also returns its prior-line rect
      // for the next character. The final client rect belongs to that character.
      const bounds = [...range.getClientRects()].at(-1)
      if (!bounds?.height) continue
      let line = lines.find(value => value.y === bounds.y)
      if (!line) { line = {y:bounds.y, source:'', display:''}; lines.push(line) }
      const character = text.textContent[i]
      line.source += character
      if (character === '\u00ad') {
        softHyphens.push({index:i, visible:bounds.width > 0, width:bounds.width})
        line.display += bounds.width > 0 ? '\u2010' : ''
      } else { line.display += character }
    }
    const style = getComputedStyle(node)
    return {
      bounds:node.getBoundingClientRect().toJSON(), side:node.dataset.side,
      lines:lines.map(line => line.display.replace(/[ \t\r\n\f]+/g, ' ').replace(/^ | $/g, '')),
      sourceLines:lines.map(line => line.source), softHyphens,
      lineTops:lines.map(line => line.y),
      style:{fontFamily:style.fontFamily, fontSize:style.fontSize, lineHeight:style.lineHeight,
        whiteSpace:style.whiteSpace, textWrap:style.textWrap, textWrapStyle:style.textWrapStyle,
        padding:style.padding, boxSizing:style.boxSizing, maxWidth:style.maxWidth},
      fontLoaded:document.fonts.check('12px Inter'),
    }
  })
}

function verifyTextLayout(actual, fixture) {
  const geometryErrors = Object.fromEntries([['x','X'], ['y','Y'], ['width','W'], ['height','H']]
    .map(([field, key]) => [field, Math.abs(actual.bounds[field] - fixture.want[key])]))
  for (const [field, error] of Object.entries(geometryErrors)) assert.ok(error < .1, `${fixture.name}: ${field} differs by ${error}`)
  assert.deepEqual(actual.lines, fixture.lines, `${fixture.name}: balanced lines`)
  assert.equal(actual.side, 'top', `${fixture.name}: placement`)
  assert.equal(actual.fontLoaded, true, 'Inter loaded')
  assert.equal(actual.style.fontSize, '12px', 'tooltip font size')
  assert.equal(actual.style.lineHeight, '16px', 'tooltip line height')
  assert.equal(actual.style.whiteSpace, 'normal', 'CSS normal whitespace')
  assert.equal(actual.style.textWrapStyle, 'balance', 'balanced wrapping')
  assert.equal(actual.style.boxSizing, 'border-box', 'max width includes padding')
  if (fixture.softHyphenVisible !== undefined) {
    assert.equal(actual.softHyphens.length, 1, 'one soft hyphen')
    assert.equal(actual.softHyphens[0].visible, fixture.softHyphenVisible, 'discretionary hyphen visibility')
  }
  for (let i = 1; i < actual.lineTops.length; i++) assert.equal(actual.lineTops[i] - actual.lineTops[i - 1], 16, 'line spacing')
  return geometryErrors
}

async function captureText(page, fixture, theme, density, name = fixture.name) {
  const actual = await readTextLayout(page)
  const geometryErrors = verifyTextLayout(actual, fixture)
  const file = `${name}-${theme}-${density}x.png`
  await page.screenshot({path:path.join(out, file)})
  return {name, fixture:fixture.name, theme, density, file, viewport:page.viewportSize(),
    expected:fixture.want, expectedLines:fixture.lines, ...actual, geometryErrors, passed:true}
}

async function checkOpenReflow(page, baseURL, theme, density) {
  const wide = cases.find(value => value.name === 'wrapped')
  const narrow = cases.find(value => value.name === 'narrow')
  await page.setViewportSize({width:wide.width, height:400})
  await page.goto(`${baseURL}?${new URLSearchParams({case:wide.name, theme})}`)
  verifyTextLayout(await readTextLayout(page), wide)
  const results = []
  for (const fixture of [narrow, wide]) {
    await page.setViewportSize({width:fixture.width, height:400})
    await page.waitForFunction(want => {
      const rect = document.querySelector('[data-id="tooltip-popup"]')?.getBoundingClientRect()
      return rect && Math.abs(rect.width - want.W) < .1 && Math.abs(rect.height - want.H) < .1
    }, fixture.want)
    results.push(await captureText(page, fixture, theme, density, `reflow-${fixture.name}`))
  }
  return results
}

async function captureGlyphPixels(page, clip, file) {
  const png = await page.screenshot({clip, path:path.join(out, file)})
  return page.evaluate(async base64 => {
    const bytes = Uint8Array.from(atob(base64), character => character.charCodeAt(0))
    const bitmap = await createImageBitmap(new Blob([bytes], {type:'image/png'}))
    const canvas = new OffscreenCanvas(bitmap.width, bitmap.height)
    const context = canvas.getContext('2d')
    context.drawImage(bitmap, 0, 0)
    const pixels = context.getImageData(0, 0, bitmap.width, bitmap.height).data
    const digest = await crypto.subtle.digest('SHA-256', pixels)
    bitmap.close()
    return {width:canvas.width, height:canvas.height,
      pixelSha256:Array.from(new Uint8Array(digest), byte => byte.toString(16).padStart(2, '0')).join('')}
  }, png.toString('base64'))
}

async function checkDiscretionaryGlyph(page, baseURL, theme, density) {
  const fixture = cases.find(value => value.name === 'soft-hyphen-broken')
  await page.setViewportSize({width:fixture.width, height:400})
  await page.goto(`${baseURL}?${new URLSearchParams({case:fixture.name, theme})}`)
  const boundaries = []
  for (const maximum of [99, 100]) {
    await page.locator('[data-id="tooltip-popup"]').evaluate((node, width) => node.style.maxWidth = `${width}px`, maximum)
    const value = await readTextLayout(page)
    const expected = maximum === 99 ? fixture : cases.find(value => value.name === 'soft-hyphen-unbroken')
    assert.deepEqual(value.lines, expected.lines, `soft hyphen boundary at ${maximum}px`)
    assert.equal(value.bounds.width, maximum, 'boundary maximum width')
    assert.equal(value.bounds.height, expected.want.H, 'boundary line count')
    boundaries.push({maximum, ...value})
  }
  await page.locator('[data-id="tooltip-popup"]').evaluate((node, width) => node.style.maxWidth = `${width}px`, fixture.maxWidth)
  const actual = await readTextLayout(page)
  verifyTextLayout(actual, fixture)
  const bounds = actual.bounds
  const clip = {x:bounds.x + 12, y:bounds.y + 6, width:bounds.width - 24, height:16}
  const variants = []
  for (const [name, hyphen] of [['discretionary', null], ['u2010', '\u2010'], ['hyphen-minus', '-']]) {
    if (hyphen !== null) await page.locator('[data-id="tooltip-popup"]').evaluate(async (node, {hyphen, width}) => {
      node.style.width = `${width}px`
      node.querySelector('[data-id="tooltip-text"]').replaceChildren('extra' + hyphen,
        document.createElement('br'), 'ordinary', document.createElement('br'), 'words')
      await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))
    }, {hyphen, width:bounds.width})
    const file = `glyph-${name}-${theme}-${density}x.png`
    variants.push({name, file, ...await captureGlyphPixels(page, clip, file)})
  }
  assert.equal(variants[0].pixelSha256, variants[1].pixelSha256, 'discretionary glyph matches U+2010 pixels')
  assert.notEqual(variants[0].pixelSha256, variants[2].pixelSha256, 'discretionary glyph differs from hyphen-minus pixels')
  const advances = await page.evaluate(() => {
    const context = document.createElement('canvas').getContext('2d')
    context.font = '12px Inter'
    return {u2010:context.measureText('\u2010').width, hyphenMinus:context.measureText('-').width}
  })
  return {theme, density, variants, advances, boundaries, discretionaryAdvance:actual.softHyphens[0].width, passed:true}
}

const browserOptions = softwareBrowserOptions()
const report = {scope:'Opt-in plain tooltip text: browser bounds, line grouping and open resize; no whole-image Go/browser pixel parity claim',
  exclusions:['Rich composition', 'Inherited RTL/direction', 'Font fallback', 'Zero MaxWidth and explicit manual bounds retain Go legacy behavior', 'More than six balanced lines are outside these fixtures'],
  renderingMode:softwareRenderingMode, browserOptions, platform:process.platform, architecture:process.arch,
  provider:{delayDuration:700, skipDelayDuration:300, fixtureDefaultOpen:true},
  sourceSha256:Object.fromEntries(Object.entries(sources).map(([name, bytes]) => [name, createHash('sha256').update(bytes).digest('hex')])),
  cases:[], reflow:[], discretionaryGlyph:[]}
let browser
try {
  await new Promise((resolve, reject) => server.once('error', reject).listen(0, '127.0.0.1', resolve))
  browser = await chromium.launch(browserOptions)
  report.browser = browser.version()
  report.radixTooltip = JSON.parse(await fs.readFile(path.join(here, 'node_modules/@radix-ui/react-tooltip/package.json'))).version
  report.radixPopper = JSON.parse(await fs.readFile(path.join(here, 'node_modules/@radix-ui/react-popper/package.json'))).version
  const baseURL = `http://127.0.0.1:${server.address().port}/`
  for (const theme of ['light', 'dark']) for (const density of [1, 2]) {
    const page = await browser.newPage({viewport:{width:400, height:400}, deviceScaleFactor:density})
    const errors = []
    page.on('pageerror', error => errors.push(error.message))
    try {
      for (const fixture of cases) {
        await page.setViewportSize({width:fixture.width, height:400})
        await page.goto(`${baseURL}?${new URLSearchParams({case:fixture.name, theme})}`)
        report.cases.push(await captureText(page, fixture, theme, density))
      }
      report.reflow.push(...await checkOpenReflow(page, baseURL, theme, density))
      report.discretionaryGlyph.push(await checkDiscretionaryGlyph(page, baseURL, theme, density))
      assert.deepEqual(errors, [], 'browser page errors')
    } finally { await page.close() }
  }
  report.stats = {captures:report.cases.length + report.reflow.length + report.discretionaryGlyph.length * 3, fixtureChecks:report.cases.length,
    reflowChecks:report.reflow.length,
    discretionaryGlyphChecks:report.discretionaryGlyph.length,
    maximumGeometryError:Math.max(...[...report.cases, ...report.reflow].flatMap(value => Object.values(value.geometryErrors)))}
  report.passed = true
} catch (error) {
  report.passed = false
  report.error = error.stack
  process.exitCode = 1
} finally {
  try { await browser?.close() } finally {
    if (server.listening) await new Promise(resolve => server.close(resolve))
    await fs.writeFile(path.join(out, 'summary.json'), JSON.stringify(report, null, 2) + '\n')
  }
}
console.log(`${report.passed ? 'PASS' : 'FAIL'}: ${report.cases.length}/${cases.length * 4} tooltip text fixtures, ${report.reflow.length}/8 open reflows, ${report.discretionaryGlyph.length}/4 glyph checks; ${path.join(out, 'summary.json')}`)
if (report.error) console.error(report.error)
