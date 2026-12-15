import assert from 'node:assert/strict'

export async function checkTooltipContent(page,url,cases,results){
 const viewport=page.viewportSize()
 for(const dark of [false,true])for(const fixture of cases){
  await page.setViewportSize({width:fixture.width,height:400})
  await page.goto(url+'&case='+encodeURIComponent(fixture.name))
  const popup=page.locator('[data-id="tooltip-popup"]')
  await popup.waitFor()
  await page.evaluate(async dark=>{
   document.documentElement.classList.toggle('dark',dark)
   await document.fonts.ready
   await new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve)))
  },dark)
  const actual=await popup.evaluate(node=>{
   const text=node.querySelector('[data-id="tooltip-text"]')?.firstChild
   const lines=[]
   if(text)for(let i=0;i<text.length;i++){
    const range=new Range();range.setStart(text,i);range.setEnd(text,i+1)
    const bounds=range.getBoundingClientRect()
    let line=lines.find(line=>line.y===bounds.y)
    if(!line){line={y:bounds.y,text:''};lines.push(line)}
    line.text+=text.textContent[i]
   }
   const children=Object.fromEntries([...node.querySelectorAll('[data-id]')].map(child=>[child.dataset.id,child.getBoundingClientRect().toJSON()]))
   const key=node.querySelector('[data-id="key"]')
   return {bounds:node.getBoundingClientRect().toJSON(),children,
    lines:lines.map(line=>line.text.replace(/[ \t\r\n\f]+/g,' ').trim()),
    keyColor:key?getComputedStyle(key).color:null,
    keyBackground:key?getComputedStyle(key).backgroundColor:null,
    color:getComputedStyle(node).color}
  })
  const rect=(actual,want,label)=>{
   for(const [field,key] of [['x','X'],['y','Y'],['width','W'],['height','H']]){
    assert.ok(Math.abs(actual[field]-want[key])<.1,`${fixture.name} ${label} ${field}: ${actual[field]} != ${want[key]}`)
   }
  }
  rect(actual.bounds,fixture.want,'popup')
  if(fixture.lines)assert.deepEqual(actual.lines,fixture.lines,fixture.name+' balanced lines')
  for(const [id,want] of Object.entries(fixture.children??{}))rect(actual.children[id],want,id)
  if(fixture.rich){
   assert.equal(actual.keyColor,actual.color,'key inherits tooltip text color')
   assert.match(actual.keyBackground,dark?/\/ 0\.1\)/:/\/ 0\.2\)/,'key background opacity')
  }
  await page.keyboard.press('Escape')
  await popup.waitFor({state:'hidden'})
  results.push({name:fixture.name,dark,...actual})
 }
 await page.setViewportSize({width:400,height:400})
 await page.goto(url+'&case=rich')
 const popup=page.locator('[data-id="tooltip-popup"]')
 await popup.waitFor()
 await page.evaluate(()=>document.fonts.ready)
 await page.setViewportSize({width:160,height:400})
 await page.waitForFunction(()=>document.querySelector('[data-id="tooltip-popup"]')?.getBoundingClientRect().height===136)
 assert.equal((await popup.boundingBox()).width,144,'open content reflows on resize')
 results.push({name:'open content resize',width:144,height:136})
 if(viewport)await page.setViewportSize(viewport)
}
