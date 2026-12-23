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
try{
  await new Promise((resolve,reject)=>server.once('error',reject).listen(0,'127.0.0.1',resolve))
  browser=await chromium.launch(softwareBrowserOptions())
  const page=await browser.newPage({viewport:{width:520,height:560},timezoneId:'UTC'})
  page.setDefaultTimeout(3000)
  const states=[]
  const fixtures=JSON.parse(await fs.readFile('testdata/calendar-variants.json','utf8'))
  for(const theme of ['light','dark'])for(const f of fixtures){
    await page.goto(`http://127.0.0.1:${server.address().port}/reference/index.html?view=calendarvariants&case=${encodeURIComponent(f.name)}`)
    const calendar=page.locator('[data-id="calendar-variants"]')
    await calendar.waitFor()
    await page.evaluate(dark=>document.documentElement.classList.toggle('dark',dark),theme==='dark')
    await page.evaluate(()=>document.fonts.ready)
    const capture=()=>calendar.evaluate(node=>{
      const box=n=>{const b=n.getBoundingClientRect();return {X:b.x,Y:b.y,W:b.width,H:b.height}}
      return {
        bounds:box(node),caption:node.querySelector('.rdp-caption_label').textContent,
        navigation:Array.from(node.querySelectorAll('nav button'),n=>box(n)),
        weekdays:Array.from(node.querySelectorAll('.rdp-weekday'),n=>({text:n.textContent,bounds:box(n)})),
        weeks:Array.from(node.querySelectorAll('.rdp-week_number div'),n=>({text:n.textContent,bounds:box(n)})),
        days:Array.from(node.querySelectorAll('td[data-day]'),n=>({date:n.getAttribute('data-day'),text:n.querySelector('button')?.textContent,bounds:box(n)})),
      }
    })
    const initial=await capture()
    assert.equal(initial.weekdays.length,7)
    assert.equal(initial.navigation.length,f.hideNavigation?0:2)
    assert.equal(initial.weeks.length,f.weeks?initial.days.length/7:0)
    states.push({name:f.name,theme,step:'initial',...initial})
    if(f.name==='40-rtl-weeks-natural')await page.screenshot({path:`artifacts/calendar-variants-${theme}-browser.png`,animations:'disabled'})
    if(!f.hideNavigation){
      await calendar.locator('.rdp-button_next').click()
      const next=await capture()
      assert.notEqual(next.caption,initial.caption)
      states.push({name:f.name,theme,step:'next',...next})
    }
  }
  const file='testdata/calendar-variants-browser.json'
  if(process.argv.includes('--update'))await fs.writeFile(file,JSON.stringify(states,null,2)+'\n')
  else assert.deepEqual(states,JSON.parse(await fs.readFile(file,'utf8')))
  const report={browser:browser.version(),mode:softwareRenderingMode,fixtures:fixtures.length,states:states.length}
  await fs.writeFile('artifacts/calendar-variants-browser-report.json',JSON.stringify(report,null,2)+'\n')
  console.log(JSON.stringify(report))
}finally{await browser?.close();server.close()}
