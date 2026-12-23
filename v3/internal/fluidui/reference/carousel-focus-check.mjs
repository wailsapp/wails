// Actual Tab/Shift+Tab oracle from f3bfe9a10aae93979f6195271f2232b53d9e4415.
// Read DOM focus and pinned Embla state; no Go-derived expectations.
import assert from 'node:assert/strict'
import {readCarouselSizing} from './carousel-sizing-check.mjs'

export async function checkCarouselFocus(page,url,cases,results,capture){
  await page.setViewportSize({width:760,height:500})
  for(const theme of ['light','dark'])for(const fixture of cases){
    for(const reverse of [false,true]){
      await checkFocusPath(page,url,{fixture,theme,reverse},results,capture)
    }
  }
}

async function checkFocusPath(page,url,{fixture,theme,reverse},results,capture){
  await page.goto(url+'?'+new URLSearchParams({focus:'1',case:fixture.name,theme}))
  await page.waitForFunction(()=>window.carouselSizing?.api)
  await page.evaluate(dark=>document.documentElement.classList.toggle('dark',dark),theme==='dark')
  await page.evaluate(()=>document.fonts.ready)
  const start=reverse?'after':'before',end=reverse?'before':'after'
  await page.locator(`[data-focus="${start}"]`).focus()
  for(let step=0;step<fixture.basis.length+4;step++){
    await page.keyboard.press(reverse?'Shift+Tab':'Tab')
    await page.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve))))
    const focused=await readFocused(page)
    assert.ok(focused,`${fixture.name}: focus escaped the fixture`)
    results.push({name:fixture.name,theme,reverse,step,focused,...await readCarouselSizing(page)})
    if(step===2&&capture)await capture(page,{name:fixture.name,theme,reverse})
    if(focused===end)return
  }
  assert.fail(`${fixture.name}: Tab did not reach ${end}`)
}

async function readFocused(page){
  return page.evaluate(()=>{
    const node=document.activeElement
    return node.dataset.focus??(node.dataset.slideButton!==undefined?node.dataset.slideButton+'-button':null)
  })
}
