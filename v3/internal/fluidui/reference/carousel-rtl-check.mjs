// Supplemental RTL behavior uses the installed browser components and public
// composition props. It does not derive expected coordinates from Go.
import assert from 'node:assert/strict'
import {readCarouselSizing} from './carousel-sizing-check.mjs'

async function prepareRTL(page,url,fixture,theme,extra={}){
  await page.goto(url+'?'+new URLSearchParams({case:fixture.case,theme,
    ancestor:fixture.ancestor??'ltr',local:fixture.local??'rtl',...extra}))
  await page.waitForFunction(()=>{
    const api=window.carouselSizing?.api,root=document.querySelector('[data-id="sizing-carousel"]')
    return api&&root&&api.internalEngine().options.direction===getComputedStyle(root).direction
  })
  await page.evaluate(dark=>document.documentElement.classList.toggle('dark',dark),theme==='dark')
  await page.evaluate(()=>document.fonts.ready)
  // Inherited direction resolves after the first DOM commit. Wait for the
  // wrapper's CSS icon rotation transition before measuring its final vector.
  await page.evaluate(async()=>{
    await new Promise(resolve=>requestAnimationFrame(resolve))
    await Promise.all(document.getAnimations().map(animation=>animation.finished.catch(error=>{
      if(error.name!=='AbortError')throw error
    })))
  })
}

export async function checkRTLComposition(page,url,fixtures){
  const results=[]
  for(const theme of ['light','dark'])for(const fixture of fixtures){
    await prepareRTL(page,url,fixture,theme,{keyboard:'raw'})
    const controls=await page.evaluate(readRTLControls)
    assert.equal(controls.cssDirection,fixture.effective,'actual CSS inheritance/override')
    assert.equal(controls.engineDirection,controls.cssDirection,'composition passes resolved CSS direction to Embla')
    assertRTLControls(controls,fixture)
    const navigation=await checkRTLControlClicks(page)
    const keys=[]
    for(const mode of ['raw','logical'])keys.push(await checkRTLKeys(page,url,fixture,theme,mode))
    results.push({name:fixture.name,theme,controls,navigation,keys,passed:true})
  }
  return results
}

async function checkRTLControlClicks(page){
  const states=[]
  for(const [control,index] of [['next',1],['previous',0]]){
    await page.locator(`[data-slot="carousel-${control}"]`).click()
    const actual=await readCarouselSizing(page)
    assert.equal(actual.index,index,`actual ${control} control selects the corresponding snap`)
    states.push({control,...actual})
  }
  return states
}

function readRTLControls(){
  const root=document.querySelector('[data-id="sizing-carousel"]'),bounds=root.getBoundingClientRect()
  const controls=['previous','next'].map(kind=>{
    const button=root.querySelector(`[data-slot="carousel-${kind}"]`),box=button.getBoundingClientRect()
    const svg=button.querySelector('svg'),matrix=svg.getScreenCTM()
    const tip=new DOMPoint(kind==='previous'?5:19,12).matrixTransform(matrix)
    const tail=new DOMPoint(kind==='previous'?19:5,12).matrixTransform(matrix)
    return {kind,x:box.x-bounds.x,y:box.y-bounds.y,width:box.width,height:box.height,
      arrowX:tip.x-tail.x,arrowY:tip.y-tail.y,disabled:button.disabled}
  })
  return {cssDirection:getComputedStyle(root).direction,explicitDirection:root.getAttribute('dir'),
    ancestorDirection:root.parentElement.getAttribute('dir'),width:bounds.width,height:bounds.height,
    engineDirection:window.carouselSizing.api.internalEngine().options.direction,controls}
}

