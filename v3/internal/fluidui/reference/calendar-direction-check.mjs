import assert from 'node:assert/strict'

export async function checkCalendarDirection(page, url, cases, results) {
  await page.setViewportSize({width:400, height:400})
  for (const fixture of cases) {
    await page.goto(url+'&case='+encodeURIComponent(fixture.name))
    const root = page.locator('[data-id="direction-calendar"]')
    await root.waitFor()
    await page.evaluate(() => document.fonts.ready)
    const geometry = await root.locator('td[data-day]').evaluateAll(nodes => nodes.map(node => {
      const b=node.getBoundingClientRect()
      return {date:node.getAttribute('data-day'), x:b.x, y:b.y, width:b.width, height:b.height}
    }))
    const ordered = geometry.slice(0,7)
    assert.equal(ordered[0].x > ordered[6].x, fixture.direction==='rtl', fixture.name+' column order')
    for (const [index, cell] of geometry.entries()) {
      const column=fixture.direction==='rtl'?6-index%7:index%7
      assert.deepEqual([cell.x,cell.y,cell.width,cell.height],[32+32*column,117.1875+40*Math.floor(index/7),32,32],fixture.name+' '+cell.date+' bounds')
    }
    const previous = root.locator('.rdp-button_previous')
    const next = root.locator('.rdp-button_next')
    const prevBounds=await previous.boundingBox(), nextBounds=await next.boundingBox()
    const icon = async button => button.locator('svg').evaluate(node => ({path:node.querySelector('path')?.getAttribute('d'), rotate:getComputedStyle(node).rotate, transform:getComputedStyle(node).transform}))
    assert.equal(prevBounds.x > nextBounds.x, fixture.direction==='rtl',fixture.name+' navigation order')
    const rtl=fixture.direction==='rtl'
    assert.deepEqual(prevBounds,{x:rtl?224:32,y:42,width:32,height:32})
    assert.deepEqual(nextBounds,{x:rtl?32:224,y:42,width:32,height:32})
    const previousIcon=await icon(previous), nextIcon=await icon(next)
    assert.equal(previousIcon.path,'m15 18-6-6 6-6')
    assert.equal(nextIcon.path,'m9 18 6-6-6-6')
    assert.equal(previousIcon.rotate,rtl?'180deg':'none')
    assert.equal(nextIcon.rotate,rtl?'180deg':'none')
    const selected=root.locator(`td[data-day="${fixture.selected}"] button`)
    assert.equal(await selected.getAttribute('data-selected-single'),'true',fixture.name+' initial selection')
    await selected.click()
    assert.equal(await selected.getAttribute('data-selected-single'),null,fixture.name+' pointer deselection')
    await selected.click()
    assert.equal(await selected.getAttribute('data-selected-single'),'true',fixture.name+' pointer selection')
    const caption=root.locator('.rdp-caption_label'), original=await caption.textContent()
    await previous.click()
    assert.notEqual(await caption.textContent(),original,fixture.name+' previous month')
    await next.click()
    assert.equal(await caption.textContent(),original,fixture.name+' next month')
    await root.locator(`td[data-day="${fixture.selected}"] button`).focus()
    for (const step of fixture.keys) {
      await page.keyboard.press((step.shift?'Shift+':'')+step.key)
      const actual = await page.evaluate(() => document.activeElement?.closest('td')?.getAttribute('data-day'))
      results.push({name:fixture.name,key:step.key,shift:step.shift,date:actual})
      assert.equal(actual,step.want,fixture.name+' '+step.key)
    }
    results.push({name:fixture.name, geometry, previous:prevBounds, next:nextBounds, previousIcon, nextIcon, pointerToggles:2, navigationClicks:2})
  }
  for (const direction of ['ltr','rtl']) {
    await page.goto(url+'&case='+direction+'-week-1&mode=range')
    const root=page.locator('[data-id="direction-calendar"]')
    const corners=async date=>root.locator(`td[data-day="${date}"]`).evaluate(node=>{
      const style=getComputedStyle(node)
      return [style.borderTopLeftRadius,style.borderTopRightRadius,style.borderBottomRightRadius,style.borderBottomLeftRadius]
    })
    const start=await corners('2026-10-08'),end=await corners('2026-10-20')
    // The pinned shadcn classes use physical left/right range corners even
    // in RTL. Record that behavior rather than silently changing the reference.
    assert.deepEqual(start,['8px','0px','0px','8px'])
    assert.deepEqual(end,['0px','8px','8px','0px'])
    results.push({name:direction+'-range-corners',start,end})
  }
  await page.goto(url+'&case=ltr-week-1&parent=rtl')
  const nested=page.locator('[data-id="direction-calendar"]')
  const previous=await nested.locator('.rdp-button_previous').boundingBox()
  const rotation=await nested.locator('.rdp-button_previous svg').evaluate(node=>getComputedStyle(node).rotate)
  assert.equal(previous.x,32)
  // Tailwind's ancestor selector still rotates this icon in an explicitly
  // LTR calendar. Native direction contexts deliberately use the nearest one.
  assert.equal(rotation,'180deg')
  results.push({name:'nested-ltr-in-rtl',previous,rotation,upstreamAncestorSelectorQuirk:true})
}
