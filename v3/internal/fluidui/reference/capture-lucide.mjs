// Independent browser reference: render actual lucide-react components, not
// generated Go geometry. `node reference/capture-lucide.mjs [output directory]`.
import fs from 'node:fs/promises';
import path from 'node:path';
import {fileURLToPath,pathToFileURL} from 'node:url';
import {createElement} from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
import {chromium} from 'playwright';
import {softwareBrowserOptions} from './software-browser.mjs';
const here=path.dirname(fileURLToPath(import.meta.url));
const out=path.resolve(process.argv[2]??path.join(here,'../artifacts/lucide'));
await fs.mkdir(out,{recursive:true});
const dir=path.join(here,'node_modules/lucide-react/dist/esm/icons');
const modules=new Map();
for(const file of (await fs.readdir(dir)).filter(f=>f.endsWith('.mjs')).sort()){
 const m=await import(pathToFileURL(path.join(dir,file)));
 if(m.__iconData?.name===file.slice(0,-4))modules.set(m.__iconData.name,m.default);
}
const selected=['search','circle','circle-dot','check','x','heart','activity','wifi','radio','house','music','play','pause','skip-forward','settings','loader-circle','chart-scatter','palette','key-round','cloud','fingerprint','brain','pencil','library','bell','arrow-up-right','ellipsis','squircle'];
const cases=[];
if(process.env.LUCIDE_SMOKE!=='1')for(const name of modules.keys())cases.push({name,size:24,stroke:2,absolute:false,alpha:255,offset:0});
for(const name of selected)if(modules.has(name))for(const size of [12,16,20,24,32,48])for(const variant of [0,1,2])cases.push({name,size,stroke:[2,1.5,3][variant],absolute:variant===2,alpha:variant===1?128:255,offset:variant===1?.25:0});
const manifest={version:JSON.parse(await fs.readFile(path.join(here,'node_modules/lucide-react/package.json'))).version,pages:[]};
const browser=await chromium.launch(softwareBrowserOptions());
manifest.browser=browser.version();
try{
 for(const scale of (process.env.LUCIDE_SMOKE==='1'?[1,2]:[1,1.25,2]))for(let start=0;start<cases.length;start+=256){
  const entries=cases.slice(start,start+256).map((c,i)=>({...c,x:(i%16)*64+(64-c.size)/2+c.offset,y:Math.floor(i/16)*64+(64-c.size)/2+c.offset}));
  const width=1024,height=Math.ceil(entries.length/16)*64,dark=(start/256)%2===1;
  const ink=dark?[230,235,245]:[25,35,50],background=dark?[20,25,35]:[255,255,255];
  const id=`${start}-${scale}`;
  const page=await browser.newPage({viewport:{width,height},deviceScaleFactor:scale});
  const html=entries.map(c=>renderToStaticMarkup(createElement(modules.get(c.name),{size:c.size,strokeWidth:c.stroke,absoluteStrokeWidth:c.absolute,color:`rgba(${ink.join(',')},${c.alpha/255})`,x:c.x,y:c.y,style:{color:`rgba(${ink.join(',')},${c.alpha/255})`}}))).join('');
  await page.setContent(`<body style="margin:0;background:rgb(${background.join(',')})"><svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}">${html}</svg></body>`);
  await page.screenshot({path:path.join(out,`browser-${id}.png`)});
  manifest.pages.push({id,width,height,scale,ink,background,entries});
  await page.close();
 }
}finally{await browser.close()}
await fs.writeFile(path.join(out,'manifest.json'),JSON.stringify(manifest,null,2)+'\n');
console.log(`${cases.length} cases × ${new Set(manifest.pages.map(p=>p.scale)).size} densities; ${manifest.pages.length} reference pages`);