function assertRTLControls(result,fixture){
  const [previous,next]=result.controls
  if(fixture.vertical){
    assert.ok(previous.y<0&&next.y>result.height,'vertical controls stay above/below')
    assert.ok(previous.arrowY<0&&next.arrowY>0,'vertical arrows stay up/down')
  }else{
    const rtl=fixture.effective==='rtl'
    assert.equal(previous.x>result.width,rtl,'previous control uses the logical start edge')
    assert.equal(next.x<0,rtl,'next control uses the logical end edge')
    assert.equal(previous.arrowX>0,rtl,'previous icon follows logical direction')
    assert.equal(next.arrowX<0,rtl,'next icon follows logical direction')
  }
  assert.ok(previous.width===32&&next.width===32,'public control composition preserves sizing')
}

async function checkRTLKeys(page,url,fixture,theme,mode){
  await prepareRTL(page,url,fixture,theme,{keyboard:mode})
  await page.evaluate(()=>{
    window.carouselRTLKeys=[]
    document.addEventListener('keydown',event=>window.carouselRTLKeys.push({key:event.key,isTrusted:event.isTrusted}),true)
  })
  const states=[]
  for(const key of ['ArrowLeft','ArrowRight','ArrowUp','ArrowDown']){
    await page.evaluate(()=>window.carouselSizing.api.scrollTo(1,true))
    await page.locator('[data-id="sizing-carousel"]').focus()
    await page.keyboard.press(key)
    const state=await readCarouselSizing(page)
    assert.equal(state.index,expectedKeyIndex(key,fixture,mode),`${fixture.name}/${mode}/${key}`)
    states.push({key,...state})
  }
  const delivered=await page.evaluate(()=>window.carouselRTLKeys)
  assert.equal(delivered.length,4)
  assert.ok(delivered.every(event=>event.isTrusted),'keyboard delivery is trusted browser input')
  return {mode,states,delivered,passed:true}
}

function expectedKeyIndex(key,fixture,mode){
  // Raw pinned shadcn only binds Left/Right, independently of RTL/orientation.
  let previous='ArrowLeft',next='ArrowRight'
  if(mode==='logical'){
    if(fixture.vertical){previous='ArrowUp';next='ArrowDown'}
    else if(fixture.effective==='rtl'){previous='ArrowRight';next='ArrowLeft'}
  }
  return key===previous?0:key===next?2:1
}

export async function checkRTLDirectionLifecycle(page,url,fixtures){
  const results=[]
  for(const theme of ['light','dark'])for(const fixture of fixtures){
    await prepareRTL(page,url,fixture,theme,{motion:'1'})
    await page.evaluate(beginDirectionLifecycle,fixture.kind)
    const before=await readDirectionState(page)
    await changeDirection(page,fixture.to)
    const changed=await readDirectionState(page)
    assert.equal(changed.index,before.index,'Embla reInit retains selected snap')
    assert.equal(changed.dragging,false,'direction reInit discards old pointer capture')
    await page.evaluate(()=>document.dispatchEvent(new MouseEvent('mouseup',{
      clientX:270,clientY:80,button:0,buttons:0,bubbles:true,cancelable:true})))
    const released=await readDirectionState(page)
    assert.equal(released.index,changed.index,'stale release cannot select another snap')
    assert.equal(released.offset,changed.offset,'stale release cannot move the new track')
    let restored
    if(fixture.vertical){
      await changeDirection(page,fixture.from)
      restored=await readDirectionState(page)
      assert.deepEqual(restored.visible,changed.visible,'vertical snap geometry does not reverse with direction')
      assert.equal(restored.offset,changed.offset,'vertical offset sign stays unchanged')
    }
    results.push({name:fixture.name,theme,before,changed,released,restored,
      browserReinitResetTrajectory:before.offset!==changed.offset,passed:true})
  }
  return results
}

function beginDirectionLifecycle(kind){
  const api=window.carouselSizing.api
  api.scrollTo(1,true)
  let engine=api.internalEngine()
  if(kind==='drag'){
    for(const [type,x,time] of [['mousedown',200,0],['mousemove',240,50],['mousemove',270,100]]){
      const event=new MouseEvent(type,{clientX:x,clientY:80,button:0,buttons:1,bubbles:true,cancelable:true})
      Object.defineProperty(event,'timeStamp',{value:time})
      ;(type==='mousedown'?document.elementFromPoint(x,80):document).dispatchEvent(event)
      engine.animation.stop()
      engine.animation.update();engine.animation.render(0)
    }
  }else{
    api.scrollNext();engine.animation.stop()
    for(let frame=0;frame<8;frame++){engine.animation.update();engine.animation.render(0)}
  }
  engine.animation.stop()
}

