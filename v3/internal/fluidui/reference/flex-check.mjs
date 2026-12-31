// Compare Go geometry with Chromium's CSS flexbox implementation. Native code
// receives the same serialized styles; this checks layout independently of paint.
import {chromium} from 'playwright'
import {execFileSync} from 'node:child_process'
import fs from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'

const px=n=>({Unit:1,Value:n}), pct=n=>({Unit:2,Value:n})
const item=(ID,width,height,Flex={})=>({ID,Kind:'custom',Bounds:{W:width,H:height},Flex,Parent:'root'})
const fixture=(name,style,children,width=400,height=180)=>({name,Viewport:{W:width,H:height},Widgets:[{ID:'root',Kind:'flex',Flex:style},...children]})
const cases=[
 fixture('grow max freezes', {Gap:10,AlignItems:2},[item('a',100,20,{Grow:1,MaxWidth:px(120)}),item('b',100,20,{Grow:1})]),
 fixture('scaled shrink min freezes', {AlignItems:2},[item('a',200,20,{MinWidth:px(180)}),item('b',100,20)],240),
 fixture('partial grow',{Justify:2,AlignItems:2},[item('a',50,20,{Grow:.25}),item('b',50,20,{Grow:.25})],300),
 fixture('no shrink',{AlignItems:2},[item('a',250,20,{NoShrink:true}),item('b',200,20)],300),
 fixture('definite max base shrink',{AlignItems:2},[item('a',0,20,{Width:px(200),MaxWidth:px(100)}),item('b',0,20,{Width:px(100)})],150),
 fixture('auto main margins',{Gap:10,Padding:{Top:10,Right:10,Bottom:10,Left:10},AlignItems:4},[item('a',100,20),item('b',40,30,{AutoMargin:8})]),
 fixture('auto cross margins',{AlignItems:4},[item('a',100,20,{AutoMargin:1}),item('b',100,20,{AutoMargin:5})]),
 fixture('percentages and basis',{AlignItems:2,Gap:10},[item('a',0,20,{Width:pct(50)}),item('b',0,20,{Basis:pct(20),Grow:1})]),
 fixture('order and hidden',{Gap:10,AlignItems:2},[item('a',80,30,{Order:2}),item('b',100,20,{Order:-1}),{...item('hidden',50,20),Hidden:true}]),
 fixture('absolute insets',{Padding:{Top:10,Right:10,Bottom:10,Left:10},AlignItems:2},[item('a',100,20),item('abs',10,10,{Position:1,Left:px(20),Right:px(20),Top:px(5),Height:px(10)})]),
]
for(const direction of [0,1,2,3])for(const wrap of [0,1,2])for(const justify of [0,1,2,3,4,5]){
 cases.push(fixture(`direction ${direction} wrap ${wrap} justify ${justify}`,{Direction:direction,Wrap:wrap,Justify:justify,AlignItems:4,AlignContent:4,Gap:9,Padding:{Top:7,Right:11,Bottom:13,Left:17}},[
  item('a',90,45,{NoShrink:true,Margin:{Top:3,Right:4,Bottom:5,Left:6}}),item('b',100,50,{NoShrink:true}),item('c',110,40,{NoShrink:true,AlignSelf:3}),item('d',95,40,{NoShrink:true})
 ],290,170))
}
for(const align of [0,1,2,3,4,5,6,7])cases.push(fixture(`align content ${align}`,{Wrap:1,AlignContent:align,Gap:10},[item('a',150,20),item('b',150,30),item('c',150,40,{MaxHeight:px(50)}),item('d',150,20)],330,180))
cases.push(fixture('nested auto height wrapping',{Direction:1,Gap:10,Padding:{Top:8,Right:8,Bottom:8,Left:8}},[
 {ID:'nested',Kind:'flex',Parent:'root',Flex:{Wrap:1,Gap:10,NoShrink:true,AlignItems:2}},
 {...item('a',120,30),Parent:'nested'}, {...item('b',120,40),Parent:'nested'}, {...item('c',120,20),Parent:'nested'},item('last',100,20)
],280,220))
for(const width of [px(100),pct(25)])cases.push(fixture(`nested grown width ${width.Unit}`,{AlignItems:2,Gap:10},[
 {ID:'nested',Kind:'flex',Parent:'root',Flex:{Width:width,Grow:1,Wrap:1,Gap:10,AlignItems:2}},
 {...item('a',80,30,{NoShrink:true}),Parent:'nested'}, {...item('b',80,40,{NoShrink:true}),Parent:'nested'}, {...item('c',80,20,{NoShrink:true}),Parent:'nested'},item('last',100,20,{NoShrink:true})
],400,220))
cases.push(fixture('nested shrunken definite width',{AlignItems:2,Gap:10},[
 {ID:'nested',Kind:'flex',Parent:'root',Flex:{Width:px(300),Wrap:1,Gap:10,AlignItems:2}},
 {...item('a',80,30,{NoShrink:true}),Parent:'nested'}, {...item('b',80,40,{NoShrink:true}),Parent:'nested'}, {...item('c',80,20,{NoShrink:true}),Parent:'nested'},item('last',100,20,{NoShrink:true})
],300,220))
cases.push(fixture('nested auto parent measures final wrapping',{Direction:1,AlignItems:1},[
 {ID:'outer',Kind:'flex',Parent:'root',Flex:{Gap:10,AlignItems:2,NoShrink:true}},
 {ID:'nested',Kind:'flex',Parent:'outer',Flex:{Width:px(100),Grow:1,Wrap:1,Gap:10,AlignItems:2}},
 {...item('a',80,30,{NoShrink:true}),Parent:'nested'}, {...item('b',80,40,{NoShrink:true}),Parent:'nested'}, {...item('c',80,20,{NoShrink:true}),Parent:'nested'}, {...item('last',100,20,{NoShrink:true}),Parent:'outer'}
],400,220))

