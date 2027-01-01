// Run from the repository root. The input matrix includes nested groups,
// translucent children and siblings before/after each nested group.
import fs from 'node:fs/promises'
import {chromium} from './node_modules/playwright/index.mjs'
import {softwareBrowserOptions} from './software-browser.mjs'
import {swiftShaderBrowserOptions,verifySwiftShaderBrowser} from './swiftshader-browser.mjs'

const renderer=process.argv.find(arg=>arg.startsWith('--renderer='))?.slice('--renderer='.length)??'cpu'
if(!['cpu','swiftshader'].includes(renderer))throw Error('Expected --renderer=cpu or --renderer=swiftshader')
const cases=JSON.parse(await fs.readFile('testdata/group-opacity.json','utf8'))
const tile=24,columns=16,width=tile*columns,height=Math.ceil(cases.length/columns)*tile
const options=renderer==='cpu'?softwareBrowserOptions():swiftShaderBrowserOptions()
const browser=await chromium.launch(options)
try {
  const device=renderer==='swiftshader'?await verifySwiftShaderBrowser(browser):null
  const page=await browser.newPage({viewport:{width,height},deviceScaleFactor:1})
  await page.setContent('<style>html,body{margin:0}div{position:absolute}</style>')
  await page.evaluate(({cases,tile,columns})=>{
    function paint(parent,color,alpha,x,y,w,h){
      const rect=document.createElement('div')
      Object.assign(rect.style,{background:`rgb(${color.join(' ')} / ${alpha})`,left:`${x}px`,top:`${y}px`,width:`${w}px`,height:`${h}px`})
      parent.append(rect)
    }
    for(const [i,c] of cases.entries()){
      const box=document.createElement('div')
      Object.assign(box.style,{left:`${i%columns*tile}px`,top:`${Math.floor(i/columns)*tile}px`,width:`${tile}px`,height:`${tile}px`,background:`rgb(${c.background.join(' ')})`})
      document.body.append(box)
      function group(parent,depth){
        if(depth===c.alphas.length){c.colors.forEach((color,i)=>paint(parent,color,c.childAlpha,2+i*6,2,12,16));return}
        const layer=document.createElement('div')
        Object.assign(layer.style,{inset:'0',opacity:String(c.alphas[depth])})
        parent.append(layer)
        if(c.siblings==='before'||c.siblings==='both')paint(layer,[0,255,0],.6,4,4,12,12)
        group(layer,depth+1)
        if(c.siblings==='after'||c.siblings==='both')paint(layer,[255,255,0],.4,10,6,12,10)
      }
      group(box,0)
    }
  },{cases,tile,columns})
  const prefix=`group-opacity-${renderer}`
  const png=await page.screenshot({path:`artifacts/${prefix}-browser.png`,animations:'disabled'})
  const samples=await page.evaluate(async({encoded,count,tile,columns,width,height})=>{
    const image=new Image();image.src=`data:image/png;base64,${encoded}`;await image.decode()
    const canvas=document.createElement('canvas');canvas.width=width;canvas.height=height
    const ctx=canvas.getContext('2d');ctx.drawImage(image,0,0)
    return Array.from({length:count},(_,i)=>[3,6,12,18,21,23].map(x=>Array.from(ctx.getImageData(i%columns*tile+x,Math.floor(i/columns)*tile+8,1,1).data)))
  },{encoded:png.toString('base64'),count:cases.length,tile,columns,width,height})
  const golden=`testdata/${prefix}-browser.json`
  if(process.argv.includes('--update'))await fs.writeFile(golden,'[\n'+samples.map(c=>'  '+JSON.stringify(c)).join(',\n')+'\n]\n')
  else if(JSON.stringify(samples)!==JSON.stringify(JSON.parse(await fs.readFile(golden,'utf8'))))throw Error('CSS group opacity samples differ from the recorded browser fixture')
  const report={browser:browser.version(),platform:process.platform,arch:process.arch,cases:cases.length,renderer,args:options.args,device,golden,tile,columns,width,height}
  await fs.writeFile(`artifacts/${prefix}-reference.json`,JSON.stringify(report,null,2)+'\n')
  console.log(JSON.stringify(report))
}finally{await browser.close()}
