import assert from 'node:assert/strict'

export async function checkDialogPlacement(page,url,cases,results){
 for(const fixture of cases){
  await page.setViewportSize({width:fixture.viewport.W,height:fixture.viewport.H})
  await page.goto(url+'&case='+encodeURIComponent(fixture.name))
  const popup=page.locator('[data-id="dialog-panel"]')
  await popup.waitFor()
  await popup.evaluate(async node=>{
   await document.fonts.ready
   await Promise.all(node.getAnimations().map(animation=>animation.finished))
   await new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve)))
  })
  const actual=await popup.boundingBox()
  const body=await page.locator('[data-id="dialog-body"]').boundingBox()
  const footer=await page.locator('[data-id="dialog-footer"]').boundingBox()
  const close=await popup.locator(':scope > [data-slot="dialog-close"]').boundingBox()
  results.push({name:fixture.name,actual,body,footer,close,expected:fixture.want})
  for(const [field,key] of [['x','X'],['y','Y'],['width','W'],['height','H']]){
   assert.ok(Math.abs(actual[field]-fixture.want[key])<0.1,`${fixture.name} ${field}: ${actual[field]} != ${fixture.want[key]}`)
  }
  const expected=fixture.want
  assert.equal(body.x,expected.X+25,fixture.name+' body x')
  assert.equal(body.y,expected.Y+87,fixture.name+' body y')
  assert.equal(body.width,expected.W-50,fixture.name+' body width')
  assert.equal(body.y+body.height+16,footer.y,fixture.name+' body/footer gap')
  assert.equal(footer.y+footer.height,expected.Y+expected.H-25,fixture.name+' footer bottom')
  assert.equal(footer.height,fixture.viewport.W<640?80:36,fixture.name+' responsive footer')
  assert.equal(close.x,expected.X+expected.W-33,fixture.name+' close x')
  assert.equal(close.y,expected.Y+17,fixture.name+' close y')
 }
}
