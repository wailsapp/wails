// Run from the repository root. Each screenshot is native CSS paint/compositing;
// it shares only input values with the Go fixture, not blending calculations.
import fs from 'node:fs/promises'
import {chromium} from './node_modules/playwright/index.mjs'
import {softwareBrowserOptions} from './software-browser.mjs'
import {swiftShaderBrowserOptions,verifySwiftShaderBrowser} from './swiftshader-browser.mjs'

const renderer=process.argv.find(arg=>arg.startsWith('--renderer='))?.slice('--renderer='.length)??'cpu'
if(!['cpu','swiftshader'].includes(renderer))throw Error('Expected --renderer=cpu or --renderer=swiftshader')
const cases=JSON.parse(await fs.readFile('testdata/paint-opacity.json','utf8'))
const options=renderer==='swiftshader'?swiftShaderBrowserOptions():softwareBrowserOptions()
const browser=await chromium.launch(options)
const prefix=renderer==='swiftshader'?'paint-opacity-swiftshader':'paint-opacity'
const samples={}
try {
  const device=renderer==='swiftshader'?await verifySwiftShaderBrowser(browser):null
  const page=await browser.newPage({viewport:{width:96,height:56},deviceScaleFactor:1})
  for(const theme of ['light','dark'])for(const fixture of cases){
    await page.setContent('<style>html,body{margin:0;width:96px;height:56px}div{position:absolute}</style>')
    await page.evaluate(({fixture,theme})=>{
      document.body.style.background=theme==='dark'?'rgb(10 10 10)':'white'
      let parent=document.body
      if(fixture.kind==='group')for(const alpha of fixture.alphas){
        const group=document.createElement('div')
        Object.assign(group.style,{inset:'0',opacity:String(alpha)})
        parent.append(group);parent=group
      }
      let alpha=fixture.kind==='paint'?fixture.alphas.reduce((a,b)=>a*b,1):1
      let colors=[`rgb(255 0 0 / ${alpha})`,`rgb(0 0 255 / ${alpha})`]
      if(fixture.kind==='rgba64')colors=Array(2).fill(`rgb(${12345/32768*255} ${4567/32768*255} ${123/32768*255} / ${32768/65535})`)
      if(fixture.kind==='nrgba64')colors=Array(2).fill(`rgb(255 0 0 / ${321/65535})`)
      colors.forEach((color,i)=>{
        const rect=document.createElement('div')
        Object.assign(rect.style,{left:`${i===0?8:24}px`,top:'8px',width:'40px',height:'32px',background:color})
        parent.append(rect)
      })
    },{fixture,theme})
    const png=await page.screenshot({path:`artifacts/${prefix}-${theme}-${fixture.name}-browser.png`,animations:'disabled'})
    samples[`${theme}/${fixture.name}`]=await page.evaluate(async encoded=>{
      const image=new Image()
      image.src=`data:image/png;base64,${encoded}`
      await image.decode()
      const canvas=document.createElement('canvas')
      canvas.width=96;canvas.height=56
      const context=canvas.getContext('2d')
      context.drawImage(image,0,0)
      return [12,30,60,80].map(x=>Array.from(context.getImageData(x,20,1,1).data))
    },png.toString('base64'))
  }
  const golden=`testdata/${prefix}-browser.json`
  if(process.argv.includes('--update'))await fs.writeFile(golden,JSON.stringify(samples,null,2)+'\n')
  else if(JSON.stringify(samples)!==JSON.stringify(JSON.parse(await fs.readFile(golden,'utf8'))))throw Error('CSS opacity samples differ from the recorded browser fixture')
  const report={browser:browser.version(),platform:process.platform,arch:process.arch,cases:cases.length*2,renderer,args:options.args,device,golden,rendering:renderer==='swiftshader'?'CSS via GPU rasterization on SwiftShader':'CSS via software CPU rasterization'}
  await fs.writeFile(`artifacts/${prefix}-reference.json`,JSON.stringify(report,null,2)+'\n')
  console.log(JSON.stringify(report))
} finally {await browser.close()}
