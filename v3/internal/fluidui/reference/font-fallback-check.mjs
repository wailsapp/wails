import fs from 'node:fs/promises'
import path from 'node:path'
import assert from 'node:assert/strict'

// Explicit font data keeps this comparison independent of browser/OS defaults.
export async function measureFontFallback(page,root,cases){
 const fonts=await Promise.all([
  ['FallbackInter','assets/Inter.ttf'],
  ['FallbackArabic','testdata/fonts/NotoSansArabic.ttf'],
  ['FallbackJapanese','native/ebiten/text/v2/testdata/MPLUS1p-Regular.ttf'],
 ].map(async([family,file])=>({family,data:(await fs.readFile(path.join(root,file))).toString('base64')})))
 await page.goto('about:blank')
 return await page.evaluate(async({fonts,cases})=>{
  for(const {family,data} of fonts){
   const face=new FontFace(family,`url(data:font/ttf;base64,${data})`,{weight:'100 900'})
   document.fonts.add(await face.load())
  }
  return cases.map(fixture=>{
   const span=document.createElement('span')
   span.style.cssText=`display:inline-block;white-space:pre;font-family:FallbackInter,FallbackArabic,FallbackJapanese;font-size:${fixture.size}px;font-weight:${fixture.weight};direction:${fixture.direction};font-optical-sizing:auto`
   span.textContent=fixture.label
   document.body.append(span)
   const width=span.getBoundingClientRect().width
   span.remove()
   return {...fixture,width}
  })
 },{fonts,cases})
}

export async function checkFontFallback(page,root,cases,states){
 const measured=await measureFontFallback(page,root,cases)
 for(const [index,actual] of measured.entries()){
  states.push(actual)
  assert.equal(actual.width,cases[index].width,`fallback font width: ${JSON.stringify(cases[index])}`)
 }
}