for(const direction of [0,1,2,3])for(const align of [1,2]){
 for(const [name,style] of Object.entries({
  automatic:{}, width:{Width:px(100)}, height:{Height:px(60)}, definite:{Width:px(100),Height:px(60)},
  'limited width':{Width:px(100),MaxWidth:px(80)}, 'limited height':{Width:px(100),MaxHeight:px(30)},
  'min width':{MinWidth:px(130)}, 'max width':{MaxWidth:px(80)}, 'min height':{MinHeight:px(80)}, 'max height':{MaxHeight:px(30)},
  'grown basis':{Grow:1,Basis:px(0)}, 'grown width':{Width:px(100),Grow:1}, 'shrunken width':{Width:px(600)},
  'percent width':{Width:pct(50)}, 'cross margins':{Margin:{Top:8,Right:12,Bottom:8,Left:12}},
  'automatic cross margins':{AutoMargin:15},
 })){
  cases.push(fixture(`aspect ${direction} align ${align} ${name}`,{Direction:direction,AlignItems:align},[item('ratio',100,20,{AspectRatio:2,...style})],400,200))
 }
}
for(const wrap of [1,2])for(const direction of [0,1,2,3]){
 cases.push(fixture(`aspect wrapping ${direction} ${wrap}`,{Direction:direction,Wrap:wrap,AlignItems:2,AlignContent:2,Gap:10},[
  item('a',0,0,{Width:px(180),AspectRatio:2,NoShrink:true}),item('b',0,0,{Width:px(180),AspectRatio:2,NoShrink:true}),item('c',0,0,{Width:px(180),AspectRatio:2,NoShrink:true}),
 ],400,200))
}
cases.push(fixture('aspect nested responsive media',{Direction:1},[
 {ID:'nested',Kind:'flex',Parent:'root',Flex:{Direction:1,Width:pct(100),Gap:12,NoShrink:true}},
 {...item('image',640,360,{Width:pct(100),AspectRatio:16/9,NoShrink:true}),Parent:'nested'},
 {...item('caption',100,24),Parent:'nested'},
],320,300))
for(const [name,style] of Object.entries({horizontal:{Left:px(20),Right:px(20),Top:px(8)},vertical:{Top:px(20),Bottom:px(20),Right:px(8)},both:{Left:px(20),Right:px(20),Top:px(20),Bottom:px(20)},'definite height':{Left:px(20),Right:px(20),Height:px(50)},'definite width':{Top:px(20),Bottom:px(20),Width:px(100)}})){
 cases.push(fixture(`aspect absolute ${name}`,{},[item('abs',0,0,{AspectRatio:2,Position:1,...style})],400,200))
}
// Replaced img elements use the bitmap's ratio without an explicit CSS ratio.
// Run the same sizing matrix with actual decoded images, including absolute
// positioning where replaced elements differ from ordinary div boxes.
for(const test of cases.filter(test=>test.name.startsWith('aspect '))){
 cases.push({...test,name:test.name.replace('aspect ','intrinsic image '),Widgets:test.Widgets.map(w=>{
  if(w.Kind!=='custom')return w
  const {AspectRatio,...Flex}=w.Flex??{}
  const width=w.Bounds?.W||100,ratio=AspectRatio||width/(w.Bounds?.H||50)
  return {...w,Kind:'image',Flex,Bounds:{...w.Bounds,W:width,H:Math.round(width/ratio)}}
 })})
}
cases.push(fixture('image explicit ratio overrides native ratio',{AlignItems:2},[{...item('image',100,50,{Width:px(120),AspectRatio:1}),Kind:'image'}]))
for(const fit of ['', 'contain', 'cover', 'none', 'scale-down']){
 cases.push(fixture(`image fitting does not change layout ${fit||'fill'}`,{AlignItems:2},[{...item('image',100,50,{Width:pct(50)}),Kind:'image',ImageFit:fit}]))
}

