import assert from 'node:assert/strict'

export async function checkCalendarFormatting(page,url,cases,results){
  await page.setViewportSize({width:400,height:400})
  for(const theme of ['light','dark'])for(const fixture of cases){
    await page.goto(url+'&case='+encodeURIComponent(fixture.name))
    const root=page.locator('[data-id="formatted-calendar"]')
    await root.waitFor()
    await page.evaluate(dark=>document.documentElement.classList.toggle('dark',dark),theme==='dark')
    await page.evaluate(()=>document.fonts.ready)
    const capture=async step=>{
      const value=await root.evaluate(node=>{
        const box=n=>{const b=n.getBoundingClientRect();return {X:b.x,Y:b.y,W:b.width,H:b.height}}
        return {
          caption:node.querySelector('.rdp-caption_label').textContent,
          weekdays:Array.from(node.querySelectorAll('.rdp-weekday'),n=>({text:n.textContent,bounds:box(n)})),
          days:Array.from(node.querySelectorAll('td[data-day]'),n=>({date:n.getAttribute('data-day'),text:n.querySelector('button')?.textContent,bounds:box(n),selected:n.getAttribute('data-selected')!==null})),
        }
      })
      results.push({name:fixture.name,theme,step,...value})
      return value
    }
    const initial=await capture('initial')
    await page.screenshot({path:`artifacts/calendar-formatting-${theme}-${fixture.name}-browser.png`,animations:'disabled'})
    assert.equal(initial.weekdays.length,7)
    assert.ok(initial.days.length>=28)
    const selected=fixture.month.slice(0,8)+'15'
    assert.equal(initial.days.find(c=>c.date===selected)?.selected,true)
    await root.locator('.rdp-button_next').click()
    const next=await capture('next')
    assert.notEqual(initial.caption,next.caption)
    await root.locator('.rdp-button_previous').click()
    assert.deepEqual(await capture('returned'),initial)
    const button=root.locator(`td[data-day="${selected}"] button`)
    await button.focus()
    await page.keyboard.press(fixture.direction==='rtl'?'ArrowLeft':'ArrowRight')
    assert.equal(await page.evaluate(()=>document.activeElement.closest('td')?.getAttribute('data-day')),fixture.month.slice(0,8)+'16')
    await page.keyboard.press('Enter')
    assert.equal(await root.locator(`td[data-day="${fixture.month.slice(0,8)+'16'}"]`).getAttribute('data-selected'),'true')
  }
}
