import assert from 'node:assert/strict'

export async function checkTooltipPlacement(page,url,cases,results){
 await page.setViewportSize({width:320,height:300})
 for(const fixture of cases){
  await page.goto(url+'&case='+encodeURIComponent(fixture.name))
  const popup=page.locator('[data-id="tooltip-popup"]')
  await popup.waitFor()
  await popup.evaluate(async node=>{
   await document.fonts.ready
   await Promise.all(node.getAnimations().map(animation=>animation.finished))
   await new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve)))
  })
  const actual=await popup.boundingBox()
  const side=await popup.getAttribute('data-side')
  const arrow=await popup.locator('svg').evaluate(node=>{
   const rect=node.getBoundingClientRect()
   return {x:rect.x+rect.width/2,y:rect.y+rect.height/2,visible:getComputedStyle(node.parentElement).visibility!=='hidden'}
  })
  results.push({name:fixture.name,actual,side,arrow,expected:fixture.want})
  for(const [field,key] of [['x','X'],['y','Y'],['width','W'],['height','H']]){
   assert.ok(Math.abs(actual[field]-fixture.want[key])<0.1,`${fixture.name} ${field}: ${actual[field]} != ${fixture.want[key]}`)
  }
  assert.equal(side,fixture.side,fixture.name+' side')
  assert.equal(arrow.visible,fixture.arrow,fixture.name+' arrow visibility')
  if(arrow.visible){
   const anchor=fixture.anchor
   const x=side==='left'?actual.x+actual.width-2:side==='right'?actual.x+2:anchor.X+anchor.W/2
   const y=side==='top'?actual.y+actual.height-2:side==='bottom'?actual.y+2:anchor.Y+anchor.H/2
   assert.ok(Math.abs(arrow.x-x)<0.1&&Math.abs(arrow.y-y)<0.1,fixture.name+' arrow centre')
  }
 }
}

export async function checkTooltipDismissal(page,url,results){
 await page.goto(url+'&case=top&scroll=1')
 const popup=page.locator('[data-id="tooltip-popup"]')
 const anchor=page.locator('[data-id="tooltip-anchor"]')
 await popup.waitFor()
 await page.locator('[data-id="unrelated-scroll"]').evaluate(node=>{node.scrollTop=30})
 await page.waitForTimeout(50)
 assert.equal(await popup.count(),1,'unrelated scroll retains tooltip')
 results.push('unrelated scroll retains tooltip')
 await page.locator('[data-id="tooltip-scroll"]').evaluate(node=>{node.scrollTop=20})
 await popup.waitFor({state:'hidden'})
 results.push('ancestor scroll closes tooltip')
 await anchor.focus()
 await popup.waitFor()
 await page.keyboard.press('Enter')
 await popup.waitFor({state:'hidden'})
 results.push('keyboard activation closes tooltip')
 await page.goto(url+'&case=top')
 await popup.waitFor()
 const bounds=await anchor.boundingBox()
 await page.mouse.move(bounds.x+10,bounds.y+10)
 await page.mouse.down()
 await popup.waitFor({state:'hidden'})
 await page.mouse.up()
 results.push('pointer down closes tooltip')
}
