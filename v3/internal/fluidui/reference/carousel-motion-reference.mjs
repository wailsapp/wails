// Run: node reference/carousel-motion-reference.mjs [output directory]
// --record-new-cases records only the three cases absent from the branch oracle;
// the 528 original rows must still match exactly before any golden is written.
import assert from 'node:assert/strict'
import {createHash} from 'node:crypto'
import fs from 'node:fs/promises'
import http from 'node:http'
import path from 'node:path'
import {fileURLToPath} from 'node:url'
import {build} from 'esbuild'
import {chromium} from 'playwright'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'
import {checkCarouselMotion} from './carousel-motion-check.mjs'

const here=path.dirname(fileURLToPath(import.meta.url))
const out=path.resolve(process.argv.slice(2).find(arg=>!arg.startsWith('--'))??path.join(here,'../artifacts/carousel-motion/browser'))
const recordNew=process.argv.includes('--record-new-cases')
const newCases=['oversize','exact-loop','resizing']
const goldenPath=path.join(here,'../testdata/carousel-motion-browser.json')
const sources={
  sizing:await fs.readFile(path.join(here,'../testdata/carousel-sizing.json')),
  cases:await fs.readFile(path.join(here,'../testdata/carousel-motion.json')),
  golden:await fs.readFile(goldenPath),
  scene:await fs.readFile(path.join(here,'carousel-sizing-scene.tsx')),
  motion:await fs.readFile(path.join(here,'carousel-motion-check.mjs')),
  measurement:await fs.readFile(path.join(here,'carousel-sizing-check.mjs')),
  carousel:await fs.readFile(path.join(here,'generated/carousel.tsx')),
  embla:await fs.readFile(path.join(here,'node_modules/embla-carousel/esm/embla-carousel.esm.js')),
  css:await fs.readFile(path.join(here,'generated/style.css')),
  font:await fs.readFile(path.join(here,'../assets/Inter.ttf')),
}
const fixtures=JSON.parse(sources.cases),sizing=JSON.parse(sources.sizing)
let golden=JSON.parse(sources.golden)
assert.equal(fixtures.length,14)
assert.deepEqual(fixtures.map(f=>f.name),sizing.map(f=>f.name))
assert.ok(sizing.every(f=>!f.direction||f.direction==='ltr'))
assert.equal(golden.filter(row=>!newCases.includes(row.name)).length,528)
if(!recordNew)assert.equal(golden.length,672)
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

async function checkMotionResults(results,density){
  assert.equal(results.length,672)
  if(recordNew&&density===1){
    const original=rows=>rows.filter(row=>!newCases.includes(row.name))
    assert.deepEqual(original(results),original(golden),'preserved branch motion rows changed')
    golden=results
    sources.golden=Buffer.from(JSON.stringify(golden,null,2)+'\n')
    await fs.writeFile(goldenPath,sources.golden)
  }
  assert.deepEqual(results,golden,`${density}x browser motion differs from golden`)
}

async function replay(browser,density){
  const page=await browser.newPage({viewport:{width:760,height:500},deviceScaleFactor:density})
  page.setDefaultTimeout(5000)
  const errors=[],results=[],captures=[]
  page.on('pageerror',error=>errors.push(error.message))
  try{
    await checkCarouselMotion(page,`http://127.0.0.1:${server.address().port}/`,fixtures,results,
      async(page,name,theme)=>{
        const file=`${name}-${theme}-${density}x-frame8.png`
        await page.screenshot({path:path.join(out,file),animations:'disabled'})
        captures.push(file)
      })
    await fs.writeFile(path.join(out,`states-${density}x.json`),JSON.stringify(results,null,2)+'\n')
    assert.deepEqual(errors,[],'browser page errors')
    await checkMotionResults(results,density)
    return {density,states:results.length,captures,passed:true}
  }finally{await page.close()}
}

const browserOptions=softwareBrowserOptions()
const report={scope:'Pinned Embla programmatic navigation, retargeting and DOM trajectories; no Go-computed expectations',
  provenance:{commit:'f3bfe9a10aae93979f6195271f2232b53d9e4415',
    fixtures:'testdata/carousel-motion{,-browser}.json with carousel-sizing.json geometry',
    preserved:'528 original rows for 11 LTR branch cases, without numerical changes',
    newCases,added:'144 rows measured from actual browser Embla using the identical navigation schedule'},
  clock:{duration:25,framesPerPath:320,samplesPerPath:24,
    method:'Branch clock: stop automatic RAF, manually call actual Embla animation.update() and render(0), observe settle event',
    limitation:'Deterministic engine trajectory evidence, not native frame timing, real-time browser frame pacing or drag momentum'},
  exclusions:['RTL','drag/flick momentum','resize during motion','overall pixel parity'],
  recordNewCases:recordNew,renderingMode:softwareRenderingMode,browserOptions,
  platform:process.platform,architecture:process.arch,runs:[]}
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
console.log(`${report.passed?'PASS':'FAIL'}: ${report.runs.reduce((n,r)=>n+r.states,0)}/1344 states; ${path.join(out,'summary.json')}`)
if(report.error)console.error(report.error)
