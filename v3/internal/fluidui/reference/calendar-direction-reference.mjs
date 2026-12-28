// Run: node reference/calendar-direction-reference.mjs [output directory]
// Isolated pinned Calendar/Popover reference; never rewrites shared goldens.
import assert from 'node:assert/strict'
import {createHash} from 'node:crypto'
import fs from 'node:fs/promises'
import http from 'node:http'
import path from 'node:path'
import {fileURLToPath} from 'node:url'
import {build} from 'esbuild'
import {chromium} from 'playwright'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'
import {checkCalendarDirection,checkCalendarInheritance,checkPickerDirection} from './calendar-direction-check.mjs'

const here=path.dirname(fileURLToPath(import.meta.url))
const out=path.resolve(process.argv[2]??path.join(here,'../artifacts/calendar-direction/browser'))
const files={cases:'../testdata/calendar-direction.json',scene:'calendar-direction-scene.tsx',check:'calendar-direction-check.mjs',runner:'calendar-direction-reference.mjs',
  calendar:'generated/calendar.tsx',popover:'generated/popover.tsx',button:'generated/button.tsx',css:'generated/style.css',font:'../assets/Inter.ttf',
  dayPicker:'node_modules/react-day-picker/dist/esm/DayPicker.js',dayPickerFocus:'node_modules/react-day-picker/dist/esm/helpers/getNextFocus.js'}
const sources={}
for(const [key,name] of Object.entries(files))sources[key]=await fs.readFile(path.join(here,name))
const cases=JSON.parse(sources.cases)
assert.equal(cases.length,7);assert.equal(cases.flatMap(f=>f.keys).length,36)
const bundle=await build({stdin:{resolveDir:here,loader:'tsx',contents:`
  import {createRoot} from 'react-dom/client'
  import {CalendarDirectionScene} from './calendar-direction-scene'
  createRoot(document.getElementById('root')).render(<CalendarDirectionScene />)
`},bundle:true,write:false,jsx:'automatic',format:'esm',define:{'process.env.NODE_ENV':'"production"'}})
const resources=new Map([
  ['/', ['text/html','<!doctype html><link rel="stylesheet" href="/style.css"><div id="root"></div><script type="module" src="/app.js"></script>']],
  ['/app.js',['text/javascript',bundle.outputFiles[0].contents]],['/style.css',['text/css',sources.css]],['/assets/Inter.ttf',['font/ttf',sources.font]],
])
const server=http.createServer((request,response)=>{
  const resource=resources.get(new URL(request.url,'http://localhost').pathname)
  if(!resource){response.writeHead(404).end();return}
  response.setHeader('Content-Type',resource[0]);response.end(resource[1])
})

async function replay(browser,density,theme){
  const page=await browser.newPage({viewport:{width:400,height:400},deviceScaleFactor:density})
  page.setDefaultTimeout(5000)
  const results=[],supplemental=[],captures=[],errors=[]
  page.on('pageerror',error=>errors.push(error.message))
  const url=`http://127.0.0.1:${server.address().port}/?theme=${theme}`
  const capture=async(page,name)=>{
    await page.mouse.move(390,390)
    const file=`${name}-${theme}-${density}x.png`
    await page.screenshot({path:path.join(out,file),animations:'disabled'});captures.push(file)
  }
  try{
    await checkCalendarDirection(page,url,cases,results,capture)
    assert.equal(results.length,46)
    await checkCalendarInheritance(page,url,supplemental,capture)
    await checkPickerDirection(page,url,supplemental,capture)
    assert.deepEqual(errors,[],'browser page errors')
    await fs.writeFile(path.join(out,`states-${theme}-${density}x.json`),JSON.stringify({results,supplemental},null,2)+'\n')
    return {density,theme,records:results.length,keyAssertions:36,supplemental,captures,passed:true}
  }finally{await page.close()}
}

const browserOptions=softwareBrowserOptions()
const report={scope:'Calendar and composed DatePicker direction geometry, keyboard, pointer and range corners',
  provenance:{commit:'f3bfe9a10aae93979f6195271f2232b53d9e4415',preserved:'7 fixtures / 36 keyboard assertions; no expected date changes',sharedScenes:'unchanged'},
  composition:{inheritance:'Actual computed CSS direction explicitly passed to DayPicker dir; portalled PopoverContent receives the same value',
    picker:'Pinned shadcn Calendar + Popover + Button, conventional single-date selection closes popup; 180px clipped popup is a fixture constraint',
    nestedIconQuirk:'Pinned Tailwind ancestor RTL selector rotates icons in a nested explicit LTR calendar; native uses the nearest direction',
    range:'Pinned physical left/right range corners remain unchanged in RTL'},
  renderingMode:softwareRenderingMode,browserOptions,platform:process.platform,architecture:process.arch,
  exclusions:['OS input delivery','overall browser/native pixel parity','font shaping direction'],runs:[]}
let browser
try{
  await fs.mkdir(out,{recursive:true})
  await new Promise((resolve,reject)=>server.once('error',reject).listen(0,'127.0.0.1',resolve))
  browser=await chromium.launch(browserOptions)
  report.browser=browser.version()
  report.dayPicker=JSON.parse(await fs.readFile(path.join(here,'node_modules/react-day-picker/package.json'))).version
  const cdp=await browser.newBrowserCDPSession()
  report.gpuFeatures=(await cdp.send('SystemInfo.getInfo')).gpu.featureStatus
  assert.match(report.gpuFeatures.gpu_compositing,/^disabled/)
  assert.match(report.gpuFeatures.rasterization,/^disabled/)
  await cdp.detach()
  for(const density of [1,2])for(const theme of ['light','dark'])report.runs.push(await replay(browser,density,theme))
  report.passed=true
}catch(error){report.passed=false;report.error=error.stack;process.exitCode=1}
finally{
  try{await browser?.close()}finally{
    if(server.listening)await new Promise(resolve=>server.close(resolve))
    report.sourceSha256=Object.fromEntries(Object.entries(sources).map(([key,bytes])=>[key,createHash('sha256').update(bytes).digest('hex')]))
    await fs.writeFile(path.join(out,'summary.json'),JSON.stringify(report,null,2)+'\n')
  }
}
console.log(`${report.passed?'PASS':'FAIL'}: ${report.runs.reduce((n,r)=>n+r.records,0)}/184 records; ${path.join(out,'summary.json')}`)
if(report.error)console.error(report.error)
