import assert from 'node:assert/strict'

export async function checkTextBackspace(page,fixtures,states){
 await page.goto('about:blank')
 await page.setContent('<input id="input"><textarea id="textarea"></textarea>')
 for(const kind of ['input','textarea'])for(const fixture of fixtures.cases){
  const field=page.locator('#'+kind)
  await field.evaluate((el,f)=>{
   el.value=f.text
   el.focus()
   const offset=x=>[...f.text].slice(0,x).join('').length
   el.setSelectionRange(offset(Math.min(f.anchor,f.caret)),offset(Math.max(f.anchor,f.caret)),f.anchor>f.caret?'backward':'forward')
  },fixture)
  await page.keyboard.press('Backspace')
  const actual=await field.evaluate(el=>({
   text:el.value,
   anchor:[...el.value.slice(0,el.selectionStart)].length,
   caret:[...el.value.slice(0,el.selectionEnd)].length,
  }))
  states.push({kind,fixture:fixture.name,...actual})
  assert.deepEqual(actual,fixture.want,`${kind} ${fixture.name} Backspace`)
 }
}
