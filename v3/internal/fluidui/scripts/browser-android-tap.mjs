// Run against an owned Android Chrome test device; see docs/browser-fast-touch.md.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdir, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { timedCommand, waitForAndroidKeyboard } from './android-ime-observer.mjs';
const { chromium } = await import(process.env.PLAYWRIGHT_MODULE || new URL('../reference/node_modules/playwright/index.mjs', import.meta.url).href);
const serial = process.env.ANDROID_SERIAL || 'emulator-5580';
const output = resolve(process.env.FLUIDUI_TAP_OUTPUT || 'artifacts/browser-android-tap');
const target = process.env.FLUIDUI_WEB_URL || 'http://127.0.0.1:8852/';
const adb = (...args) => execFileSync('adb', ['-s', serial, ...args], { encoding: 'utf8', timeout: 20000 });
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));
const postFailureMS = Number(process.env.FLUIDUI_IME_POST_FAILURE_MS || 0);
assert.ok(Number.isInteger(postFailureMS) && postFailureMS >= 0 && postFailureMS <= 10000,
  'FLUIDUI_IME_POST_FAILURE_MS must be an integer in 0..10000');
// AOSP InputMethodService.IME_VISIBLE means perceptibly visible;
// mInputShown acknowledges the request and can precede the window.
const waitKeyboard = (expected, timeoutMS = 5000) => waitForAndroidKeyboard(expected, {
  probe: () => timedCommand(() => adb('shell', 'dumpsys', 'input_method')),
  sleep, timeoutMS,
});
await mkdir(output, { recursive: true });
const browser = await chromium.connectOverCDP(process.env.ANDROID_CDP_URL || 'http://127.0.0.1:9226');
let page;
try {
  page = await browser.contexts()[0].newPage();
  await page.bringToFront();
  const cdp = await page.context().newCDPSession(page);
  await cdp.send('Page.enable');
  await cdp.send('Runtime.enable');
  // Playwright's evaluate enables debugger user gestures. Raw observations must
  // not grant activation to the application we are testing.
  const evaluate = async expression => {
    const result = await cdp.send('Runtime.evaluate', { expression, returnByValue: true, userGesture: false });
    if (result.exceptionDetails) throw Error(JSON.stringify(result.exceptionDetails));
    return result.result.value;
  };
  const captureKeyboardFailure = async (name, entry) => {
    entry.failureCapture = { started: new Date().toISOString(), commands: {} };
    const screenshot = timedCommand(() => execFileSync('adb',
      ['-s', serial, 'exec-out', 'screencap', '-p'], {timeout:20000}));
    await writeFile(resolve(output, `${name}.png`), screenshot.value);
    entry.failureCapture.commands.screenshot = screenshot.command;
    entry.failureCapture.screenshotAt = new Date().toISOString();
    for (const [suffix, args] of [['input-method', ['input_method']],
      ['windows', ['window', 'windows']], ['displays', ['window', 'displays']]]) {
      const capture = timedCommand(() => adb('shell', 'dumpsys', ...args));
      await writeFile(resolve(output, `${name}-${suffix}.txt`), capture.value);
      entry.failureCapture.commands[suffix] = capture.command;
    }
    entry.failureCapture.dom = await evaluate("({active:document.activeElement?.id,visibility:document.visibilityState,height:innerHeight,viewport:{height:visualViewport.height,top:visualViewport.offsetTop},focused:JSON.parse(fluiduiInspect()).widgets.filter(w=>w.focused).map(w=>w.id)})");
    entry.failureCapture.finished = new Date().toISOString();
  };
  const observeAfterFailure = async (entry, expected) => {
    if (!postFailureMS) return;
    // Attribution only: never replace keyboard/keyboardHidden or their original
    // assertions when the keyboard appears/disappears after the failed trial.
    try { entry.postFailureObservation = await waitKeyboard(expected, postFailureMS); }
    catch (error) { entry.postFailureObservation = { error: String(error), command: error.commandTiming }; }
  };
  const installed = await cdp.send('Page.addScriptToEvaluateOnNewDocument', { source: `
  window.tapTrace = [];
  for (const type of ['touchstart', 'touchend']) {
    window.addEventListener(type, event => {
      const touch = event.changedTouches[0];
      tapTrace.push({type, time: performance.now(), trusted: event.isTrusted,
        userActive: navigator.userActivation.isActive, x: touch.clientX, y: touch.clientY});
    }, true);
  }` });
  const report = { serial, target, browser: browser.version(), nativeAdbTap: true,
    observationUserGesture: false, acceptanceTimeoutMS: 5000, postFailureMS, trials: [] };
  try {
    for (const theme of ['light', 'dark']) {
      for (let trial = 0; trial < 6; trial++) {
        const url = new URL(target);
        url.search = new URLSearchParams({ section: 'shared-controls', test: '1', theme, trial: String(trial) }).toString();
        await cdp.send('Page.navigate', { url: url.href });
        let ready = false;
        for (let wait = 0; wait < 120; wait++) {
          if (await evaluate("document.documentElement?.dataset.fluiduiReady === 'true'")) { ready = true; break; }
          await sleep(500);
        }
        assert.ok(ready, 'page readiness timed out');
        const hidden = await waitKeyboard(false);
        if (!hidden.matched) {
          const entry = { theme, trial, keyboardHidden: hidden };
          report.trials.push(entry);
          await captureKeyboardFailure(`keyboard-still-visible-${theme}-${trial}`, entry);
          await observeAfterFailure(entry, false);
        }
        assert.equal(hidden.matched, true, 'prior keyboard did not hide before the trial');
        adb('shell', 'uiautomator', 'dump', '/sdcard/fluidui-fast-tap.xml');
        const xml = adb('shell', 'cat', '/sdcard/fluidui-fast-tap.xml');
        const before = await evaluate("({height:innerHeight, dpr:devicePixelRatio, visibility:document.visibilityState, userActive:navigator.userActivation.isActive, dark:JSON.parse(fluiduiInspect()).dark, widget:JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name')})");
        assert.equal(before.visibility, 'visible', 'owned test tab is not foreground');
        assert.equal(before.dark, theme === 'dark');
        assert.equal(before.userActive, false, 'trial inherited transient activation');
        const holder = xml.match(/<node[^>]*resource-id="com.android.chrome:id\/compositor_view_holder"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"/);
        assert.ok(holder, 'Chrome compositor bounds missing');
        const left = Number(holder[1]), bottom = Number(holder[4]);
        const top = bottom - before.height * before.dpr;
        const bounds = before.widget.bounds;
        const point = { x: bounds.X + 20, y: bounds.Y + bounds.H / 2 };
        const physical = { x: Math.round(left + point.x * before.dpr), y: Math.round(top + point.y * before.dpr) };
        await evaluate('tapTrace.length = 0');
        // Exactly one native tap: no extended contact, focus call or input retry.
        const tap = timedCommand(() => adb('shell', 'input', 'tap', String(physical.x), String(physical.y)));
        const shown = await waitKeyboard(true);
        const keyboard = shown.matched;
        const keyboardSamples = shown.samples;
        const after = await evaluate("({active:document.activeElement?.id, widget:JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name'), trace:tapTrace})");
        const entry = { theme, trial, before, physical, tap: tap.command, after,
          keyboard, keyboardSamples, keyboardObservation: { timeoutMS: shown.timeoutMS,
            returnedWithinDeadline: shown.returnedWithinDeadline }, keyboardHidden: hidden };
        report.trials.push(entry);
        if (!keyboard) {
          await captureKeyboardFailure(`keyboard-missing-${theme}-${trial}`, entry);
          await observeAfterFailure(entry, true);
        }
        const start = after.trace.find(event => event.type === 'touchstart');
        const end = after.trace.find(event => event.type === 'touchend');
        assert.ok(start?.trusted && end?.trusted, 'native trusted touch pair missing');
        assert.ok(Math.abs(start.x - point.x) <= 2 && Math.abs(start.y - point.y) <= 2, 'native tap hit incorrect coordinates');
        assert.equal(after.widget.focused, true, 'FluidUI missed the tap');
        assert.equal(after.active, 'ebitengine-textinput', 'DOM editor did not receive focus');
        assert.equal(keyboard, true, 'actual Android keyboard did not open');
        console.log(JSON.stringify({ theme, trial, contactMS: end.time - start.time, keyboard }));
      }
    }
  } finally {
    await writeFile(resolve(output, 'report.json'), `${JSON.stringify(report, null, 2)}\n`);
    await cdp.send('Page.removeScriptToEvaluateOnNewDocument', { identifier: installed.identifier });
    await cdp.detach();
  }
} finally {
  try { if (page && !page.isClosed()) await page.close(); } finally { await browser.close(); }
}