const toLength=l=>l?.Unit===1?`${l.Value}px`:l?.Unit===2?`${l.Value}%`:undefined
const directions=['row','column','row-reverse','column-reverse'], wraps=['nowrap','wrap','wrap-reverse'], justify=['flex-start','flex-end','center','space-between','space-around','space-evenly'], aligns=['stretch','stretch','flex-start','flex-end','center','space-between','space-around','space-evenly']
function css(w,root){
 const f=w.Flex??{},s={boxSizing:'border-box',minWidth:0,minHeight:0,flexGrow:f.Grow??0,flexShrink:f.NoShrink?0:f.Shrink||1,flexBasis:toLength(f.Basis)??'auto',order:f.Order??0}
 if(root){s.width='100%';s.height='100%'}
 if(w.Kind==='flex')Object.assign(s,{display:'flex',flexDirection:directions[f.Direction??0],flexWrap:wraps[f.Wrap??0],justifyContent:justify[f.Justify??0],alignItems:aligns[f.AlignItems??0],alignContent:aligns[f.AlignContent??0],rowGap:`${f.RowGap||f.Gap||0}px`,columnGap:`${f.ColumnGap||f.Gap||0}px`})
 for(const [field,prop] of [['Width','width'],['Height','height'],['MinWidth','minWidth'],['MinHeight','minHeight'],['MaxWidth','maxWidth'],['MaxHeight','maxHeight'],['Left','left'],['Right','right'],['Top','top'],['Bottom','bottom']]){const value=toLength(f[field]);if(value!==undefined)s[prop]=value}
 if(f.AlignSelf)s.alignSelf=aligns[f.AlignSelf]
 if(f.AspectRatio)s.aspectRatio=f.AspectRatio
 if(w.ImageFit)s.objectFit=w.ImageFit
 for(const [side,bit] of [['Top',1],['Right',2],['Bottom',4],['Left',8]]){s['padding'+side]=`${f.Padding?.[side]??0}px`;s['margin'+side]=(f.AutoMargin??0)&bit?'auto':`${f.Margin?.[side]??0}px`}
 if(f.Position===1)s.position='absolute';else if(w.Kind==='flex')s.position='relative'
 if(w.Hidden)s.display='none'
 return s
}
const temp=await fs.mkdtemp(path.join(os.tmpdir(),'shadcn-flex-'))
const binary=path.join(temp,process.platform==='win32'?'layoutprobe.exe':'layoutprobe')
const browserOptions=softwareBrowserOptions()
const results=[]
let browser
try{
 execFileSync('go',['build','-buildvcs=false','-o',binary,'./cmd/layoutprobe'],{cwd:'..',env:{...process.env,CGO_ENABLED:'0'}})
 browser=await chromium.launch(browserOptions)
 const page=await browser.newPage()
 for(const test of cases){
  const go=JSON.parse(execFileSync(binary,{input:JSON.stringify(test),encoding:'utf8'}))
  const input={...test,Widgets:test.Widgets.map(w=>({...w,css:css(w,!w.Parent)}))}
  const expected=await page.evaluate(async input=>{
   document.body.replaceChildren();Object.assign(document.body.style,{margin:'0',width:input.Viewport.W+'px',height:input.Viewport.H+'px'})
   const elements={}
   for(const w of input.Widgets){const e=document.createElement(w.Kind==='image'?'img':'div');e.dataset.id=w.ID;Object.assign(e.style,w.css);elements[w.ID]=e;(elements[w.Parent]??document.body).appendChild(e)
    if(w.Kind==='image')e.src='data:image/svg+xml,'+encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" width="${w.Bounds.W}" height="${w.Bounds.H}"></svg>`)
    else if(w.Kind!=='flex'){const content=document.createElement('div');Object.assign(content.style,{width:(w.Bounds?.W??0)+'px',height:(w.Bounds?.H??0)+'px'});e.appendChild(content)}
   }
   await Promise.all([...document.images].map(image=>image.decode()))
   return Object.fromEntries(input.Widgets.filter(w=>!w.Hidden).map(w=>{const b=elements[w.ID].getBoundingClientRect();return[w.ID,{X:b.x,Y:b.y,W:b.width,H:b.height}]}))
  },input)
  let maximum=0;const failures=[]
  for(const [id,rect] of Object.entries(expected))for(const field of ['X','Y','W','H']){const difference=Math.abs(rect[field]-go[id][field]);maximum=Math.max(maximum,difference);if(difference>.0625)failures.push({id,field,go:go[id][field],browser:rect[field]})}
  results.push({name:test.name,maximum,failures})
 }
 await fs.mkdir('../artifacts',{recursive:true})
 await fs.writeFile('../artifacts/flex-browser-comparison.json',JSON.stringify({browser:browser.version(),executablePath:browserOptions.executablePath,args:browserOptions.args,renderingMode:softwareRenderingMode,cases:results},null,2)+'\n')
 const failed=results.filter(r=>r.failures.length)
 for(const result of failed)console.log(result.name,JSON.stringify(result.failures))
 console.log(`${results.length-failed.length}/${results.length} flexbox layouts match Chromium within 1/16 logical pixel`)
 if(failed.length)process.exitCode=1
}finally{
 try{await browser?.close()}finally{await fs.rm(temp,{recursive:true,force:true})}
}
