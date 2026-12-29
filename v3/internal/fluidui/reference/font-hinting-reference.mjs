// Reproducible browser counterpart of gpudraw/TestHintedTextFrames.
import fs from 'node:fs/promises'
import path from 'node:path'
import {chromium} from 'playwright'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'

const root=path.resolve(import.meta.dirname,'..')
const output=path.resolve(process.argv.slice(2).find(arg=>!arg.startsWith('--'))??path.join(root,'artifacts'))
const transformed=process.argv.includes('--transformed')
await fs.mkdir(output,{recursive:true})
const fixtures=JSON.parse(await fs.readFile(path.join(root,'testdata/font-hinting.json'),'utf8'))
const fonts=await Promise.all([
  ['HintInter','assets/Inter.ttf'],
  ['HintArabic','testdata/fonts/NotoSansArabic.ttf'],
  ['HintJapanese','native/ebiten/text/v2/testdata/MPLUS1p-Regular.ttf'],
].map(async([family,file])=>({family,data:(await fs.readFile(path.join(root,file))).toString('base64')})))
const browser=await chromium.launch(softwareBrowserOptions())
try {
  const results=[]
  for(const scale of [1,1.25,2]) for(const dark of [false,true]) {
    const page=await browser.newPage({viewport:{width:760,height:672},deviceScaleFactor:scale})
    await page.goto('about:blank')
    const rows=await page.evaluate(async({fonts,fixtures,dark,transformed})=>{
      for(const {family,data} of fonts) {
        const face=new FontFace(family,`url(data:font/ttf;base64,${data})`,{weight:'100 900'})
        document.fonts.add(await face.load())
      }
      document.body.style.cssText=`margin:0;background:${dark?'#0a0a0a':'#fff'};color:${dark?'#fafafa':'#171717'}`
      return fixtures.map((f,i)=>{
        const row=document.createElement('div')
        row.style.cssText=`position:absolute;left:${20+f.phase}px;top:${i*56}px;width:720px;height:56px;display:flex;align-items:center;font: ${f.weight} ${f.size}px/${f.lineHeight}px HintInter,HintArabic,HintJapanese;white-space:pre;opacity:${f.opacity??1}`
        row.textContent=f.label
        if(transformed) row.style.transform='translate3d(0,0,0)'
        document.body.append(row)
        const range=document.createRange();range.selectNodeContents(row)
        return {...f,range:range.getBoundingClientRect().toJSON()}
      })
    },{fonts,fixtures,dark,transformed})
    const capture=path.join(output,`font-hinting-${scale}x-browser${transformed?'-transformed':''}-${dark}.png`)
    await page.screenshot({path:capture})
    results.push({scale,dark,capture,rows})
    await page.close()
  }
  await fs.writeFile(path.join(output,`font-hinting-browser${transformed?'-transformed':''}.json`),JSON.stringify({browser:browser.version(),mode:softwareRenderingMode,transformed,results},null,2)+'\n')
  console.log(`Captured ${results.length} browser frames (${results.length*fixtures.length} text samples) with ${browser.version()}`)
} finally { await browser.close() }
