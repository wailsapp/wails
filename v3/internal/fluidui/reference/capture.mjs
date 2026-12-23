import http from 'node:http'
import fs from 'node:fs/promises'
import path from 'node:path'
import { chromium } from 'playwright'
import { createHash } from 'node:crypto'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'

const root=path.resolve('..')
const artifactDir=path.resolve(process.env.ARTIFACT_DIR??'../artifacts')
const width=Number(process.env.WIDTH??772),height=Number(process.env.HEIGHT??636)
if(!Number.isInteger(width)||!Number.isInteger(height)||width<1||height<1||width>4096||height>4096)throw new Error('Viewport must be integer dimensions between 1 and 4096')
const viewportSuffix=width===772&&height===636?'':`-${width}x${height}`
const density=Number(process.env.DPR??1)
if(!Number.isFinite(density)||density<=0||density>4)throw new Error('DPR must be greater than 0 and at most 4')
const densitySuffix=density===1?'':`@${density}x`
const allowedViews=['controls','groups','selection','scroll','variety','overlays','dialog','menus','content','media','calendar','command','sheet','alertdialog','structure','otp','inputgroup','hovercard','buttongroup','contextmenu','combobox']
const views=process.env.VIEWS?.split(',')??allowedViews
if(views.some(view=>!allowedViews.includes(view)))throw new Error('Unknown reference scene in VIEWS')
const types={'.js':'text/javascript','.css':'text/css','.ttf':'font/ttf','.html':'text/html'}
const server=http.createServer(async(req,res)=>{
  const file=path.resolve(root,'.'+decodeURIComponent(new URL(req.url,'http://localhost').pathname))
  if(!file.startsWith(root+path.sep)){res.writeHead(403).end();return}
  try{const data=await fs.readFile(file);res.setHeader('Content-Type',types[path.extname(file)]??'application/octet-stream');res.end(data)}catch{res.writeHead(404).end()}
})
const browserOptions=softwareBrowserOptions()
let browser
try{
  await new Promise((resolve,reject)=>server.once('error',reject).listen(0,'127.0.0.1',resolve))
  browser=await chromium.launch(browserOptions)
  const page=await browser.newPage({viewport:{width,height},deviceScaleFactor:density})
  await fs.mkdir(artifactDir,{recursive:true})
  await fs.writeFile(path.join(artifactDir,`browser-environment${viewportSuffix}${densitySuffix}.json`),JSON.stringify({browser:browser.version(),platform:process.platform,architecture:process.arch,executablePath:browserOptions.executablePath,args:browserOptions.args,renderingMode:softwareRenderingMode,viewport:{width,height},deviceScaleFactor:density,fontSha256:createHash('sha256').update(await fs.readFile('../assets/Inter.ttf')).digest('hex')},null,2)+'\n')
  for(const view of views) {
  const suffix=(view==='controls'?'':`-${view}`)+viewportSuffix
  await page.goto(`http://127.0.0.1:${server.address().port}/reference/index.html?view=${view}`)
  const ready={controls:'volume',groups:'notes',selection:'open-select',scroll:'vertical',variety:'table-scroll',overlays:'tip',dialog:'dialog-trigger',menus:'actions',content:'empty',media:'aspect-image',calendar:'calendar-single',command:'command',sheet:'sheet-panel',alertdialog:'alert-panel',structure:'collapsible',otp:'otp-empty',inputgroup:'inputgroup-search',hovercard:'hover-preview',buttongroup:'buttongroup-horizontal',contextmenu:'contextmenu-target',combobox:'combobox-input'}
  await page.locator(`[data-id="${ready[view]}"]`).waitFor()
  await page.evaluate(()=>document.fonts.ready)
  await page.evaluate(()=>Promise.all(Array.from(document.images,img=>img.decode().catch(()=>{}))))
  await page.waitForTimeout(300)
  if(view==='scroll')await page.evaluate(()=>{document.querySelector('[data-id="vertical"] [data-slot="scroll-area-viewport"]').scrollTop=104;document.querySelector('[data-id="horizontal"] [data-slot="scroll-area-viewport"]').scrollLeft=120})
  if(view==='overlays')await page.locator('[data-id="tip"]').hover()
  if(view==='contextmenu'){
    // Use the same in-target pointer anchor as the native context-menu fixture.
    await page.mouse.click(292,112,{button:'right'})
    await page.locator('[data-id="contextmenu-popup"]').waitFor({timeout:3000})
    await page.locator('[data-id="contextmenu-more"]').hover()
    await page.locator('[data-id="contextmenu-submenu"]').waitFor({timeout:3000})
  }
  if(view==='combobox'){
    await page.locator('[data-id="combobox-popup"]').waitFor()
    await page.locator('[data-id="combobox-input"]').focus()
  }
  await page.waitForTimeout(300)
  if(view==='calendar')await fs.writeFile(path.join(artifactDir,'calendar-geometry'+viewportSuffix+'.json'),JSON.stringify(await page.locator('[data-id="calendar-single"] *').evaluateAll(nodes=>nodes.map(n=>{const b=n.getBoundingClientRect(),s=getComputedStyle(n);return{tag:n.tagName,class:n.className,text:n.textContent,x:b.x,y:b.y,w:b.width,h:b.height,fontSize:s.fontSize,lineHeight:s.lineHeight}})),null,2))
  if(['command','sheet','alertdialog','structure','otp','inputgroup','hovercard','buttongroup','contextmenu','combobox'].includes(view))await fs.writeFile(path.join(artifactDir,view+'-geometry'+viewportSuffix+'.json'),JSON.stringify(await page.locator('[data-slot], [cmdk-group-heading], [data-panel], [data-separator]').evaluateAll(nodes=>nodes.map(n=>{const b=n.getBoundingClientRect(),s=getComputedStyle(n);return{slot:n.getAttribute('data-slot'),tag:n.tagName,text:n.textContent,value:n.getAttribute('data-value'),x:b.x,y:b.y,w:b.width,h:b.height,fontSize:s.fontSize,lineHeight:s.lineHeight,radius:s.borderRadius,padding:s.padding}})),null,2))
  const metrics=await page.locator('[data-id], [data-slot]').evaluateAll(nodes=>nodes.map(n=>{const b=n.getBoundingClientRect(),s=getComputedStyle(n);return{id:n.getAttribute('data-id'),slot:n.getAttribute('data-slot'),x:b.x,y:b.y,w:b.width,h:b.height,radius:s.borderRadius,font:s.fontFamily,fontWeight:s.fontWeight}}))
  await fs.writeFile(path.join(artifactDir,`browser${suffix}-metrics${densitySuffix}.json`),JSON.stringify(metrics,null,2)+'\n')
  const textMetrics=await page.locator('#root').evaluate(root=>{
    const walker=document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT),out=[]
    while(walker.nextNode()){
      const node=walker.currentNode;if(!node.textContent.trim())continue
      const range=document.createRange();range.selectNodeContents(node)
      const box=range.getBoundingClientRect(),css=getComputedStyle(node.parentElement)
      if(box.width===0 || box.height===0)continue
      out.push({text:node.textContent,x:box.x,y:box.y,w:box.width,h:box.height,size:css.fontSize,weight:css.fontWeight})
    }
    return out
  })
  await fs.writeFile(path.join(artifactDir,`browser${suffix}-text-metrics${densitySuffix}.json`),JSON.stringify(textMetrics,null,2)+'\n')
  for(const theme of ['light','dark']){
    await page.evaluate(dark=>document.documentElement.classList.toggle('dark',dark),theme==='dark')
    // Wait until Radix and CSS transitions have settled before recording pixels.
    await page.waitForTimeout(300)
    await page.evaluate(async()=>{
      // Sheet uses a 500ms color transition. Capture its settled theme, while
      // leaving indefinitely looping spinners alone.
      const finiteAnimations=document.getAnimations().filter(a=>a.effect?.getTiming().iterations!==Infinity)
      await Promise.allSettled(finiteAnimations.map(a=>a.finished))
    })
    await page.screenshot({path:path.join(artifactDir,`browser${suffix}-${theme}${densitySuffix}.png`)})
  }
  }
}finally{
  try{await browser?.close()}finally{await new Promise(resolve=>server.close(resolve))}
}