async function changeDirection(page,direction){
  await page.evaluate(async direction=>{
    const api=window.carouselSizing.api
    const reinitialized=new Promise(resolve=>{
      function done(){api.off('reInit',done);resolve()}
      api.on('reInit',done)
    })
    window.carouselSizing.direction({ancestor:direction,local:'inherit'})
    await reinitialized
    api.internalEngine().animation.stop()
  },direction)
}

async function readDirectionState(page){
  return {...await readCarouselSizing(page),...await page.evaluate(()=>{
    const engine=window.carouselSizing.api.internalEngine()
    return {direction:engine.options.direction,offset:engine.offsetLocation.get(),dragging:engine.dragHandler.pointerDown()}
  })}
}

export async function checkTrustedRTLMouse(page,url){
  const client=await page.context().newCDPSession(page),results=[]
  try{
    for(const theme of ['light','dark'])for(const swipe of [false,true]){
      await prepareRTL(page,url,{case:'rtl-full'},theme,{motion:'1'})
      await page.evaluate(recordRTLMouse)
      const box=await page.locator('[data-slide-button="0"]').boundingBox()
      const point={x:box.x+box.width/2,y:box.y+box.height/2}
      const base=await page.evaluate(()=>performance.timeOrigin/1000+performance.now()/1000)
      await sendRTLMouse(client,point,base,swipe)
      const actual=await page.evaluate(()=>({events:window.carouselRTLMouse,
        clicked:document.querySelector('[data-slide-button="0"]').dataset.clicked==='true',
        dragging:window.carouselSizing.api.internalEngine().dragHandler.pointerDown()}))
      assertRTLMouse(actual,swipe)
      results.push({theme,kind:swipe?'rightward-button-swipe':'button-click',baseTimestamp:base,...actual,passed:true})
    }
    return results
  }finally{await client.detach()}
}

function recordRTLMouse(){
  window.carouselRTLMouse=[]
  for(const type of ['mousedown','mousemove','mouseup','click'])document.addEventListener(type,event=>{
    window.carouselRTLMouse.push({type:event.type,isTrusted:event.isTrusted,timeStamp:event.timeStamp,
      x:event.clientX,y:event.clientY,target:event.target.closest('[data-slide-button]')?.dataset.slideButton??null})
  },true)
}

async function sendRTLMouse(client,point,base,swipe){
  const send=(type,seconds,x,buttons,button='left')=>client.send('Input.dispatchMouseEvent',{
    type,x,y:point.y,buttons,button,clickCount:type==='mouseMoved'?0:1,timestamp:base+seconds})
  await send('mouseMoved',0,point.x,0,'none')
  await send('mousePressed',.01,point.x,1)
  if(swipe){await send('mouseMoved',.06,point.x+15,1);await send('mouseMoved',.11,point.x+30,1)}
  await send('mouseReleased',swipe?.14:.05,point.x+(swipe?30:0),0)
}

function assertRTLMouse(actual,swipe){
  assert.ok(actual.events.length>=4&&actual.events.every(event=>event.isTrusted),'trusted CDP RTL mouse delivery')
  const down=actual.events.find(event=>event.type==='mousedown'),up=actual.events.find(event=>event.type==='mouseup')
  assert.ok(Math.abs(up.timeStamp-down.timeStamp-(swipe?130:40))<.25,'explicit timestamps survive DOM clock rounding')
  assert.equal(actual.events.find(event=>event.type==='click')?.target,'0','click is delivered to the actual button')
  assert.equal(actual.clicked,!swipe,'RTL button click activates; rightward swipe suppresses activation')
  assert.equal(actual.dragging,false,'trusted release ends pointer capture')
}
