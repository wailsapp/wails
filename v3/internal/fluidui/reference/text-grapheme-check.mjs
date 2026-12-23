import assert from 'node:assert/strict'

// Both Go and Chromium exercise these fixtures. DOM offsets use UTF-16; the
// public Go editing API addresses runes, so record code-point offsets here.
export async function checkTextGraphemes(page,cases,states){
 await page.goto('about:blank')
 await page.setContent('<input id="input"><textarea id="textarea"></textarea>')
 for(const kind of ['input','textarea'])for(const fixture of cases){
  const field=page.locator('#'+kind)
  const reset=async at=>field.evaluate((el,{text,at})=>{
   el.value=text
   el.focus()
   const offset=[...text].slice(0,at).join('').length
   el.setSelectionRange(offset,offset)
  },{text:fixture.text,at})
  const check=async(action,anchor,caret,text=fixture.text)=>{
   const actual=await field.evaluate(el=>{
    const start=[...el.value.slice(0,el.selectionStart)].length
    const end=[...el.value.slice(0,el.selectionEnd)].length
    return {text:el.value,anchor:el.selectionDirection==='backward'?end:start,caret:el.selectionDirection==='backward'?start:end}
   })
   states.push({kind,fixture:fixture.name,action,...actual})
   assert.deepEqual(actual,{text,anchor,caret},`${kind} ${fixture.name} ${action}`)
  }
  await reset(0)
  for(const at of fixture.stops.slice(1)){
   await page.keyboard.press('ArrowRight')
   await check('Right',at,at)
  }
  for(const at of fixture.stops.slice(0,-1).reverse()){
   await page.keyboard.press('ArrowLeft')
   await check('Left',at,at)
  }
  for(const at of fixture.stops.slice(1)){
   await page.keyboard.press('Shift+ArrowRight')
   await check('Shift+Right',0,at)
  }
  const end=fixture.stops.at(-1)
  await reset(end)
  for(const at of fixture.stops.slice(0,-1).reverse()){
   await page.keyboard.press('Shift+ArrowLeft')
   await check('Shift+Left',end,at)
  }
  await reset(1)
  await page.keyboard.press('Delete')
  await check('Delete',1,1,'az')
 }
}
