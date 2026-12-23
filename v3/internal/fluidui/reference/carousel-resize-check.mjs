// Run from any directory: node reference/carousel-resize-check.mjs [output directory]
// Observe the actual pinned shadcn/Embla component; no Go geometry or physics oracle.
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
const out = path.resolve(process.argv[2] ?? path.join(here, '../artifacts/carousel-resize/browser'))
const sources = {
  cases: await fs.readFile(path.join(here, '../testdata/carousel-resize.json')),
  carousel: await fs.readFile(path.join(here, 'generated/carousel.tsx')),
  embla: await fs.readFile(path.join(here, 'node_modules/embla-carousel/esm/embla-carousel.esm.js')),
  css: await fs.readFile(path.join(here, 'generated/style.css')),
  font: await fs.readFile(path.join(here, '../assets/Inter.ttf')),
}
const fixtures = JSON.parse(sources.cases)
const bundle = await build({
  stdin: {resolveDir: here, sourcefile: 'carousel-resize-fixture.tsx', loader: 'tsx', contents: `
    import {createRoot} from 'react-dom/client'
    import {Carousel, CarouselContent, CarouselItem, CarouselPrevious, CarouselNext} from './generated/carousel'
    import fixtures from '../testdata/carousel-resize.json'
    const query = new URLSearchParams(location.search)
    const f = fixtures.find(f => f.name === query.get('case'))
    document.documentElement.classList.toggle('dark', query.get('theme') === 'dark')
    createRoot(document.getElementById('root')).render(
      <Carousel data-fixture="carousel" setApi={api => {window.carouselResize = {api}}}
        opts={{loop:f.loop, startIndex:f.index}} orientation={f.vertical ? 'vertical' : 'horizontal'}
        style={{position:'absolute',left:60,top:60,...f.before}}>
        <CarouselContent style={{height:f.before.height + (f.vertical ? 16 : 0)}}>
          {[0,1,2].map(index => <CarouselItem key={index}>
            <div data-slide={index} style={{height:'100%',display:'grid',placeItems:'center',
              border:'1px solid var(--border)',borderRadius:12,background:'var(--card)'}}>
              <span>Slide {index + 1}</span>
            </div>
          </CarouselItem>)}
        </CarouselContent>
        <CarouselPrevious /><CarouselNext />
      </Carousel>
    )
  `}, bundle: true, write: false, jsx: 'automatic', format: 'esm',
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

async function readState(page) {
  return page.evaluate(() => {
    const {api} = window.carouselResize
    const engine = api.internalEngine()
    const root = api.rootNode().getBoundingClientRect()
    const bounds = node => {
      const b = node.getBoundingClientRect()
      return {x:b.x-root.x, y:b.y-root.y, width:b.width, height:b.height}
    }
    return {index:api.selectedScrollSnap(), count:api.scrollSnapList().length,
      previous:api.canScrollPrev(), next:api.canScrollNext(), loop:engine.options.loop,
      dragging:engine.dragHandler.pointerDown(), offset:engine.offsetLocation.get(),
      target:engine.target.get(), viewport:{width:root.width,height:root.height},
      slides:Array.from(document.querySelectorAll('[data-slide]'), node => ({id:node.dataset.slide,...bounds(node)}))}
  })
}

async function settle(page) {
  await page.waitForFunction(() => {
    const e = window.carouselResize.api.internalEngine()
    return !e.dragHandler.pointerDown() && Math.abs(e.target.get()-e.offsetLocation.get()) < .001
  })
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))))
}

async function drag(page, fixture, distance) {
  const b = await page.locator('[data-slot="carousel-content"]').boundingBox()
  const start = {x:b.x+b.width*(fixture.vertical ? .5 : .8), y:b.y+b.height*(fixture.vertical ? .8 : .5)}
  const end = {x:start.x+(fixture.vertical ? 0 : distance), y:start.y+(fixture.vertical ? distance : 0)}
  await page.mouse.move(start.x, start.y)
  await page.mouse.down()
  await page.mouse.move(end.x, end.y, {steps:8})
  return {start,end}
}

