// Measure actual inline baselines; the zero-size marker does not paint pixels.
import fs from 'node:fs/promises'
import path from 'node:path'
import {chromium} from 'playwright'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'

const root=path.resolve(import.meta.dirname,'..')
const fixtures=JSON.parse(await fs.readFile(path.join(root,'testdata/text-baselines.json'),'utf8'))
const fonts=await Promise.all([
  ['Inter','assets/Inter.ttf'],
  ['Arabic','testdata/fonts/NotoSansArabic.ttf'],
  ['Japanese','native/ebiten/text/v2/testdata/MPLUS1p-Regular.ttf'],
].map(async([family,file])=>({family,data:(await fs.readFile(path.join(root,file))).toString('base64')})))
const browser=await chromium.launch(softwareBrowserOptions())
try {
  const page=await browser.newPage()
  const states=await page.evaluate(async({fonts,fixtures})=>{
    for(const {family,data} of fonts) document.fonts.add(await new FontFace(family,`url(data:font/ttf;base64,${data})`,{weight:'100 900'}).load())
    document.body.style.margin='0'
    return fixtures.map(fixture=>{
      const row=document.createElement('div')
      row.style.cssText=`position:absolute;left:20px;top:${fixture.top}px;height:${fixture.height}px;line-height:${fixture.height}px;font-family:${fixture.font};font-size:${fixture.size}px;font-weight:400;white-space:pre`
      row.textContent='Hg'
      const marker=document.createElement('span')
      marker.style.cssText='display:inline-block;width:0;height:0;vertical-align:baseline'
      row.append(marker);document.body.append(row)
      const baseline=marker.getBoundingClientRect().y
      const bounds=row.getBoundingClientRect().toJSON()
      row.remove()
      return {...fixture,baseline,bounds}
    })
  },{fonts,fixtures})
  const result={browser:browser.version(),mode:softwareRenderingMode,states}
  const output=path.resolve(process.argv[2]??path.join(root,'testdata/text-baselines-browser.json'))
  await fs.writeFile(output,JSON.stringify(result,null,2)+'\n')
  console.log(`Measured ${states.length} inline baselines in Chromium ${browser.version()}`)
} finally {await browser.close()}
