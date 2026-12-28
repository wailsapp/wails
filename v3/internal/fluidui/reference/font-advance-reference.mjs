import fs from 'node:fs/promises'
import {createHash} from 'node:crypto'
import {chromium} from 'playwright'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'
const font=await fs.readFile(new URL('../assets/Inter.ttf',import.meta.url))
const data=font.toString('base64')
const browser=await chromium.launch(softwareBrowserOptions())
try {
 const page=await browser.newPage()
 const states=await page.evaluate(async data=>{
  document.fonts.add(await new FontFace('Inter',`url(data:font/ttf;base64,${data})`,{weight:'100 900'}).load())
  const out=[]
  for(const size of [11,14,14.5,20,32])for(const weight of [400,500,600,700])for(const text of ['AV Wails Settings','Find your flow.','Small labels: antialiasing, kerning, and spacing.','AV Wails Settings '.repeat(20)]) {
   const span=document.createElement('span')
   span.style.cssText=`font-family:Inter;font-size:${size}px;font-weight:${weight};font-variation-settings:"opsz" ${size},"wght" ${weight};white-space:pre`
   span.textContent=text;document.body.append(span)
   out.push({size,weight,text,width:span.getBoundingClientRect().width});span.remove()
  }
  return out
 },data)
 await fs.writeFile(new URL('../testdata/font-advances-browser.json',import.meta.url),JSON.stringify({browser:browser.version(),mode:softwareRenderingMode,fontSHA256:createHash('sha256').update(font).digest('hex'),states},null,2)+'\n')
 console.log(`Measured ${states.length} label widths`)
} finally {await browser.close()}
