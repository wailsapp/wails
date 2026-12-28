// Build with `cd reference && node build.mjs`, then run this from the repo root.
import http from 'node:http'
import fs from 'node:fs/promises'
import path from 'node:path'
import {chromium} from './node_modules/playwright/index.mjs'
import {softwareBrowserOptions} from './software-browser.mjs'
import {checkCalendarNavigation} from './calendar-navigation-check.mjs'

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
  const page=await browser.newPage({viewport:{width:400,height:400}})
  page.setDefaultTimeout(3000)
  const results=[]
  const fixtures=JSON.parse(await fs.readFile('testdata/calendar-navigation.json','utf8'))
  await checkCalendarNavigation(page,`http://127.0.0.1:${server.address().port}/reference/index.html?view=calendarnavigation`,fixtures,results)
  const golden='testdata/calendar-navigation-browser.json'
  if(process.argv.includes('--update'))await fs.writeFile(golden,JSON.stringify(results,null,2)+'\n')
  else if(JSON.stringify(results)!==JSON.stringify(JSON.parse(await fs.readFile(golden,'utf8'))))throw Error('Calendar navigation behavior differ from the recorded browser fixture')
  await fs.writeFile('artifacts/calendar-navigation-browser.json',JSON.stringify({browser:browser.version(),results},null,2)+'\n')
  console.log(JSON.stringify({browser:browser.version(),states:results.length,fixtures:fixtures.length}))
}finally{await browser?.close();server.close()}
