// One first keyboard opening on an explicitly owned, freshly booted emulator.
// Boot/reset ordering belongs to the caller; this refuses any prior show entry.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdir, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { timedCommand, waitForAndroidKeyboard, observeKeyboardWithFailureEvidence } from './android-ime-observer.mjs';
import { verifyAndroidEditing } from './android-browser-editing.mjs';

const required = name => { assert.ok(process.env[name], `${name} is required`); return process.env[name]; };
const serial = required('ANDROID_SERIAL'), avd = required('FLUIDUI_ANDROID_AVD');
const bootID = required('FLUIDUI_ANDROID_BOOT_ID'), subject = required('FLUIDUI_COLD_SUBJECT');
assert.ok(subject === 'html' || subject === 'fluidui', 'subject must be html or fluidui');
const theme = process.env.FLUIDUI_COLD_THEME || 'light';
assert.ok(theme === 'light' || theme === 'dark', 'theme must be light or dark');
const editing = process.env.FLUIDUI_ANDROID_EDIT_RECOVERY === '1';
assert.ok(!editing || subject === 'fluidui', 'native editing requires the FluidUI subject');
const target = new URL(required('FLUIDUI_WEB_URL'));
assert.equal(target.hostname, '127.0.0.1', 'cold probe requires an owned loopback server');
const cdpURL = new URL(required('ANDROID_CDP_URL'));
assert.equal(cdpURL.hostname, '127.0.0.1', 'cold probe requires a forwarded loopback CDP endpoint');
const output = resolve(required('FLUIDUI_TAP_OUTPUT'));
const adb = (...args) => execFileSync('adb', ['-s', serial, ...args], { encoding: 'utf8', timeout: 20000 });
assert.equal(adb('shell', 'getprop', 'ro.kernel.qemu').trim(), '1', 'not an emulator');
assert.equal(adb('shell', 'getprop', 'ro.boot.qemu.avd_name').trim(), avd, 'unexpected AVD');
assert.equal(adb('shell', 'cat', '/proc/sys/kernel/random/boot_id').trim(), bootID, 'boot identity changed');
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));
const observe = (expected, timeoutMS = 5000) => waitForAndroidKeyboard(expected, {
  probe: () => timedCommand(() => adb('shell', 'dumpsys', 'input_method')), sleep, timeoutMS,
});
const { chromium } = await import(required('PLAYWRIGHT_MODULE'));
await mkdir(output, { recursive: true });
const report = { subject, theme, target: target.href, avd, bootID, serial, acceptanceTimeoutMS: 5000,
  postFailureTimeoutMS: 5000, nativeTaps: 0, observationUserGesture: false, commands: {} };
