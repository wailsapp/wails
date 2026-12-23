// Compare the bundled Manrope with Chromium at identical sizes, weights and
// line boxes. Browser rendering stays off the desktop GPU.
import fs from 'node:fs/promises'
import path from 'node:path'
import {chromium} from 'playwright'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'

const root=path.resolve(import.meta.dirname,'..')
const output=path.resolve(process.argv[2]??path.join(root,'artifacts/manrope'))
const fixtures=JSON.parse(await fs.readFile(path.join(root,'testdata/manrope-text.json'),'utf8'))
const data=(await fs.readFile(path.join(root,'assets/Manrope.ttf'))).toString('base64')
await fs.mkdir(output,{recursive:true})
const browser=await chromium.launch(softwareBrowserOptions())
try {
 const results=[]
 for(const scale of [1,1.5,2])for(const dark of [false,true])for(const composited of [false,true]) {
  const page=await browser.newPage({viewport:{width:850,height:420},deviceScaleFactor:scale})
  const rows=await page.evaluate(async({data,fixtures,dark,composited})=>{
   const font=await new FontFace('Manrope',`url(data:font/ttf;base64,${data})`,{weight:'200 800'}).load()
   document.fonts.add(font)
   document.body.style.cssText=`margin:0;background:${dark?'#10171e':'#e8edf3'};color:${dark?'#ecf1f8':'#172536'}`
   return fixtures.map((f,i)=>{
    const row=document.createElement('div')
    row.textContent=f.label
    row.style.cssText=`position:absolute;left:20px;top:${i*60}px;width:810px;height:60px;font:${f.weight} ${f.size}px/60px Manrope;white-space:pre`
    if(composited)row.style.transform='translateZ(0)'
    document.body.append(row)
    const range=document.createRange();range.selectNodeContents(row)
    return {...f,bounds:range.getBoundingClientRect().toJSON()}
   })
  },{data,fixtures,dark,composited})
  const capture=`browser${composited?'-gray':''}-${scale}-${dark}.png`
  await page.screenshot({path:path.join(output,capture)})
  results.push({scale,dark,composited,capture,rows})
  await page.close()
 }
 await fs.writeFile(path.join(output,'browser-metrics.json'),JSON.stringify({browser:browser.version(),mode:softwareRenderingMode,results},null,2)+'\n')
 console.log(`Captured ${results.length} matched Manrope frames`)
}finally{await browser.close()}
