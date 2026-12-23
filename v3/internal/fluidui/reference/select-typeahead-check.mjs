import assert from 'node:assert/strict'

export async function checkSelectTypeahead(page,url,states){
 const trigger=page.locator('[data-id="typeahead-trigger"]')
 const reset=async()=>{
  await page.goto(url)
  // Exercise a trigger after normal pointer use. A separate keyboard-only
  // case below records Radix's synthesized Space-click behavior.
  await trigger.click()
  await page.keyboard.press('Escape')
  await trigger.focus()
 }
 const type=async text=>{
  for(const char of text){
   await page.keyboard.press(char===' '?'Space':char)
   await page.waitForTimeout(30)
  }
 }
 const snapshot=async step=>{
  const state=await page.evaluate(()=>({
   value:document.querySelector('[data-id="typeahead-trigger"]').getAttribute('data-value'),
   open:document.querySelector('[data-id="typeahead-trigger"]').getAttribute('aria-expanded')==='true',
   active:document.activeElement?.getAttribute('role')==='option'?document.activeElement.textContent:null,
  }))
  states.push({step,...state})
  return state
 }
 const check=async(step,value,open,active)=>{
  const state=await snapshot(step)
  assert.equal(state.value,value,step+' value')
  assert.equal(state.open,open,step+' open')
  if(active!==undefined)assert.equal(state.active,active,step+' active')
 }

 await reset()
 for(const value of ['blue','blue-gray','black']){
  await type('b')
  await check('repeated b selects '+value,value,false)
 }
 await page.waitForTimeout(1100)
 await type('n')
 await check('expired prefix starts a new search','new-york',false)
 await page.waitForTimeout(1100)
 await type('b')
 await check('expired n prefix allows b','black',false)

 await reset()
 await type('new z')
 await check('closed multiword search','new-zealand',false)

 await reset()
 await page.keyboard.press('Space')
 await page.getByRole('option',{name:'Black',exact:true}).waitFor()
 await type('b')
 await check('opening Space does not pollute the search','black',true,'Blue')
 await page.keyboard.press('Escape')
 await check('Escape discards tentative selection','black',false)

 await reset()
 await page.keyboard.press('ArrowDown')
 await page.getByRole('option',{name:'Black',exact:true}).waitFor()
 await type('new z')
 await check('open multiword search stays tentative','black',true,'New Zealand')
 await page.keyboard.press('Enter')
 await check('Enter commits multiword match','new-zealand',false)

 // Radix leaves the button's default Space action enabled while searching.
 // With no prior pointer interaction, keyup synthesizes a click that opens it.
 await page.goto(url)
 await trigger.focus()
 await type('new z')
 await check('keyboard-only Space synthesizes a trigger click upstream','new-york',true,'New York')
}
