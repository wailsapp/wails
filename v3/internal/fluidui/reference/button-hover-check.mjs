// Run: node reference/button-hover-check.mjs [output directory]
// Uses the vendored shadcn Button and generated Neutral CSS without rebuilding them.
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
const out = path.resolve(process.argv[2] ?? path.join(here, '../artifacts/button-hover/browser'))
const sha256 = bytes => createHash('sha256').update(bytes).digest('hex')
const sources = {
  button: await fs.readFile(path.join(here, 'generated/button.tsx')),
  css: await fs.readFile(path.join(here, 'generated/style.css')),
  theme: await fs.readFile(path.join(here, 'upstream/theme-neutral.json')),
  font: await fs.readFile(path.join(here, '../assets/Inter.ttf')),
}
const bundle = await build({
  stdin: {resolveDir: here, sourcefile: 'button-hover-fixture.tsx', loader: 'tsx', contents: `
    import {createRoot} from 'react-dom/client'
    import {Button} from './generated/button'
    const query = new URLSearchParams(location.search)
    document.documentElement.classList.toggle('dark', query.get('theme') === 'dark')
    const variant = query.get('variant') === 'explicit' ? {variant: 'default'} : {}
    createRoot(document.getElementById('root')).render(
      <Button {...variant} disabled={query.get('disabled') === 'true'}
        style={{position:'absolute',left:32,top:32,width:160}}>Continue</Button>
    )
  `},
  bundle: true, write: false, jsx: 'automatic', format: 'esm',
  define: {'process.env.NODE_ENV': '"production"'},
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

async function settle(page) {
  await page.evaluate(async () => {
    await new Promise(requestAnimationFrame)
    await Promise.all(document.getAnimations().map(animation => animation.finished))
    await new Promise(requestAnimationFrame)
  })
}

async function capture(page, name, density) {
  await settle(page)
  const button = page.locator('button')
  const info = await button.evaluate(node => {
    const css = getComputedStyle(node)
    const rect = node.getBoundingClientRect()
    return {
      styles: Object.fromEntries(Array.from(css, property => [property, css.getPropertyValue(property)])),
      geometry: {x: rect.x, y: rect.y, width: rect.width, height: rect.height},
      hovered: node.matches(':hover'), disabled: node.disabled,
    }
  })
  const png = await button.screenshot({path: path.join(out, `${name}.png`)})
  // Decode the screenshot in the browser's CPU canvas; compare actual RGBA,
  // independent of PNG compression or metadata. Sample clear left padding.
  const image = await page.evaluate(async ({base64, density}) => {
    const blob = await (await fetch(`data:image/png;base64,${base64}`)).blob()
    const bitmap = await createImageBitmap(blob)
    const canvas = new OffscreenCanvas(bitmap.width, bitmap.height)
    const context = canvas.getContext('2d', {willReadFrequently: true})
    context.drawImage(bitmap, 0, 0)
    const pixels = context.getImageData(0, 0, bitmap.width, bitmap.height).data
    const offset = (Math.floor(18 * density) * bitmap.width + Math.floor(12 * density)) * 4
    const result = {width: bitmap.width, height: bitmap.height,
      interiorRGBA: Array.from(pixels.slice(offset, offset + 4)), pixels: Array.from(pixels)}
    bitmap.close()
    return result
  }, {base64: png.toString('base64'), density})
  assert.equal(image.width, 160 * density)
  assert.equal(image.height, 36 * density)
  return {...info, ...image, file: `${name}.png`, pixelSha256: sha256(Buffer.from(image.pixels)),
    computedStyleSha256: sha256(JSON.stringify(info.styles))}
}

function identical(actual, expected, label) {
  const differences = Object.keys(actual.styles).filter(key => actual.styles[key] !== expected.styles[key])
  assert.equal(differences.length, 0, `${label}: computed styles differ: ${differences.slice(0, 8)}`)
  assert.deepEqual(actual.geometry, expected.geometry, `${label}: geometry differs`)
  assert.equal(actual.pixelSha256, expected.pixelSha256, `${label}: screenshot pixels differ`)
}

function evidence(snapshot) {
  const {pixels, styles, ...record} = snapshot
  return {...record, css: Object.fromEntries([
    'background-color', 'color', 'opacity', 'pointer-events', 'font-family', 'font-size',
    'font-weight', 'border-radius', 'transition-duration',
  ].map(key => [key, styles[key]]))}
}

const browserOptions = softwareBrowserOptions()
const report = {scope: 'Vendored browser Button omitted/default equivalence and pointer hover; no native parity claim',
  renderingMode: softwareRenderingMode, platform: process.platform, architecture: process.arch,
  browserOptions, sourceSha256: Object.fromEntries(Object.entries(sources).map(([name, bytes]) => [name, sha256(bytes)])),
  viewport: {width: 320, height: 120}, interiorSampleLogical: {x: 12, y: 18}, cases: []}
let browser
try {
  await fs.mkdir(out, {recursive: true})
  await new Promise((resolve, reject) => server.once('error', reject).listen(0, '127.0.0.1', resolve))
  browser = await chromium.launch(browserOptions)
  report.browser = browser.version()
  for (const theme of ['light', 'dark']) for (const density of [1, 2]) {
    const page = await browser.newPage({viewport: report.viewport, deviceScaleFactor: density})
    const errors = []
    page.on('pageerror', error => errors.push(error.message))
    try {
      for (const disabled of [false, true]) {
        const snapshots = {}
        for (const variant of ['omitted', 'explicit']) {
          await page.goto(`http://127.0.0.1:${server.address().port}/?${new URLSearchParams({theme, variant, disabled})}`)
          await page.locator('button').waitFor()
          await page.evaluate(() => document.fonts.ready)
          assert.equal(await page.evaluate(() => document.fonts.check('500 14px Inter')), true)
          const prefix = `${theme}-${density}x-${disabled ? 'disabled' : 'enabled'}-${variant}`
          await page.mouse.move(300, 100)
          const idle = await capture(page, `${prefix}-idle`, density)
          await page.mouse.move(112, 50)
          const hover = await capture(page, `${prefix}-hover`, density)
          await page.mouse.move(300, 100)
          const leave = await capture(page, `${prefix}-leave`, density)
          assert.equal(idle.hovered, false)
          assert.equal(hover.hovered, !disabled)
          assert.equal(leave.hovered, false)
          identical(leave, idle, `${prefix} pointer leave restores idle`)
          if (disabled) identical(hover, idle, `${prefix} disabled hover`)
          else {
            assert.notEqual(hover.styles['background-color'], idle.styles['background-color'], `${prefix}: enabled hover must change fill`)
            assert.notDeepEqual(hover.interiorRGBA, idle.interiorRGBA, `${prefix}: enabled hover must change interior pixels`)
          }
          snapshots[variant] = {idle, hover, leave}
        }
        for (const state of ['idle', 'hover', 'leave']) identical(snapshots.omitted[state], snapshots.explicit[state], `${theme} ${density}x ${disabled} ${state}`)
        report.cases.push({theme, density, disabled, passed: true,
          variants: Object.fromEntries(Object.entries(snapshots).map(([variant, states]) => [variant,
            Object.fromEntries(Object.entries(states).map(([state, snapshot]) => [state, evidence(snapshot)]))]))})
      }
      assert.deepEqual(errors, [], 'browser page errors')
    } finally { await page.close() }
  }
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
console.log(`${report.passed ? 'PASS' : 'FAIL'}: ${report.cases.length}/8 theme/density/enabled cases; ${path.join(out, 'summary.json')}`)
if (report.error) console.error(report.error)
