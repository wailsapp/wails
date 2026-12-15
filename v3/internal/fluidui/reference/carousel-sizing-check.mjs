// Preserved DOM/Embla measurement from f3bfe9a10aae93979f6195271f2232b53d9e4415.
// Capture destinations are supplied by the standalone runner; no Go calculations.
import assert from 'node:assert/strict'

export async function checkCarouselSizing(page,url,cases,results,capture){
  await page.setViewportSize({width:760,height:500})
  for(const theme of ['light','dark'])for(const fixture of cases){
    await page.goto(url+'?'+new URLSearchParams({case:fixture.name,theme}))
    await page.waitForFunction(()=>window.carouselSizing?.api)
    await page.evaluate(dark=>document.documentElement.classList.toggle('dark',dark),theme==='dark')
    await page.evaluate(()=>document.fonts.ready)
    let size={width:fixture.width,height:fixture.height,basis:fixture.basis}
    for(const [step,action] of fixture.actions.entries()){
      size=await applyCarouselSizingAction(page,action,size)
      const actual=await readCarouselSizing(page)
      assert.ok(actual.visible.length>0,`${fixture.name}: no visible content`)
      results.push({name:fixture.name,theme,step,...actual})
      if(step===1&&capture)await capture(page,fixture.name,theme)
    }
  }
}

async function applyCarouselSizingAction(page,action,size){
  if(action.width||action.height||action.basis){
    size={...size,...action}
    await page.evaluate(async size=>{
      window.carouselSizing.resize(size)
      await new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve)))
      window.carouselSizing.api.reInit()
    },size)
  }
  await page.evaluate(index=>window.carouselSizing.api.scrollTo(index,true),action.index)
  await page.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve))))
  return size
}

export async function readCarouselSizing(page){
  return page.evaluate(()=>{
    const api=window.carouselSizing.api
    const root=document.querySelector('[data-id="sizing-carousel"]').getBoundingClientRect()
    const rounded=n=>Math.round(n*1000)/1000
    const slides=Array.from(document.querySelectorAll('[data-slide]'),node=>{
      const b=node.getBoundingClientRect()
      return {id:node.dataset.slide,x:rounded(b.x-root.x),y:rounded(b.y-root.y),w:rounded(b.width),h:rounded(b.height)}
    })
    const visible=slides.filter(b=>b.x<root.width&&b.x+b.w>0&&b.y<root.height&&b.y+b.h>0)
    return {index:api.selectedScrollSnap(),count:api.scrollSnapList().length,
      previous:api.canScrollPrev(),next:api.canScrollNext(),loop:api.internalEngine().options.loop,visible}
  })
}