async function resizeDuringDrag(page, fixture) {
  return page.evaluate(f => {
    const {api} = window.carouselResize
    const oldEngine = api.internalEngine()
    const root = document.querySelector('[data-fixture="carousel"]')
    Object.assign(root.style, {width:f.after.width+'px',height:f.after.height+'px'})
    api.containerNode().style.height = (f.after.height+(f.vertical ? 16 : 0))+'px'
    // Real DOM layout changes first; Embla rebuilds from measured geometry.
    root.getBoundingClientRect()
    api.reInit()
    return {engineReplaced:oldEngine !== api.internalEngine()}
  }, fixture)
}

async function checkFixture(page, fixture, theme, density) {
  await page.goto(`http://127.0.0.1:${server.address().port}/?${new URLSearchParams({case:fixture.name,theme})}`)
  await page.waitForFunction(() => window.carouselResize?.api)
  await page.evaluate(() => document.fonts.ready)
  await settle(page)
  const idle = await readState(page)
  assert.equal(idle.index, fixture.index)
  const pointer = await drag(page, fixture, fixture.drag)
  if (Math.abs(fixture.drag) > 10) {
    await page.waitForFunction(offset => Math.abs(window.carouselResize.api.internalEngine().offsetLocation.get()-offset)>1, idle.offset)
  }
  const dragging = await readState(page)
  assert.equal(dragging.dragging, true, 'fixture must establish a live Embla drag')
  const prefix = `${fixture.name}-${theme}-${density}x`
  await page.screenshot({path:path.join(out, `${prefix}-dragging.png`)})
  const resize = await resizeDuringDrag(page, fixture)
  await settle(page)
  const resized = await readState(page)
  assert.equal(resize.engineReplaced, true)
  assert.deepEqual(resized.viewport, fixture.after)
  assert.equal(resized.dragging, false, 'reInit must release the old drag handler')
  assert.equal(resized.index, dragging.index, 'resize must keep the selected snap')
  await page.screenshot({path:path.join(out, `${prefix}-resized.png`)})
  await page.mouse.up()
  await settle(page)
  const released = await readState(page)
  assert.deepEqual(released, resized, 'stale release must not navigate or move rebuilt geometry')
  await page.screenshot({path:path.join(out, `${prefix}-released.png`)})
  const fresh = await drag(page, fixture, -(fixture.vertical ? fixture.after.height : fixture.after.width)*.7)
  await page.mouse.up()
  await settle(page)
  const freshReleased = await readState(page)
  assert.notEqual(freshReleased.index, resized.index, 'new gesture must still navigate after reInit')
  return {name:fixture.name,theme,density,pointer,fresh,resize,idle,dragging,resized,released,freshReleased,passed:true}
}

const browserOptions = softwareBrowserOptions()
const report = {scope:'Actual Embla drag → DOM resize/reInit → stale release; independent browser state, no Go trajectory or pixel parity claim',
  renderingMode:softwareRenderingMode, browserOptions, platform:process.platform, architecture:process.arch,
  sourceSha256:Object.fromEntries(Object.entries(sources).map(([name,bytes]) => [name,createHash('sha256').update(bytes).digest('hex')])),
  viewport:{width:640,height:560}, cases:[]}
let browser
try {
  await fs.mkdir(out, {recursive:true})
  await new Promise((resolve,reject) => server.once('error',reject).listen(0,'127.0.0.1',resolve))
  browser = await chromium.launch(browserOptions)
  report.browser = browser.version()
  report.embla = JSON.parse(await fs.readFile(path.join(here,'node_modules/embla-carousel/package.json'))).version
  assert.equal(report.embla, '8.6.0')
  const cdp = await browser.newBrowserCDPSession()
  report.gpuFeatures = (await cdp.send('SystemInfo.getInfo')).gpu.featureStatus
  assert.match(report.gpuFeatures.gpu_compositing, /^disabled/, 'GPU compositing must be disabled')
  await cdp.detach()
  for (const theme of ['light','dark']) for (const density of [1,2]) {
    const page = await browser.newPage({viewport:report.viewport,deviceScaleFactor:density})
    page.setDefaultTimeout(5000)
    const errors = []
    page.on('pageerror', error => errors.push(error.message))
    try {
      for (const fixture of fixtures) report.cases.push(await checkFixture(page,fixture,theme,density))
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
    await fs.writeFile(path.join(out,'summary.json'), JSON.stringify(report,null,2)+'\n')
  }
}
console.log(`${report.passed ? 'PASS' : 'FAIL'}: ${report.cases.length}/${fixtures.length*4} cases; ${path.join(out,'summary.json')}`)
if (report.error) console.error(report.error)
