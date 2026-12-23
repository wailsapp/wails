// Pinned Embla navigation clock from f3bfe9a10aae93979f6195271f2232b53d9e4415.
// Steps the real browser engine; this is not a wall-clock frame-pacing benchmark.
import {readCarouselSizing} from './carousel-sizing-check.mjs'

export async function checkCarouselMotion(page,url,fixtures,results,capture){
  await page.setViewportSize({width:760,height:500})
  for(const theme of ['light','dark'])for(const fixture of fixtures){
    await prepareCarouselMotion(page,url,fixture.name,theme)
    await recordNavigationPath(page,fixture,theme,results,capture)
  }
}

async function recordNavigationPath(page,fixture,theme,results,capture){
  for(let frame=0;frame<=fixture.frames;frame++){
    await page.evaluate(stepNavigationFrame,{frame,actions:fixture.actions})
    if(fixture.samples.includes(frame)){
      const offset=await page.evaluate(()=>window.carouselSizing.api.internalEngine().offsetLocation.get())
      results.push({name:fixture.name,theme,step:frame,offset,...await readCarouselSizing(page)})
    }
    if(frame===8&&capture)await capture(page,fixture.name,theme)
  }
}

function stepNavigationFrame({frame,actions}){
  const api=window.carouselSizing.api,engine=api.internalEngine()
  for(const action of actions.filter(a=>a.frame===frame)){
    const wasRunning=window.carouselMotionRunning
    if(action.kind==='next')api.scrollNext()
    else if(action.kind==='previous')api.scrollPrev()
    else api.scrollTo(action.index,action.kind==='jump')
    engine.animation.stop()
    window.carouselMotionRunning=Math.abs(engine.target.get()-engine.offsetLocation.get())>=.001
    if(!wasRunning&&window.carouselMotionRunning)engine.animation.update()
  }
  if(frame&&window.carouselMotionRunning){
    engine.animation.update()
    engine.animation.render(0)
    engine.animation.stop()
  }
}

export async function prepareCarouselMotion(page,url,name,theme){
  await page.goto(url+'?'+new URLSearchParams({motion:'1',case:name,theme}))
  await page.waitForFunction(()=>window.carouselSizing?.api)
  await page.evaluate(dark=>document.documentElement.classList.toggle('dark',dark),theme==='dark')
  await page.evaluate(()=>document.fonts.ready)
  await page.evaluate(()=>{
    window.carouselMotionRunning=false
    window.carouselSizing.api.on('settle',()=>{window.carouselMotionRunning=false})
  })
}
