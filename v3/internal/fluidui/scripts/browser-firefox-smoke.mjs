// Actual Firefox 159+ through its WebDriver BiDi endpoint; no patched browser build.
// Start an isolated Firefox profile with --remote-debugging-port 9226 first.
import assert from 'node:assert/strict';
import { mkdir, writeFile } from 'node:fs/promises';
const output = new URL('../artifacts/firefox-checks/', import.meta.url);
await mkdir(output, { recursive: true });
const socket = new WebSocket(process.env.FIREFOX_BIDI_URL || 'ws://127.0.0.1:9226/session');
await new Promise((resolve, reject) => { socket.onopen = resolve; socket.onerror = reject; });
let sequence = 0;
const pending = new Map();
socket.onmessage = event => {
  const message = JSON.parse(event.data), request = pending.get(message.id);
  if (!request) return;
  pending.delete(message.id); clearTimeout(request.timer);
  if (message.type === 'error') request.reject(new Error(`${message.error}: ${message.message}`));
  else request.resolve(message.result);
};
function call(method, params = {}) {
  return new Promise((resolve, reject) => {
    const id = ++sequence;
    const timer = setTimeout(() => { pending.delete(id); reject(new Error(`Timed out: ${method}`)); }, 90000);
    pending.set(id, { resolve, reject, timer });
    socket.send(JSON.stringify({ id, method, params }));
  });
}
const report = { cases: [], limitations: ['No operating-system IME candidate-window automation', 'Firefox BiDi cannot override reduced motion; natural animation settling is used', 'No clipboard permission bypass; clipboard is covered separately by Chromium'] };
let context, session;
async function evaluate(expression) {
  const response = await call('script.evaluate', { expression: `JSON.stringify(${expression})`, target: { context }, awaitPromise: true });
  if (response.type !== 'success') throw new Error(JSON.stringify(response.exceptionDetails));
  return response.result.type === 'undefined' ? undefined : JSON.parse(response.result.value);
}
async function wait(expression) {
  const deadline = Date.now() + 60000;
  while (Date.now() < deadline) {
    if (await evaluate(expression)) return;
    await new Promise(resolve => setTimeout(resolve, 50));
  }
  throw new Error(`Condition timed out: ${expression}`);
}
const state = () => evaluate('JSON.parse(fluiduiInspect())');
const textIs = text => wait(`JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').text===${JSON.stringify(text)}`);
async function click(id) {
  const b = (await state()).widgets.find(w => w.id === id).bounds;
  await call('input.performActions', { context, actions: [{ type: 'pointer', id: 'mouse', parameters: { pointerType: 'mouse' }, actions: [
    { type: 'pointerMove', x: Math.round(b.X+b.W/2), y: Math.round(b.Y+b.H/2), origin: 'viewport' },
    { type: 'pointerDown', button: 0 }, { type: 'pointerUp', button: 0 },
  ] }] });
}
async function keys(text, modifier) {
  const actions = [];
  if (modifier) actions.push({ type: 'keyDown', value: modifier });
  for (const value of text) actions.push({ type: 'keyDown', value }, { type: 'keyUp', value });
  if (modifier) actions.push({ type: 'keyUp', value: modifier });
  await call('input.performActions', { context, actions: [{ type: 'key', id: 'keyboard', actions }] });
}
async function screenshot(name) {
  const result = await call('browsingContext.captureScreenshot', { context });
  const bytes = Buffer.from(result.data, 'base64');
  await writeFile(new URL(`${name}.png`, output), bytes);
  return bytes;
}
try {
  session = await call('session.new', { capabilities: {} });
  report.capabilities = session.capabilities;
  assert.ok(Number.parseInt(session.capabilities.browserVersion, 10) >= 159, 'Firefox 159+ is required for colour-scheme emulation');
  ({ context } = await call('browsingContext.create', { type: 'tab' }));
  const modifier = session.capabilities.platformName === 'mac' ? '\uE03D' : '\uE009';
  for (const scheme of ['light', 'dark']) {
    const result = { scheme, passed: false }; report.cases.push(result);
    await call('browsingContext.setViewport', { context, viewport: { width: 1280, height: 800 }, devicePixelRatio: 1 });
    await call('emulation.setMediaFeaturesOverride', { contexts: [context], features: { 'prefers-color-scheme': scheme } });
    await call('browsingContext.navigate', { context, url: `${process.env.FLUIDUI_WEB_URL || 'http://127.0.0.1:8842/'}?section=shared-controls&test=1`, wait: 'complete' });
    await wait("document.documentElement.dataset.fluiduiReady==='true'");
    await wait(`JSON.parse(fluiduiInspect()).dark===${scheme==='dark'}`);
    await click('shared-name');
    await wait("JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').focused");
    await keys('a', modifier);
    await wait("JSON.parse(fluiduiInspect()).selection[0]===0 && JSON.parse(fluiduiInspect()).selection[1]===16");
    await keys('Firefox café');
    await textIs('Firefox café');
    await keys('z', modifier); await textIs('Firefox caf');
    await keys('é'); await textIs('Firefox café');
    const originalInput = (await state()).widgets.find(w => w.id === 'shared-name');
    const originalParent = (await state()).widgets.find(w => w.id === 'shared-controls-group').parent;
    result.originalInput = originalInput;
    result.originalGroupParent = originalParent;
    await click('shared-combine');
    await wait(`(()=>{
      const widgets=JSON.parse(fluiduiInspect()).widgets;
      const group=widgets.find(w=>w.id==='shared-controls-group');
      const input=widgets.find(w=>w.id==='shared-name');
      const destination=widgets.find(w=>w.id==='shared-destination');
      const b=input.bounds,d=destination.bounds;
      return group.parent===destination.id && input.parent===group.id
        && b.X>=d.X && b.Y>=d.Y && b.X+b.W<=d.X+d.W && b.Y+b.H<=d.Y+d.H;
    })()`);
    await textIs('Firefox café');
    await click('shared-split');
    await wait(`(()=>{
      const widgets=JSON.parse(fluiduiInspect()).widgets;
      const group=widgets.find(w=>w.id==='shared-controls-group');
      const input=widgets.find(w=>w.id==='shared-name');
      const before=${JSON.stringify(originalInput)};
      return group.parent===${JSON.stringify(originalParent)} && input.parent===before.parent
        && input.kind===before.kind
        && ['X','Y','W','H'].every(key=>Math.abs(input.bounds[key]-before.bounds[key])<1);
    })()`);
    await textIs('Firefox café');
    result.restoredInput = (await state()).widgets.find(w => w.id === 'shared-name');
    await call('input.performActions', { context, actions: [{ type: 'pointer', id: 'mouse', actions: [{ type: 'pointerMove', x: 1270, y: 790 }] }] });
    await new Promise(resolve => setTimeout(resolve, 700));
    const before = await screenshot(`${scheme}-before`);
    await evaluate(`(()=>{window.auditIdentity={};window.auditOriginal=window.auditIdentity;const gl=document.querySelector('canvas').getContext('webgl2');window.auditLoss=gl.getExtension('WEBGL_lose_context');window.auditLost=0;document.querySelector('canvas').addEventListener('webglcontextlost',()=>window.auditLost++);return !!window.auditLoss})()`);
    for (let cycle=1; cycle<=2; cycle++) {
      await evaluate('auditLoss.loseContext()'); await wait(`auditLost===${cycle}`);
      await new Promise(resolve => setTimeout(resolve, 100));
      await evaluate('auditLoss.restoreContext()'); await wait(`JSON.parse(fluiduiInspect()).graphicsGeneration===${cycle}`);
      await textIs('Firefox café'); assert.equal(await evaluate('auditIdentity===auditOriginal'), true);
      await new Promise(resolve => setTimeout(resolve, 500));
      assert.equal((await screenshot(`${scheme}-restored-${cycle}`)).equals(before), true, 'restored pixels changed');
    }
    await call('browsingContext.setViewport', { context, viewport: { width: 1000, height: 760 } });
    await textIs('Firefox café');
    result.passed = true; result.exactRecoveryCycles = 2;
    console.log(`PASS Firefox ${scheme}: Unicode typing, undo, shared morph, resize retention, exact context recovery`);
  }
} catch (error) {
  report.error = String(error);
  if (context) await screenshot('failure').catch(() => {});
  throw error;
} finally {
  await writeFile(new URL('report.json', output), `${JSON.stringify(report, null, 2)}\n`);
  if (session) await call('session.end').catch(() => {});
  socket.close();
}
