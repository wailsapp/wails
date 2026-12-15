import http from 'node:http'
import fs from 'node:fs/promises'
import path from 'node:path'
import assert from 'node:assert/strict'
import {chromium} from './node_modules/playwright/index.mjs'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'

const root=process.cwd()
const types={'.js':'text/javascript','.css':'text/css','.ttf':'font/ttf','.html':'text/html'}
const server=http.createServer(async(req,res)=>{
  const file=path.resolve(root,'.'+decodeURIComponent(new URL(req.url,'http://localhost').pathname))
  if(!file.startsWith(root+path.sep)){res.writeHead(403).end();return}
  try{res.setHeader('Content-Type',types[path.extname(file)]??'application/octet-stream');res.end(await fs.readFile(file))}catch{res.writeHead(404).end()}
})
let browser
try {
  await new Promise((resolve,reject)=>server.once('error',reject).listen(0,'127.0.0.1',resolve))
  browser=await chromium.launch(softwareBrowserOptions())
  const page=await browser.newPage({viewport:{width:520,height:360}})
  page.setDefaultTimeout(3000)
  const cases=[]
  for(const orientation of ['horizontal','vertical'])for(const mode of ['automatic','manual'])for(const direction of ['ltr','rtl'])for(const theme of ['light','dark']){
    const query=new URLSearchParams({view:'tabsbehavior',orientation,mode,direction})
    await page.goto(`http://127.0.0.1:${server.address().port}/reference/index.html?${query}`)
    await page.locator('[data-id="tab-a"]').waitFor()
    await page.evaluate(dark=>document.documentElement.classList.toggle('dark',dark),theme==='dark')
    await page.evaluate(()=>document.fonts.ready)
    const steps=[]
    const capture=()=>page.evaluate(()=>({
      focused:document.activeElement?.getAttribute('data-id')??'',
      value:document.querySelector('[role="tab"][data-state="active"]')?.getAttribute('data-id')?.replace('tab-','')??'',
      panels:Array.from(document.querySelectorAll('[role="tabpanel"]')).filter(n=>!n.hidden).map(n=>n.getAttribute('data-id')),
    }))
    const action=async(action,target)=>{
      if(action==='focus')await page.locator(`[data-id="${target}"]`).focus()
      else if(action==='click')await page.locator(`[data-id="${target}"]`).click()
      else if(action==='press')await page.keyboard.press(target)
      else if(action==='down') {const b=await page.locator(`[data-id="${target}"]`).boundingBox();await page.mouse.move(b.x+b.width/2,b.y+b.height/2);await page.mouse.down()}
      else if(action==='up')await page.mouse.up()
      // Radix schedules roving focus after keyboard handlers return.
      await page.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>resolve())))
      steps.push({action,target,...await capture()})
    }
    await action('focus','before')
    await action('press','Tab')
    const forward=orientation==='vertical'?'ArrowDown':direction==='rtl'?'ArrowLeft':'ArrowRight'
    await action('press',orientation==='vertical'?'ArrowRight':'ArrowDown')
    await action('press',forward)
    await action('press','Enter')
    await action('press','End')
    await action('press','Space')
    await action('press',forward)
    await action('press','Home')
    await action('press','Enter')
    await action('press','Tab')
    await action('press','Tab')
    await action('press','Tab')
    await action('press','Shift+Tab')
    await action('press','Shift+Tab')
    await action('press','Shift+Tab')
    await action('focus','tab-c')
    await action('down','tab-b')
    await action('up','tab-b')
    assert.equal(steps.at(-1).value,'b')
    cases.push({orientation,mode,direction,theme,steps})
  }
  const dest='testdata/tabs-behavior-browser.json'
  if(process.argv.includes('--update'))await fs.writeFile(dest,JSON.stringify(cases,null,2)+'\n')
  else assert.deepEqual(cases,JSON.parse(await fs.readFile(dest,'utf8')))
  const report={browser:browser.version(),rendering:softwareRenderingMode,cases:cases.length,states:cases.reduce((n,c)=>n+c.steps.length,0)}
  await fs.writeFile('artifacts/tabs-behavior-browser-report.json',JSON.stringify(report,null,2)+'\n')
  console.log(report)
}finally{await browser?.close();await new Promise(resolve=>server.close(resolve))}
