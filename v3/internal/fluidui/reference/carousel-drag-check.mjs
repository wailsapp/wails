// Six LTR paths from f3bfe9a10aae93979f6195271f2232b53d9e4415.
// Synthetic DOM events retain the branch clock; trusted CDP delivery is checked
// separately below, without comparing its wall-clock trajectory to the golden.
import assert from 'node:assert/strict'
import {readCarouselSizing} from './carousel-sizing-check.mjs'
import {prepareCarouselMotion} from './carousel-motion-check.mjs'

export async function checkCarouselDrag(page,url,fixtures,results,capture){
  await page.setViewportSize({width:760,height:500})
  for(const theme of ['light','dark'])for(const fixture of fixtures){
    await prepareCarouselMotion(page,url,fixture.case,theme)
    await recordDragPath(page,fixture,theme,results,capture)
  }
}

async function recordDragPath(page,fixture,theme,results,capture){
  const held=fixture.actions.findLast(action=>action.kind==='move').frame
  const released=fixture.actions.find(action=>action.kind==='up').frame+1
  for(let frame=0;frame<=fixture.frames;frame++){
    await page.evaluate(stepDragFrame,{frame,actions:fixture.actions})
    if(fixture.samples.includes(frame))results.push({name:fixture.name,theme,step:frame,
      ...await page.evaluate(readDragMotion),...await readCarouselSizing(page)})
    const phase=frame===held?'held':frame===released?'released':frame===fixture.frames?'settled':null
    if(phase&&capture)await capture(page,fixture.name,theme,phase,frame)
  }
}

function readDragMotion(){
  const engine=window.carouselSizing.api.internalEngine()
  return {offset:engine.offsetLocation.get(),motion:{location:engine.location.get(),target:engine.target.get(),
    velocity:engine.scrollBody.velocity(),duration:engine.scrollBody.duration(),dragging:engine.dragHandler.pointerDown()}}
}

function stepDragFrame({frame,actions}){
  function dispatchMouse(action){
    const type={down:'mousedown',move:'mousemove',up:'mouseup'}[action.kind]
    const event=new MouseEvent(type,{clientX:action.x,clientY:action.y,button:0,
      buttons:action.kind==='up'?0:1,bubbles:true,cancelable:true})
    Object.defineProperty(event,'timeStamp',{value:frame*1000/60})
    const target=action.kind==='down'?document.elementFromPoint(action.x,action.y):document
    target.dispatchEvent(event)
  }
  const api=window.carouselSizing.api,engine=api.internalEngine()
  if(frame&&window.carouselMotionRunning){engine.animation.update();engine.animation.render(0);engine.animation.stop()}
  for(const action of actions.filter(action=>action.frame===frame)){
    const wasRunning=window.carouselMotionRunning
    if(action.kind==='next')api.scrollNext()
    else dispatchMouse(action)
    engine.animation.stop()
    if(action.kind!=='down')window.carouselMotionRunning=true
    if(!wasRunning&&window.carouselMotionRunning)engine.animation.update()
  }
}

// CDP creates trusted browser input without sending any OS mouse events. These
// checks establish delivery and activation semantics, not numeric spring parity.
export async function checkTrustedCarouselDrag(page,url,theme){
  const client=await page.context().newCDPSession(page)
  try{
    const cases=[]
    for(const swipe of [false,true]){
      await prepareCarouselMotion(page,url,'full',theme)
      await page.evaluate(recordTrustedEvents)
      const button=page.locator('[data-slide-button="0"]')
      const bounds=await button.boundingBox()
      assert.ok(bounds,'first slide button has browser geometry')
      const point={x:bounds.x+bounds.width/2,y:bounds.y+bounds.height/2}
      const base=await page.evaluate(()=>performance.timeOrigin/1000+performance.now()/1000)
      await dispatchTrustedPath(client,point,base,swipe)
      const delivered=await page.evaluate(()=>({events:window.carouselTrustedEvents,
        clicked:document.querySelector('[data-slide-button="0"]').dataset.clicked==='true',
        dragging:window.carouselSizing.api.internalEngine().dragHandler.pointerDown(),
        offset:window.carouselSizing.api.internalEngine().offsetLocation.get()}))
      assertTrustedDelivery(delivered,swipe)
      cases.push({kind:swipe?'button-swipe':'button-click',baseTimestamp:base,...delivered,passed:true})
    }
    return {theme,cases,passed:true}
  }finally{await client.detach()}
}

function recordTrustedEvents(){
  window.carouselTrustedEvents=[]
  for(const type of ['mousedown','mousemove','mouseup','click'])document.addEventListener(type,event=>{
    window.carouselTrustedEvents.push({type:event.type,isTrusted:event.isTrusted,timeStamp:event.timeStamp,
      x:event.clientX,y:event.clientY,buttons:event.buttons,target:event.target.closest('[data-slide-button]')?.dataset.slideButton??null})
  },true)
}

async function dispatchTrustedPath(client,point,base,swipe){
  const send=(type,seconds,x,buttons,button='left')=>client.send('Input.dispatchMouseEvent',{
    type,x,y:point.y,button,buttons,clickCount:type==='mouseMoved'?0:1,timestamp:base+seconds})
  await send('mouseMoved',0,point.x,0,'none')
  await send('mousePressed',.01,point.x,1)
  if(swipe){
    await send('mouseMoved',.06,point.x-15,1)
    await send('mouseMoved',.11,point.x-30,1)
  }
  await send('mouseReleased',swipe?.14:.05,point.x-(swipe?30:0),0)
}

function assertTrustedDelivery(result,swipe){
  assert.ok(result.events.length>=4,'browser delivered the mouse sequence')
  assert.ok(result.events.every(event=>event.isTrusted),'all observed browser input is trusted')
  const down=result.events.find(event=>event.type==='mousedown')
  const up=result.events.find(event=>event.type==='mouseup')
  assert.ok(down&&up&&up.timeStamp>down.timeStamp,'explicit event timestamps progress')
  assert.equal(down.target,'0','press starts on the actual slide button')
  // Allow submillisecond rounding in Chromium's DOM event timestamps.
  assert.ok(Math.abs(up.timeStamp-down.timeStamp-(swipe?130:40))<.25,
    `browser retains the supplied input timing: ${JSON.stringify(result.events)}`)
  assert.equal(result.events.find(event=>event.type==='click')?.target,'0','release produces a click on the actual button')
  assert.equal(result.dragging,false,'mouseup ends Embla capture')
  assert.equal(result.clicked,!swipe,'plain click activates; button-origin swipe suppresses activation')
}
