// Run: node reference/carousel-drag-reference.mjs [output directory]
// Golden rows are copied from the branch; this runner never rewrites them.
import assert from 'node:assert/strict'
import {createHash} from 'node:crypto'
import fs from 'node:fs/promises'
import http from 'node:http'
import path from 'node:path'
import {fileURLToPath} from 'node:url'
import {build} from 'esbuild'
import {chromium} from 'playwright'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'
import {checkCarouselDrag,checkTrustedCarouselDrag} from './carousel-drag-check.mjs'

const here=path.dirname(fileURLToPath(import.meta.url))
const out=path.resolve(process.argv[2]??path.join(here,'../artifacts/carousel-drag/browser'))
const sources={
  sizing:await fs.readFile(path.join(here,'../testdata/carousel-sizing.json')),
  cases:await fs.readFile(path.join(here,'../testdata/carousel-drag.json')),
  golden:await fs.readFile(path.join(here,'../testdata/carousel-drag-browser.json')),
  scene:await fs.readFile(path.join(here,'carousel-sizing-scene.tsx')),
  drag:await fs.readFile(path.join(here,'carousel-drag-check.mjs')),
  motion:await fs.readFile(path.join(here,'carousel-motion-check.mjs')),
  measurement:await fs.readFile(path.join(here,'carousel-sizing-check.mjs')),
  carousel:await fs.readFile(path.join(here,'generated/carousel.tsx')),
  embla:await fs.readFile(path.join(here,'node_modules/embla-carousel/esm/embla-carousel.esm.js')),
  css:await fs.readFile(path.join(here,'generated/style.css')),
  font:await fs.readFile(path.join(here,'../assets/Inter.ttf')),
}
const fixtures=JSON.parse(sources.cases),golden=JSON.parse(sources.golden),sizing=JSON.parse(sources.sizing)
assert.deepEqual(fixtures.map(fixture=>fixture.name),['fast','held','edge','vertical','interrupted','button'])
assert.equal(golden.length,228)
assert.ok(fixtures.every(fixture=>sizing.some(size=>size.name===fixture.case&&!size.direction)))
const bundle=await build({
  stdin:{resolveDir:here,loader:'tsx',contents:`
    import {createRoot} from 'react-dom/client'
    import {CarouselSizingScene} from './carousel-sizing-scene'
    createRoot(document.getElementById('root')).render(<CarouselSizingScene />)
  `},bundle:true,write:false,jsx:'automatic',format:'esm',
  define:{'process.env.NODE_ENV':'"production"'},
})
const resources=new Map([
  ['/', ['text/html','<!doctype html><link rel="stylesheet" href="/style.css"><div id="root"></div><script type="module" src="/app.js"></script>']],
  ['/app.js',['text/javascript',bundle.outputFiles[0].contents]],
  ['/style.css',['text/css',sources.css]],
  ['/assets/Inter.ttf',['font/ttf',sources.font]],
])
const server=http.createServer((request,response)=>{
  const resource=resources.get(new URL(request.url,'http://localhost').pathname)
  if(!resource){response.writeHead(404).end();return}
  response.setHeader('Content-Type',resource[0])
  response.end(resource[1])
})

async function replay(browser,density){
  const page=await browser.newPage({viewport:{width:760,height:500},deviceScaleFactor:density})
  page.setDefaultTimeout(5000)
  const errors=[],results=[],captures=[],trusted=[]
  const url=`http://127.0.0.1:${server.address().port}/`
  page.on('pageerror',error=>errors.push(error.message))
  try{
    await checkCarouselDrag(page,url,fixtures,results,async(page,name,theme,phase,frame)=>{
      const file=`${name}-${theme}-${density}x-${phase}-frame${frame}.png`
      await page.screenshot({path:path.join(out,file),animations:'disabled'})
      captures.push(file)
    })
    await fs.writeFile(path.join(out,`states-${density}x.json`),JSON.stringify(results,null,2)+'\n')
    assert.deepEqual(results,golden,`${density}x browser drag differs from preserved branch rows`)
    for(const theme of ['light','dark'])trusted.push(await checkTrustedCarouselDrag(page,url,theme))
    await fs.writeFile(path.join(out,`trusted-${density}x.json`),JSON.stringify(trusted,null,2)+'\n')
    assert.deepEqual(errors,[],'browser page errors')
    return {density,states:results.length,captures,trusted,passed:true}
  }finally{await page.close()}
}

const browserOptions=softwareBrowserOptions()
const report={scope:'Pinned Embla mouse drag momentum, held release, edge resistance and navigation interruption',
  provenance:{commit:'f3bfe9a10aae93979f6195271f2232b53d9e4415',
    fixtures:'testdata/carousel-drag{,-browser}.json with carousel-sizing.json geometry',
    preserved:'228 original rows for six non-RTL branch cases, without numerical changes'},
  clock:{framesPerPath:240,samplesPerPath:19,events:'DOM MouseEvent with explicit frame*1000/60 timeStamp',
    method:'Stop automatic RAF; manually step installed Embla animation.update() and render(0)',
    limitation:'Deterministic synthetic-event engine trajectories; not OS input or wall-clock frame-pacing evidence'},
  trustedInput:{method:'Separate CDP Input.dispatchMouseEvent with explicit timestamps; require isTrusted and actual button click/swipe semantics',
    numericGoldenComparison:false,osMouseInput:false},
  exclusions:['RTL','touch input','OS pointer delivery','overall pixel parity'],
  renderingMode:softwareRenderingMode,browserOptions,platform:process.platform,architecture:process.arch,runs:[]}
let browser
try{
  await fs.mkdir(out,{recursive:true})
  await new Promise((resolve,reject)=>server.once('error',reject).listen(0,'127.0.0.1',resolve))
  browser=await chromium.launch(browserOptions)
  report.browser=browser.version()
  report.embla=JSON.parse(await fs.readFile(path.join(here,'node_modules/embla-carousel/package.json'))).version
  assert.equal(report.embla,'8.6.0')
  const cdp=await browser.newBrowserCDPSession()
  report.gpuFeatures=(await cdp.send('SystemInfo.getInfo')).gpu.featureStatus
  assert.match(report.gpuFeatures.gpu_compositing,/^disabled/,'GPU compositing must be disabled')
  assert.match(report.gpuFeatures.rasterization,/^disabled/,'GPU rasterization must be disabled')
  await cdp.detach()
  for(const density of [1,2])report.runs.push(await replay(browser,density))
  report.passed=true
}catch(error){
  report.passed=false
  report.error=error.stack
  process.exitCode=1
}finally{
  try{await browser?.close()}finally{
    if(server.listening)await new Promise(resolve=>server.close(resolve))
    report.sourceSha256=Object.fromEntries(Object.entries(sources).map(([name,bytes])=>[name,createHash('sha256').update(bytes).digest('hex')]))
    await fs.writeFile(path.join(out,'summary.json'),JSON.stringify(report,null,2)+'\n')
  }
}
console.log(`${report.passed?'PASS':'FAIL'}: ${report.runs.reduce((n,run)=>n+run.states,0)}/456 states; ${path.join(out,'summary.json')}`)
if(report.error)console.error(report.error)
