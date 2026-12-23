// Run: node reference/carousel-focus-reference.mjs [output directory]
// Standalone Tab replay against the preserved LTR branch oracle. The vertical
// focus fixture explicitly clears scrollTop through Embla's public watchFocus.
import assert from 'node:assert/strict'
import {createHash} from 'node:crypto'
import fs from 'node:fs/promises'
import http from 'node:http'
import path from 'node:path'
import {fileURLToPath} from 'node:url'
import {build} from 'esbuild'
import {chromium} from 'playwright'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'
import {checkCarouselFocus} from './carousel-focus-check.mjs'

const here=path.dirname(fileURLToPath(import.meta.url))
const out=path.resolve(process.argv[2]??path.join(here,'../artifacts/carousel-focus/browser'))
const sources={
  cases:await fs.readFile(path.join(here,'../testdata/carousel-sizing.json')),
  golden:await fs.readFile(path.join(here,'../testdata/carousel-focus-browser.json')),
  scene:await fs.readFile(path.join(here,'carousel-sizing-scene.tsx')),
  focus:await fs.readFile(path.join(here,'carousel-focus-check.mjs')),
  measurement:await fs.readFile(path.join(here,'carousel-sizing-check.mjs')),
  carousel:await fs.readFile(path.join(here,'generated/carousel.tsx')),
  embla:await fs.readFile(path.join(here,'node_modules/embla-carousel/esm/embla-carousel.esm.js')),
  css:await fs.readFile(path.join(here,'generated/style.css')),
  font:await fs.readFile(path.join(here,'../assets/Inter.ttf')),
}
const cases=JSON.parse(sources.cases),golden=JSON.parse(sources.golden)
assert.equal(cases.length,14)
assert.equal(golden.length,368)
assert.ok(cases.every(f=>!f.direction||f.direction==='ltr'))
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
  const errors=[],results=[],captures=[]
  page.on('pageerror',error=>errors.push(error.message))
  try{
    await checkCarouselFocus(page,`http://127.0.0.1:${server.address().port}/`,cases,results,
      async(page,{name,theme,reverse})=>{
        const file=`${name}-${theme}-${reverse?'reverse':'forward'}-${density}x.png`
        await page.screenshot({path:path.join(out,file),animations:'disabled'})
        captures.push(file)
      })
    await fs.writeFile(path.join(out,`states-${density}x.json`),JSON.stringify(results,null,2)+'\n')
    assert.deepEqual(errors,[],'browser page errors')
    assert.deepEqual(results,golden,`${density}x browser focus differs from preserved branch oracle`)
    return {density,states:results.length,captures,passed:true}
  }finally{await page.close()}
}

const browserOptions=softwareBrowserOptions()
const report={scope:'Actual browser Tab/Shift+Tab focus and Embla reveal geometry; no Go expectations or overall pixel parity claim',
  provenance:{commit:'f3bfe9a10aae93979f6195271f2232b53d9e4415',
    fixtures:'testdata/carousel-sizing.json and testdata/carousel-focus-browser.json',
    filter:'14 non-RTL sizing cases; all 368 focus golden rows preserved without numerical changes'},
  verticalCorrection:{optIn:'?focus=1 only',
    behavior:'watchFocus clears rootNode().scrollTop before returning true to Embla',
    reason:'Pinned Embla 8.6.0 SlideFocus clears scrollLeft only; browser vertical overflow scroll otherwise combines with the reveal transform',
    limitation:'Vertical results describe this explicit application correction, not unmodified upstream behavior'},
  exclusions:['RTL','programmatic focus reveal','spring/momentum trajectories'],
  renderingMode:softwareRenderingMode,browserOptions,platform:process.platform,architecture:process.arch,
  sourceSha256:Object.fromEntries(Object.entries(sources).map(([name,bytes])=>[name,createHash('sha256').update(bytes).digest('hex')])),
  runs:[]}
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
    await fs.writeFile(path.join(out,'summary.json'),JSON.stringify(report,null,2)+'\n')
  }
}
console.log(`${report.passed?'PASS':'FAIL'}: ${report.runs.reduce((n,r)=>n+r.states,0)}/736 states; ${path.join(out,'summary.json')}`)
if(report.error)console.error(report.error)
