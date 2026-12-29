import fs from 'node:fs/promises'
import {chromium} from 'playwright'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'

const fixtures=JSON.parse(await fs.readFile(new URL('../testdata/text-composition.json',import.meta.url),'utf8'))
const browser=await chromium.launch(softwareBrowserOptions())
try {
 const page=await browser.newPage()
 const client=await page.context().newCDPSession(page)
 const states=[]
 const snapshot=()=>page.evaluate(()=>{
  const field=document.querySelector('input,textarea')
  return {text:field.value,anchor:[...field.value.slice(0,field.selectionStart)].length,caret:[...field.value.slice(0,field.selectionEnd)].length}
 })
 for(const kind of ['input','textarea'])for(const fixture of fixtures) {
  await page.setContent(`<${kind}></${kind}>`)
  await page.evaluate(f=>{
   const field=document.querySelector('input,textarea');field.value=f.text;field.focus()
   const offset=n=>[...f.text].slice(0,n).join('').length
   field.setSelectionRange(offset(Math.min(f.anchor,f.caret)),offset(Math.max(f.anchor,f.caret)),f.anchor>f.caret?'backward':'forward')
  },fixture)
  const updates=[]
  for(const update of fixture.updates) {
   const offset=n=>[...update.text].slice(0,n).join('').length
   await client.send('Input.imeSetComposition',{text:update.text,selectionStart:offset(update.selectionStart),selectionEnd:offset(update.selectionEnd)})
   updates.push(await snapshot())
  }
  if(fixture.cancel)await client.send('Input.imeSetComposition',{text:'',selectionStart:0,selectionEnd:0})
  else await client.send('Input.insertText',{text:fixture.commit})
  const result=await snapshot()
  await page.keyboard.press('Control+z')
  states.push({kind,name:fixture.name,updates,result,undo:await snapshot()})
 }
 await fs.writeFile(new URL('../testdata/text-composition-browser.json',import.meta.url),JSON.stringify({browser:browser.version(),mode:softwareRenderingMode,states},null,2)+'\n')
 console.log(`Captured ${states.length} real Chromium IME sequences`)
}finally{await browser.close()}
