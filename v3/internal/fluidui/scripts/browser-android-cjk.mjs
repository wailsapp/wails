// Real Pinyin candidates on an explicitly owned Android emulator. Configure
// Pinyin only in a disposable AVD clone; provide screenshot-reviewed key maps.
import assert from 'node:assert/strict';
import { timedCommand, waitForAndroidKeyboard } from './android-ime-observer.mjs';
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';

const required = name => { assert.ok(process.env[name], `${name} is required`); return process.env[name]; };
const serial = required('ANDROID_SERIAL'), avd = required('FLUIDUI_ANDROID_AVD');
const bootID = required('FLUIDUI_ANDROID_BOOT_ID');
const target = new URL(required('FLUIDUI_WEB_URL'));
const endpoint = new URL(required('ANDROID_CDP_URL'));
assert.equal(target.hostname, '127.0.0.1');
assert.equal(endpoint.hostname, '127.0.0.1');
const output = resolve(required('FLUIDUI_TAP_OUTPUT'));
const mode = required('FLUIDUI_CJK_MODE');
assert.ok(mode === 'off' || mode === 'on');
const subjects = (process.env.FLUIDUI_CJK_SUBJECTS || 'same,plain,fluidui').split(',');
assert.ok(subjects.every(subject => ['same', 'plain', 'fluidui'].includes(subject)));
const adb = (...args) => execFileSync('adb', ['-s', serial, ...args], { encoding: 'utf8', timeout: 20000 });
assert.equal(adb('shell', 'getprop', 'ro.kernel.qemu').trim(), '1');
assert.equal(adb('shell', 'getprop', 'ro.boot.qemu.avd_name').trim(), avd);
assert.equal(adb('shell', 'cat', '/proc/sys/kernel/random/boot_id').trim(), bootID);
const { chromium } = await import(required('PLAYWRIGHT_MODULE'));
const browser = await chromium.connectOverCDP(endpoint.href);
const report = { serial, avd, bootID, browser: browser.version(), nativeInputSource: 'Android touchscreen/Gboard', cases: [] };
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));
await mkdir(output, { recursive: true });
const screen = async name => {
  const image = execFileSync('adb', ['-s', serial, 'exec-out', 'screencap', '-p'], { timeout: 20000 });
  await writeFile(resolve(output, name), image);
};
const reviewed = async name => {
  const deadline = Date.now() + 120000;
  while (Date.now() < deadline) {
    try {
      const map = JSON.parse(await readFile(resolve(output, name), 'utf8'));
      assert.equal(map.screenshot, map.screenshot.split('/').at(-1), 'screenshot must be in the output directory');
      const image = await readFile(resolve(output, map.screenshot));
      assert.equal(createHash('sha256').update(image).digest('hex'), map.screenshotSHA256);
      return map;
    } catch (error) { if (error.code !== 'ENOENT') throw error; }
    await sleep(200);
  }
  throw Error(`reviewed native geometry missing: ${name}`);
};
let page, read;
try {
  page = await browser.contexts()[0].newPage();
  await page.bringToFront();
  const cdp = await page.context().newCDPSession(page);
  await cdp.send('Runtime.enable');
  read = async expression => {
    const result = await cdp.send('Runtime.evaluate', { expression, returnByValue: true, userGesture: false });
    assert.ok(!result.exceptionDetails, JSON.stringify(result.exceptionDetails));
    return result.result.value;
  };
  const waitFor = async (expression, message) => {
    const deadline = Date.now() + 15000;
    while (Date.now() < deadline) { if (await read(expression)) return; await sleep(100); }
    throw Error(message);
  };
  const display = adb('shell', 'wm', 'size').match(/Physical size: (\d+)x(\d+)/);
  assert.ok(display, 'owned display dimensions unavailable');
  const [width, height] = display.slice(1).map(Number);
  const tap = point => {
    assert.ok(Array.isArray(point) && point.length === 2 && point.every(Number.isInteger));
    assert.ok(point[0] >= 0 && point[0] < width && point[1] >= 0 && point[1] < height);
    adb('shell', 'input', 'tap', ...point.map(String));
  };
  for (const subject of subjects) for (const theme of ['light', 'dark']) {
    const label = `${mode}-${subject}-${theme}`;
    const state = subject === 'fluidui' ? 'JSON.parse(fluiduiInspect())' : '({text:field.value,selection:[field.selectionStart,field.selectionEnd],focused:document.activeElement===field})';
    const entry = { theme, subject, mode, nativeKeys: [] };
    report.cases.push(entry);
    const url = new URL(target);
    if (subject !== 'fluidui') url.pathname = `/control-${subject}.html`;
    url.search = new URLSearchParams({ section: 'shared-controls', theme, test: '1', cjk: theme }).toString();
    await cdp.send('Page.navigate', { url: url.href });
    await waitFor(subject === 'fluidui' ? "document.documentElement?.dataset.fluiduiReady==='true'" : "!!document.querySelector('#field')", 'owned page did not become ready');
    await read(`(() => {
      window.nativeCJKTrace = [];
      window.nativeDispatch = [];
      const originalDispatch = EventTarget.prototype.dispatchEvent;
      EventTarget.prototype.dispatchEvent = function(event) {
        if (event.type.startsWith('composition')) nativeDispatch.push({type:event.type,target:this.id,stack:new Error().stack});
        return originalDispatch.call(this,event);
      };
      for (const name of ['keydown','keyup','beforeinput','compositionstart','compositionupdate','compositionend','input']) {
        document.addEventListener(name, event => nativeCJKTrace.push({
          type:event.type, data:event.data, inputType:event.inputType, composing:event.isComposing,
          trusted:event.isTrusted, key:event.key, code:event.code, control:event.ctrlKey, shift:event.shiftKey,
          targetID:event.target?.id, targetTag:event.target?.tagName, constructor:event.constructor?.name,
          documentURL:location.href, stack:event.isTrusted ? undefined : new Error().stack
        }), true);
      }
    })()`);
    const before = await read(subject === 'fluidui' ? "({height:innerHeight,dpr:devicePixelRatio,widget:JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name')})" : "(()=>{const b=field.getBoundingClientRect();return {height:innerHeight,dpr:devicePixelRatio,widget:{text:field.value,bounds:{X:b.x,Y:b.y,W:b.width,H:b.height}}}})()");
    adb('shell', 'uiautomator', 'dump', '/sdcard/fluidui-cjk-browser.xml');
    const xml = adb('shell', 'cat', '/sdcard/fluidui-cjk-browser.xml');
    const holder = xml.match(/<node[^>]*resource-id="com.android.chrome:id\/compositor_view_holder"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"/);
    assert.ok(holder, 'Chrome compositor bounds missing');
    entry.document = await read("({url:location.href,fluidui:typeof fluiduiInspect,goRuntime:typeof Go,canvasCount:document.querySelectorAll('canvas').length,scripts:[...document.scripts].map(s=>({src:s.src,text:s.textContent}))})");
    if (subject !== 'fluidui') {
      assert.equal(entry.document.fluidui, 'undefined');
      assert.equal(entry.document.goRuntime, 'undefined');
      assert.equal(entry.document.canvasCount, 0);
    }
    const b = before.widget.bounds;
    tap([Math.round(Number(holder[1]) + (b.X + 20) * before.dpr), Math.round(Number(holder[4]) - before.height * before.dpr + (b.Y + b.H / 2) * before.dpr)]);
    await waitFor(`document.activeElement?.id==='${subject==='fluidui'?'ebitengine-textinput':'field'}'`, 'native tap did not focus the editor');
    entry.keyboard = await waitForAndroidKeyboard(true, {
      probe: () => timedCommand(() => adb('shell', 'dumpsys', 'input_method')), sleep, timeoutMS: 5000,
    });
    assert.ok(entry.keyboard.matched, 'native keyboard window did not become visible');
    await screen(`keyboard-${label}-initial.png`);
    const keys = await reviewed(`keys-${label}.json`);
    await page.keyboard.press(mode === 'on' ? 'End' : 'Control+a');
    await waitFor(subject === 'fluidui' ? `JSON.parse(fluiduiInspect()).selection.join(',')==='${mode === 'on' ? before.widget.text.length : 0},${before.widget.text.length}'` : `field.selectionStart===${mode === 'on' ? before.widget.text.length : 0}&&field.selectionEnd===${before.widget.text.length}`, 'initial selection failed');
    for (const key of ['n', 'i', 'h', 'a', 'o']) { tap(keys.keys[key]); entry.nativeKeys.push(key); }
    if (mode === 'on') {
      const ends = await read("nativeCJKTrace.filter(e=>e.type==='compositionend').length");
      adb('shell', 'input', 'keyevent', '111'); // Native Escape cancels the pending preedit.
      await waitFor(`nativeCJKTrace.filter(e=>e.type==='compositionend').length>${ends}`, 'native Escape did not end composition');
      entry.cancel = await read(`({state:${state},events:nativeCJKTrace.slice()})`);
      const end = entry.cancel.events.filter(event => event.type === 'compositionend').at(-1);
      assert.equal(end.data, '', 'native Escape committed rather than cancelling');
      const cancelledText = subject === 'fluidui' ? entry.cancel.state.widgets.find(widget => widget.id === 'shared-name').text : entry.cancel.state.text;
      assert.equal(cancelledText, before.widget.text, 'cancel did not restore the original value');
      await page.keyboard.press('Control+a');
      await waitFor(subject === 'fluidui' ? `JSON.parse(fluiduiInspect()).selection.join(',')==='0,${before.widget.text.length}'` : `field.selectionStart===0&&field.selectionEnd===${before.widget.text.length}`, 'select-all after cancel failed');
      for (const key of ['n', 'i', 'h', 'a', 'o']) { tap(keys.keys[key]); entry.nativeKeys.push(key); }
    }
    await sleep(500);
    entry.precommit = await read(`({state:${state},events:nativeCJKTrace.slice(),editor:{value:document.activeElement.value,attributes:document.activeElement.outerHTML}})`);
    await writeFile(resolve(output, `precommit-${label}.json`), JSON.stringify(entry.precommit, null, 2));
    await writeFile(resolve(output, `ime-${label}.txt`), adb('shell', 'dumpsys', 'input_method'));
    await screen(`candidates-${label}.png`);
    const candidate = await reviewed(`candidate-${label}.json`);
    tap(candidate.point);
    const text = subject === 'fluidui' ? "JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').text" : 'field.value';
    await waitFor(`${text}==='你好'`, 'native candidate did not commit 你好');
    entry.events = await read('nativeCJKTrace');
    entry.authorDispatch = await read('nativeDispatch');
    entry.eventRoute = entry.events.some(event => event.type === 'compositionstart') ? 'composition' : 'replacement';
    if (mode === 'on') {
      assert.ok(entry.events.some(event => event.type === 'compositionstart' && event.trusted));
      assert.ok(entry.events.some(event => event.type === 'compositionupdate' && event.trusted));
      // Clean HTML controls on Chrome 133 also report untrusted end events.
      assert.ok(entry.events.some(event => event.type === 'compositionend'));
    }
    await screen(`committed-${label}.png`);
    await page.keyboard.press('Control+z');
    await waitFor(`${text}!=='你好'`, 'undo did not change the committed value');
    entry.undoText = await read(text);
    await page.keyboard.press('Control+Shift+z');
    await waitFor(`${text}==='你好'`, 'redo did not restore the CJK commit');
    if (subject === 'fluidui') await page.keyboard.press('Tab');
    else tap([Number(holder[1]) + 30, Math.round(Number(holder[4]) - before.height * before.dpr + 40)]);
    await waitFor(subject === 'fluidui' ? "!JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').focused" : "document.activeElement!==field", 'blur failed');
    assert.equal(await read(text), '你好', 'blur discarded CJK text');
    entry.nativeCandidateCommit = true;
    entry.undoRedo = true;
    entry.blurRetention = true;
    entry.finalText = '你好';
  }
} catch (error) {
  report.error = String(error);
  report.failureCaptureErrors = [];
  for (const [name, capture] of [
    ['screen', () => screen('failure.png')],
    ['ime', () => writeFile(resolve(output, 'failure-ime.txt'), adb('shell', 'dumpsys', 'input_method'))],
    ['dom', async () => writeFile(resolve(output, 'failure-dom.json'), JSON.stringify(await read("({active:document.activeElement?.outerHTML,events:window.nativeCJKTrace})"), null, 2))],
  ]) {
    try { await capture(); }
    catch (captureError) { report.failureCaptureErrors.push({ name, error: String(captureError) }); }
  }
  throw error;
} finally {
  await writeFile(resolve(output, 'cjk-report.json'), JSON.stringify(report, null, 2) + '\n');
  try { if (page && !page.isClosed()) await page.close(); } finally { await browser.close(); }
}