const browser = await chromium.connectOverCDP(cdpURL.href);
let page, cdp, installed;
try {
  report.browser = browser.version();
  page = await browser.contexts()[0].newPage();
  await page.bringToFront();
  cdp = await page.context().newCDPSession(page);
  await cdp.send('Page.enable');
  await cdp.send('Runtime.enable');
  const read = async expression => {
    const r = await cdp.send('Runtime.evaluate', { expression, returnByValue: true, userGesture: false });
    assert.ok(!r.exceptionDetails, JSON.stringify(r.exceptionDetails));
    return r.result.value;
  };
  installed = await cdp.send('Page.addScriptToEvaluateOnNewDocument', { source: `
    window.coldImeTrace = [];
    for (const type of ['touchstart', 'touchend']) addEventListener(type, event => {
      const p = event.changedTouches[0];
      coldImeTrace.push({type,time:performance.now(),trusted:event.isTrusted,
        userActive:navigator.userActivation.isActive,x:p.clientX,y:p.clientY});
    },true);` });
  target.searchParams.set('coldIME', bootID);
  if (subject === 'fluidui') {
    target.searchParams.set('section', 'shared-controls');
    target.searchParams.set('theme', theme);
    target.searchParams.set('test', '1');
  }
  await cdp.send('Page.navigate', { url: target.href });
  let ready = false;
  const readyExpression = subject === 'fluidui' ? "document.documentElement?.dataset.fluiduiReady==='true'" : "!!document.querySelector('#field')";
  for (let i = 0; i < 120; i++) {
    if (await read(readyExpression)) { ready = true; break; }
    await sleep(500);
  }
  assert.ok(ready, 'owned page did not become ready');
  const cold = timedCommand(() => adb('shell', 'dumpsys', 'input_method'));
  await writeFile(resolve(output, 'before-input-method.txt'), cold.value);
  report.commands.beforeInputMethod = cold.command;
  assert.doesNotMatch(cold.value, /\bTYPE_SHOW\b|reason=SHOW_/, 'keyboard has already been requested since boot');
  report.noPriorShowRequest = true;
  report.hidden = await observe(false);
  assert.equal(report.hidden.matched, true, 'keyboard was already visible');
  const geometry = subject === 'fluidui'
    ? "JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name')"
    : "(()=>{const b=field.getBoundingClientRect();return {bounds:{X:b.x,Y:b.y,W:b.width,H:b.height},focused:document.activeElement===field}})()";
  report.before = await read(`({height:innerHeight,dpr:devicePixelRatio,visibility:document.visibilityState,
    userActive:navigator.userActivation.isActive,widget:${geometry}})`);
  assert.equal(report.before.visibility, 'visible');
  assert.equal(report.before.userActive, false, 'inherited transient activation');
  assert.equal(report.before.widget.focused, false, 'editor was already focused');
  const xml = timedCommand(() => {
    adb('shell', 'uiautomator', 'dump', '/sdcard/fluidui-cold-ime.xml');
    return adb('shell', 'cat', '/sdcard/fluidui-cold-ime.xml');
  });
  report.commands.geometry = xml.command;
  const holder = xml.value.match(/<node[^>]*resource-id="com.android.chrome:id\/compositor_view_holder"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"/);
  assert.ok(holder, 'owned Chrome compositor frame missing');
  const { height, dpr, widget: { bounds } } = report.before;
  const point = { x: bounds.X + 20, y: bounds.Y + bounds.H / 2 };
  const top = Number(holder[4]) - height * dpr;
  report.physical = { x: Math.round(Number(holder[1]) + point.x * dpr), y: Math.round(top + point.y * dpr) };
  report.preTapUptime = adb('shell', 'cat', '/proc/uptime').trim();
  const tap = timedCommand(() => adb('shell', 'input', 'tap', String(report.physical.x), String(report.physical.y)));
  report.nativeTaps = 1;
  report.commands.tap = tap.command;
  const captureDOM = async () => { report.after = await read(`({active:document.activeElement?.id,visibility:document.visibilityState,
    height:innerHeight,viewport:{height:visualViewport.height,top:visualViewport.offsetTop},
    widget:${geometry},trace:coldImeTrace})`); };
  const capture = async name => {
    const image = timedCommand(() => execFileSync('adb', ['-s', serial, 'exec-out', 'screencap', '-p'], { timeout: 20000 }));
    await writeFile(resolve(output, `${name}.png`), image.value);
    report.commands[name] = image.command;
  };
  const stateCommands = [['input-method', ['input_method']], ['windows', ['window', 'windows']], ['displays', ['window', 'displays']]];
  const captureState = async (suffix, args) => {
    const state = timedCommand(() => adb('shell', 'dumpsys', ...args));
    await writeFile(resolve(output, `after-${suffix}.txt`), state.value);
    report.commands[suffix] = state.command;
  };
  report.acceptance = await observeKeyboardWithFailureEvidence({
    observe: () => observe(true), // unchanged five-second observation
    report,
    captures: [['observation-error-screen', () => capture('observation-error-screen')],
      ...stateCommands.map(([suffix, args]) => [suffix, () => captureState(suffix, args)]),
      ['dom', captureDOM]],
  });
  report.keyboard = report.acceptance.matched;
  await captureDOM();
  // Preserve the immediate native image before any later, heavier state dump.
  await capture('acceptance-screen');
  for (const [suffix, args] of stateCommands) await captureState(suffix, args);
  if (!report.keyboard) {
    // Continue only for attribution. The original result and exit stay failed.
    try { report.postFailureObservation = await observe(true, 5000); }
    catch (error) { report.postFailureObservation = { error: String(error), command: error.commandTiming }; }
    await capture('post-failure-screen');
  }
  const start = report.after.trace.find(e => e.type === 'touchstart');
  const end = report.after.trace.find(e => e.type === 'touchend');
  assert.ok(start?.trusted && end?.trusted, 'trusted native touch pair missing');
  assert.ok(Math.abs(start.x - point.x) <= 2 && Math.abs(start.y - point.y) <= 2, 'tap geometry mismatch');
  assert.equal(report.after.widget.focused, true, 'editor did not receive focus');
  assert.equal(report.after.active, subject === 'fluidui' ? 'ebitengine-textinput' : 'field');
  assert.equal(report.keyboard, true, 'actual Android keyboard did not open in the maintained observation');
  report.legacyAssertionsPassed = true;
  if (editing) {
    await verifyAndroidEditing({ adb, read, page, output, report });
  }
} catch (error) {
  report.error = String(error);
  throw error;
} finally {
  try {
    await writeFile(resolve(output, 'report.json'), `${JSON.stringify(report, null, 2)}\n`);
  } finally {
    try { if (cdp && installed) await cdp.send('Page.removeScriptToEvaluateOnNewDocument', { identifier: installed.identifier }); }
    finally {
      try { if (page && !page.isClosed()) await page.close(); }
      finally { await browser.close(); }
    }
  }
}
