// Run against scripts/browser.py --serve. Uses the real WEBGL_lose_context API.
import assert from 'node:assert/strict';
import { mkdir, writeFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
const { chromium } = await import(process.env.PLAYWRIGHT_MODULE || new URL('../reference/node_modules/playwright/index.mjs', import.meta.url).href);
const output = fileURLToPath(new URL('../artifacts/browser-context-checks/', import.meta.url));
await mkdir(output, { recursive: true });
const browser = await chromium.launch({executablePath:process.env.CHROME_BIN || undefined, headless:true, args:['--use-angle=swiftshader','--enable-unsafe-swiftshader']});
const report = {platform:process.platform,browser:browser.version(),cases:[]};
const command = process.platform === 'darwin' ? 'Meta' : 'Control';
try {
 for (const colorScheme of ['light','dark']) {
  const context = await browser.newContext({viewport:{width:1280,height:800},colorScheme,reducedMotion:'reduce'});
  const page = await context.newPage();
  const errors=[];
  page.on('pageerror',e=>errors.push(e.message));
  page.on('console',message=>console.log(message.text()));
  try {
   await page.goto(`${process.env.FLUIDUI_WEB_URL || 'http://127.0.0.1:8841/'}?section=shared-controls&test=1`);
   await page.waitForFunction(()=>document.documentElement.dataset.fluiduiReady==='true',null,{timeout:60000});
   const inspect=()=>page.evaluate(()=>JSON.parse(fluiduiInspect()));
   const click=async id=>{const b=(await inspect()).widgets.find(w=>w.id===id).bounds;await page.mouse.click(b.X+b.W/2,b.Y+b.H/2);};
   await click('shared-name');
   await page.waitForFunction(()=>JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').focused);
   await page.keyboard.press(`${command}+a`);
   await page.waitForFunction(()=>JSON.parse(fluiduiInspect()).selection[0] === 0 && JSON.parse(fluiduiInspect()).selection[1] === 'FluidUI workspace'.length);
   await page.waitForFunction(()=>document.activeElement?.id === 'ebitengine-textinput');
   await page.keyboard.type('Unsaved recovery', {delay:15});
   await page.waitForFunction(()=>JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').text==='Unsaved recovery');
   await click('shared-combine');
   await page.waitForFunction(()=>JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-controls-group').parent==='shared-destination');
   // A stable unfocused frame gives exact screenshot comparison, including text,
   // packed glyph pages, icon coverage, gradients and rounded clipped layers.
   await page.mouse.move(1270,790);
   await page.waitForTimeout(700);
   console.log('Stable edited frame',colorScheme);
   const original=await page.screenshot({path:`${output}${colorScheme}-before.png`});
   await page.evaluate(()=>{
    window.contextIdentity={};
    window.expectedContextIdentity=window.contextIdentity;
    const canvas=document.querySelector('canvas');
    const gl=canvas.getContext('webgl2');
    window.lossExtension=gl.getExtension('WEBGL_lose_context');
    if (!window.lossExtension) throw new Error('WEBGL_lose_context unavailable');
    window.lossCount=0;
    canvas.addEventListener('webglcontextlost',()=>window.lossCount++);
   });
   for (let cycle=1;cycle<=2;cycle++) {
    console.log('Losing context',colorScheme,cycle);
    await page.evaluate(()=>lossExtension.loseContext());
    await page.waitForFunction(cycle=>window.lossCount===cycle,cycle);
    await page.waitForTimeout(100);
    await page.evaluate(()=>lossExtension.restoreContext());
    await page.waitForFunction(cycle=>JSON.parse(fluiduiInspect()).graphicsGeneration===cycle,cycle,{timeout:30000});
    assert.equal(await page.evaluate(()=>contextIdentity===expectedContextIdentity),true,'page reloaded');
    const snapshot=await inspect();
    assert.equal(snapshot.widgets.find(w=>w.id==='shared-name').text,'Unsaved recovery');
    assert.equal(snapshot.widgets.find(w=>w.id==='shared-controls-group').parent,'shared-destination');
    await page.waitForTimeout(500);
    const restored=await page.screenshot({path:`${output}${colorScheme}-restored-${cycle}.png`});
    assert.equal(restored.equals(original),true,`recovered pixels differ (${colorScheme}, cycle ${cycle})`);
   }
   await click('shared-name');
   await page.waitForFunction(()=>JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').focused);
   await page.keyboard.press(`${command}+a`);
   await page.waitForFunction(()=>JSON.parse(fluiduiInspect()).selection[0] === 0 && JSON.parse(fluiduiInspect()).selection[1] === 'Unsaved recovery'.length);
   const selected=(await inspect()).selection;
   await page.evaluate(()=>lossExtension.loseContext());
   await page.waitForFunction(()=>window.lossCount===3);
   await page.waitForTimeout(100);
   await page.evaluate(()=>lossExtension.restoreContext());
   await page.waitForFunction(()=>JSON.parse(fluiduiInspect()).graphicsGeneration===3);
   assert.equal((await inspect()).widgets.find(w=>w.id==='shared-name').focused,true);
   assert.deepEqual((await inspect()).selection,selected,'selection changed after context loss');
   await page.keyboard.press(`${command}+z`);
   await page.waitForFunction(()=>JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').text==='Unsaved recover');
   await page.keyboard.press(`${command}+Shift+z`);
   await page.waitForFunction(()=>JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').text==='Unsaved recovery');
   assert.deepEqual(errors,[]);
   report.cases.push({colorScheme,passed:true,cycles:3,exactPixels:true,focusedSelection:true,undo:true});
   console.log(`PASS ${colorScheme}: repeated context restoration, exact pixels, unsaved state, undo`);
  } catch(error) {
   report.cases.push({colorScheme,passed:false,error:String(error)});
   await page.screenshot({path:`${output}${colorScheme}-failure.png`});
   throw error;
  } finally { await context.close(); }
 }
} finally {await writeFile(`${output}report.json`,JSON.stringify(report,null,2)+'\n');await browser.close();}
