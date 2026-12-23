import {checkTooltipContent} from './tooltip-content-check.mjs'
import http from 'node:http'
import fs from 'node:fs/promises'
import path from 'node:path'
import assert from 'node:assert/strict'
import {chromium} from 'playwright'
import {softwareBrowserOptions,softwareRenderingMode} from './software-browser.mjs'
import {checkSelectTypeahead} from './select-typeahead-check.mjs'
import {checkTextGraphemes} from './text-grapheme-check.mjs'
import {checkTextBackspace} from './text-backspace-check.mjs'
import {checkFontFallback} from './font-fallback-check.mjs'
import {checkDialogPlacement} from './dialog-placement-check.mjs'
import {checkCalendarDirection} from './calendar-direction-check.mjs'
import {checkTooltipInteractions} from './tooltip-interaction-check.mjs'
import {checkTooltipPlacement,checkTooltipDismissal} from './tooltip-placement-check.mjs'

const root=path.resolve('..')
const artifact=path.join(root,'artifacts/browser-new-controls-interactions.json')
const browserOptions=softwareBrowserOptions()
const types={'.js':'text/javascript','.css':'text/css','.ttf':'font/ttf','.html':'text/html'}
const server=http.createServer(async(req,res)=>{
  const file=path.resolve(root,'.'+decodeURIComponent(new URL(req.url,'http://localhost').pathname))
  if(!file.startsWith(root+path.sep)){res.writeHead(403).end();return}
  try{res.setHeader('Content-Type',types[path.extname(file)]??'application/octet-stream');res.end(await fs.readFile(file))}catch{res.writeHead(404).end()}
})
let browser
const result={renderingMode:softwareRenderingMode,args:browserOptions.args,combobox:[],contextmenu:[],popover:[],popoverPlacement:[],selectTypeahead:[],dialogPlacement:[],tooltipPlacement:[],tooltipDismissal:[],tooltipInteractions:[],tooltipContent:[],calendarDirection:[],textGraphemes:[],textBackspace:[],fontFallback:[]}
try{
  await new Promise((resolve,reject)=>server.once('error',reject).listen(0,'127.0.0.1',resolve))
  browser=await chromium.launch(browserOptions)
  result.browser=browser.version()
  const page=await browser.newPage({viewport:{width:772,height:636}})
  page.setDefaultTimeout(3000)
  const key=async value=>{await page.keyboard.press(value);await page.waitForTimeout(150)}
  const url=view=>`http://127.0.0.1:${server.address().port}/reference/index.html?view=${view}`
  await checkTooltipContent(page,url('tooltipcontent'),JSON.parse(await fs.readFile(path.join(root,'testdata/tooltip-content.json'),'utf8')),result.tooltipContent)
  const fallbackCases=JSON.parse(await fs.readFile(path.join(root,'testdata/font-fallback.json'),'utf8'))
  await checkFontFallback(page,root,fallbackCases,result.fontFallback)
  const graphemeCases=JSON.parse(await fs.readFile(path.join(root,'testdata/text-graphemes.json'),'utf8'))
  await checkTextGraphemes(page,graphemeCases,result.textGraphemes)
  const backspaceCases=JSON.parse(await fs.readFile(path.join(root,'testdata/text-backspace.json'),'utf8'))
  await checkTextBackspace(page,backspaceCases,result.textBackspace)
  await checkSelectTypeahead(page,url('selecttypeahead'),result.selectTypeahead)
  await page.goto(url('combobox'))
  const input=page.locator('[data-id="combobox-input"]')
  await input.waitFor()
  const comboState=async step=>{await page.waitForTimeout(150);result.combobox.push({step,...await page.evaluate(()=>({
    value:document.querySelector('[data-id="combobox-input"]').value,
    active:document.activeElement?.getAttribute('data-id'),
    activeSlot:document.activeElement?.getAttribute('data-slot'),
    expanded:document.querySelector('[data-id="combobox-input"]').getAttribute('aria-expanded'),
    items:Array.from(document.querySelectorAll('[data-id="combobox-popup"] [data-slot="combobox-item"]'),n=>({text:n.textContent,highlighted:n.hasAttribute('data-highlighted')})),
    clearableValue:document.querySelector('[data-id="combobox-svelte"]').value,
  }))})}
  await input.fill('sve')
  await comboState('query sve')
  await key('ArrowDown')
  await comboState('ArrowDown')
  await key('Enter')
  await comboState('Enter commits selection')
  await input.fill('Vue')
  await key('Escape')
  await comboState('Escape after editing committed Svelte')
  await key('Tab')
  await comboState('Tab from first input')
  await page.locator('[data-slot="combobox-clear"]').click()
  await comboState('clear second input')

  await page.goto(url('contextmenu'))
  const target=page.locator('[data-id="contextmenu-target"]')
  await target.waitFor()
  // The official trigger is a span. Make the host focusable only for this
  // keyboard probe; this does not add a keyboard handler or alter its styling.
  await target.evaluate(node=>{node.tabIndex=0;node.focus()})
  const contextState=async step=>result.contextmenu.push({step,...await page.evaluate(()=>({
    active:document.activeElement?.getAttribute('data-id'),
    activeText:document.activeElement?.textContent,
    rootOpen:!!document.querySelector('[data-id="contextmenu-popup"][data-state="open"]'),
    submenusOpen:document.querySelectorAll('[data-slot="context-menu-sub-content"][data-state="open"]').length,
  }))})
  await key('Shift+F10')
  await contextState('Shift+F10 on host made focusable with tabindex=0')
  await key('Escape')
  await page.mouse.click(292,112,{button:'right'})
  await page.locator('[data-id="contextmenu-popup"]').waitFor()
  await page.waitForTimeout(150)
  await key('ArrowDown')
  await key('ArrowDown')
  await key('ArrowDown')
  await contextState('ArrowDown three times skips label disabled and separator')
  await key('ArrowRight')
  await page.locator('[data-id="contextmenu-submenu"]').waitFor()
  await contextState('ArrowRight opens More tools')
  await key('ArrowDown')
  await key('ArrowDown')
  await key('ArrowRight')
  await contextState('ArrowRight opens nested Developer tools')
  await key('ArrowLeft')
  await contextState('ArrowLeft closes nested level')
  await key('ArrowLeft')
  await contextState('ArrowLeft closes More tools')
  await key('ArrowRight')
  await key('Escape')
  await contextState('Escape from open submenu')

  await page.goto(url('overlays'))
  const popup=page.locator('[data-slot="popover-content"]')
  await popup.waitFor()
  const fields=popup.locator('input')
  const toggle=popup.locator('[role="switch"]')
  const popoverState=async step=>{
    const state=await page.evaluate(()=>{
      const popup=document.querySelector('[data-slot="popover-content"]')
      const active=document.activeElement
      return {
        open:popup?.getAttribute('data-state')==='open',
        active:active?.getAttribute('data-id')??active?.getAttribute('data-slot'),
        fieldIndex:popup?Array.from(popup.querySelectorAll('input')).indexOf(active):-1,
      }
    })
    result.popover.push({step,...state})
    return state
  }
  await fields.first().focus()
  await key('Tab')
  assert.equal((await popoverState('Tab reaches second field')).fieldIndex,1)
  await key('Tab')
  assert.equal((await popoverState('Tab reaches switch')).active,'switch')
  await key('Tab')
  assert.equal((await popoverState('Tab wraps to first field')).fieldIndex,0)
  await key('Shift+Tab')
  assert.equal((await popoverState('Shift+Tab wraps to switch')).active,'switch')
  assert.equal(await toggle.evaluate(node=>node===document.activeElement),true)
  await page.locator('[data-id="dialog-trigger"]').focus()
  await popup.waitFor({state:'hidden'})
  const departed=await popoverState('Outside focus dismisses without restoring trigger focus')
  assert.equal(departed.open,false)
  assert.equal(departed.active,'dialog-trigger')

  const placementCases=JSON.parse(await fs.readFile(path.join(root,'testdata/popover-placement.json'),'utf8'))
  await page.setViewportSize({width:320,height:300})
  for(const fixture of placementCases){
    await page.goto(url('popoverplacement')+'&case='+encodeURIComponent(fixture.name))
    const popup=page.locator('[data-id="placement-popup"]')
    await popup.waitFor()
    await popup.evaluate(async node=>{
      await Promise.all(node.getAnimations().map(animation=>animation.finished))
      await new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve)))
    })
    const anchor=await page.locator('[data-id="placement-anchor"]').boundingBox()
    const actual=await popup.boundingBox()
    result.popoverPlacement.push({name:fixture.name,anchor,actual,expected:fixture.want})
    assert.ok(actual,fixture.name+' has no popup bounds')
    assert.ok(anchor,fixture.name+' has no anchor bounds')
    for(const [field,key] of [['x','X'],['y','Y'],['width','W'],['height','H']]){
      assert.ok(Math.abs(anchor[field]-fixture.anchor[key])<0.6,`${fixture.name} anchor ${field}: ${anchor[field]} != ${fixture.anchor[key]}`)
      assert.ok(Math.abs(actual[field]-fixture.want[key])<0.6,`${fixture.name} ${field}: ${actual[field]} != ${fixture.want[key]}`)
    }
  }
  const dialogCases=JSON.parse(await fs.readFile(path.join(root,'testdata/dialog-placement.json'),'utf8'))
  await checkDialogPlacement(page,url('dialogplacement'),dialogCases,result.dialogPlacement)
  const tooltipCases=JSON.parse(await fs.readFile(path.join(root,'testdata/tooltip-placement.json'),'utf8'))
  await checkTooltipPlacement(page,url('tooltipplacement'),tooltipCases,result.tooltipPlacement)
  await checkTooltipDismissal(page,url('tooltipplacement'),result.tooltipDismissal)
  const tooltipPaths=JSON.parse(await fs.readFile(path.join(root,'testdata/tooltip-interaction.json'),'utf8'))
  await checkTooltipInteractions(page,url('tooltipinteraction'),tooltipPaths,result.tooltipInteractions)
  const calendarCases=JSON.parse(await fs.readFile(path.join(root,'testdata/calendar-direction.json'),'utf8'))
  await checkCalendarDirection(page,url('calendardirection'),calendarCases,result.calendarDirection)
}catch(error){result.error=String(error);process.exitCode=1}
finally{
  try{await fs.mkdir(path.dirname(artifact),{recursive:true});await fs.writeFile(artifact,JSON.stringify(result,null,2)+'\n')}finally{
    try{await browser?.close()}finally{await new Promise(resolve=>server.close(resolve))}
  }
}
console.log(JSON.stringify(result,null,2))
