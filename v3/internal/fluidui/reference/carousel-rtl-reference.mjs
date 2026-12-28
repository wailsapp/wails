// Run: node reference/carousel-rtl-reference.mjs [output directory]
// This isolated runner never rewrites the preserved branch or LTR goldens.
import assert from 'node:assert/strict'
import {createHash} from 'node:crypto'
import fs from 'node:fs/promises'
import http from 'node:http'
import path from 'node:path'
import {fileURLToPath} from 'node:url'
import {build} from 'esbuild'
import {chromium} from 'playwright'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'
import {checkCarouselSizing} from './carousel-sizing-check.mjs'
import {checkCarouselMotion} from './carousel-motion-check.mjs'
import {checkCarouselDrag} from './carousel-drag-check.mjs'
import {checkRTLComposition,checkRTLDirectionLifecycle,checkTrustedRTLMouse} from './carousel-rtl-check.mjs'

const here=path.dirname(fileURLToPath(import.meta.url))
const out=path.resolve(process.argv[2]??path.join(here,'../artifacts/carousel-rtl/browser'))
const sources={},fixtures={},goldens={}
for(const category of ['sizing','motion','drag']){
  const cases=await fs.readFile(path.join(here,`../testdata/carousel-rtl-${category}.json`))
  const golden=await fs.readFile(path.join(here,`../testdata/carousel-rtl-${category}-browser.json`))
  sources[`${category}Cases`]=cases;sources[`${category}Golden`]=golden
  fixtures[category]=JSON.parse(cases);goldens[category]=JSON.parse(golden)
}
const files={scene:'carousel-rtl-scene.tsx',check:'carousel-rtl-check.mjs',
  sizingCheck:'carousel-sizing-check.mjs',motionCheck:'carousel-motion-check.mjs',dragCheck:'carousel-drag-check.mjs',
  directions:'../testdata/carousel-rtl-direction.json',carousel:'generated/carousel.tsx',
  embla:'node_modules/embla-carousel/esm/embla-carousel.esm.js',css:'generated/style.css',font:'../assets/Inter.ttf'}
for(const [key,name] of Object.entries(files))sources[key]=await fs.readFile(path.join(here,name))
const directions=JSON.parse(sources.directions)
assert.deepEqual(Object.values(fixtures).map(rows=>rows.length),[12,6,1])
assert.deepEqual(Object.values(goldens).map(rows=>rows.length),[120,288,38])
assert.ok(fixtures.sizing.every(fixture=>fixture.direction==='rtl'))
const bundle=await build({
  stdin:{resolveDir:here,loader:'tsx',contents:`
    import {createRoot} from 'react-dom/client'
    import {CarouselRTLScene} from './carousel-rtl-scene'
    createRoot(document.getElementById('root')).render(<CarouselRTLScene />)
  `},bundle:true,write:false,jsx:'automatic',format:'esm',define:{'process.env.NODE_ENV':'"production"'},
})
const resources=new Map([
  ['/', ['text/html','<!doctype html><link rel="stylesheet" href="/style.css"><div id="root"></div><script type="module" src="/app.js"></script>']],
  ['/app.js',['text/javascript',bundle.outputFiles[0].contents]],
  ['/style.css',['text/css',sources.css]],['/assets/Inter.ttf',['font/ttf',sources.font]],
])
const server=http.createServer((request,response)=>{
  const resource=resources.get(new URL(request.url,'http://localhost').pathname)
  if(!resource){response.writeHead(404).end();return}
  response.setHeader('Content-Type',resource[0]);response.end(resource[1])
})

async function replay(browser,density){
  const page=await browser.newPage({viewport:{width:760,height:500},deviceScaleFactor:density})
  page.setDefaultTimeout(5000)
  const errors=[],states={sizing:[],motion:[],drag:[]},captures=[]
  const url=`http://127.0.0.1:${server.address().port}/`
  page.on('pageerror',error=>errors.push(error.message))
  const capture=category=>async(page,name,theme,phase=category==='motion'?'frame8':'snap1',frame)=>{
    const suffix=frame===undefined?phase:`${phase}-frame${frame}`
    const file=`${category}-${name}-${theme}-${density}x-${suffix}.png`
    await page.screenshot({path:path.join(out,file),animations:'disabled'});captures.push(file)
  }
  try{
    await checkCarouselSizing(page,url,fixtures.sizing,states.sizing,capture('sizing'))
    await checkCarouselMotion(page,url,fixtures.motion,states.motion,capture('motion'))
    await checkCarouselDrag(page,url,fixtures.drag,states.drag,capture('drag'))
    await fs.writeFile(path.join(out,`states-${density}x.json`),JSON.stringify(states,null,2)+'\n')
    for(const category of Object.keys(states))assert.deepEqual(states[category],goldens[category],`${density}x RTL ${category} differs from branch`)
    const composition=await checkRTLComposition(page,url,directions.configurations)
    const lifecycle=await checkRTLDirectionLifecycle(page,url,directions.lifecycles)
    const trustedMouse=await checkTrustedRTLMouse(page,url)
    const supplemental={composition,lifecycle,trustedMouse}
    await fs.writeFile(path.join(out,`supplemental-${density}x.json`),JSON.stringify(supplemental,null,2)+'\n')
    assert.deepEqual(errors,[],'browser page errors')
    return {density,states:446,counts:{sizing:120,motion:288,drag:38},captures,...supplemental,passed:true}
  }finally{await page.close()}
}

const browserOptions=softwareBrowserOptions()
const report={scope:'Independent RTL sizing, spring navigation, mouse drag and public-prop direction composition',
  provenance:{commit:'f3bfe9a10aae93979f6195271f2232b53d9e4415',
    preserved:'446 original RTL branch rows per density: 120 sizing, 288 navigation, 38 drag; no numerical changes',
    sharedLTR:'Existing LTR scenes, harnesses and all goldens remain unchanged'},
  composition:{direction:'Actual computed CSS inheritance/override is explicitly passed to the required Embla direction option',
    controls:'Branch public-prop logical gutters, control placement and icon rotation',
    keyboardRaw:'Pinned shadcn ArrowLeft=previous and ArrowRight=next, regardless of direction/orientation',
    keyboardLogical:'Explicit onKeyDownCapture public-prop override: horizontal RTL reversed, vertical Up/Down'},
  clock:{trajectory:'Existing manual Embla engine stepping; drag uses synthetic DOM events with explicit timestamps',
    trusted:'Separate CDP mouse input with explicit timestamps and trusted keyboard events; no numeric trajectory comparison',
    verticalLifecycle:'Browser direction reInit may reset a vertical trajectory; only unchanged vertical snap geometry is required, not parity with Go preserving an unchanged trajectory'},
  exclusions:['OS pointer delivery','native frame pacing','text direction/shaping','overall pixel parity'],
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
}catch(error){report.passed=false;report.error=error.stack;process.exitCode=1}
finally{
  try{await browser?.close()}finally{
    if(server.listening)await new Promise(resolve=>server.close(resolve))
    report.sourceSha256=Object.fromEntries(Object.entries(sources).map(([key,bytes])=>[key,createHash('sha256').update(bytes).digest('hex')]))
    await fs.writeFile(path.join(out,'summary.json'),JSON.stringify(report,null,2)+'\n')
  }
}
console.log(`${report.passed?'PASS':'FAIL'}: ${report.runs.reduce((count,run)=>count+run.states,0)}/892 states; ${path.join(out,'summary.json')}`)
if(report.error)console.error(report.error)
