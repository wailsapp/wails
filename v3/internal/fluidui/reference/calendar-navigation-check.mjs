import assert from 'node:assert/strict'

export async function checkCalendarNavigation(page,url,cases,results){
  await page.setViewportSize({width:400,height:440})
  for(const theme of ['light','dark'])for(const fixture of cases){
    await page.goto(url+'&case='+encodeURIComponent(fixture.name))
    await page.locator('[data-id="navigation-calendar"]').waitFor()
    await page.evaluate(dark=>document.documentElement.classList.toggle('dark',dark),theme==='dark')
    await page.evaluate(()=>document.fonts.ready)
    await page.locator('[data-id="before"]').focus()
    for(const [index,key] of fixture.keys.entries()){
      await page.keyboard.press(key)
      const actual=await page.evaluate(()=>{
        const active=document.activeElement
        const root=document.querySelector('[data-id="navigation-calendar"]')
        const previous=root.querySelector('.rdp-button_previous')
        const next=root.querySelector('.rdp-button_next')
        const day=active.closest('td[data-day]')?.getAttribute('data-day')??''
        const focus=active===previous?'previous':active===next?'next':day?'day':active.getAttribute('data-id')
        return {focus,day,caption:root.querySelector('.rdp-caption_label').textContent,
          previousEnabled:previous.getAttribute('aria-disabled')!=='true',nextEnabled:next.getAttribute('aria-disabled')!=='true',
          visibleDays:Array.from(root.querySelectorAll('td[data-day] button'),n=>n.closest('td').getAttribute('data-day')),
          selected:Array.from(root.querySelectorAll('td[data-selected="true"]'),n=>n.getAttribute('data-day'))}
      })
      assert.ok(['before','previous','next','day','after'].includes(actual.focus),`${fixture.name} ${index} ${key}: unexpected focus ${actual.focus}; ${await page.evaluate(()=>document.activeElement.outerHTML)}`)
      results.push({name:fixture.name,theme,key,index,...actual})
      if(index===0)await page.screenshot({path:`artifacts/calendar-navigation-${theme}-${fixture.name}-browser.png`,animations:'disabled'})
      if(fixture.name==='limits'&&index===1)await page.screenshot({path:`artifacts/calendar-navigation-${theme}-limits-disabled-browser.png`,animations:'disabled'})
    }
  }
}
