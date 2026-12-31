// Actual installed Safari via safaridriver. Requires Allow Remote Automation.
import assert from 'node:assert/strict';
import { mkdir, writeFile } from 'node:fs/promises';
const driver = process.env.SAFARI_DRIVER_URL || 'http://127.0.0.1:4444';
const theme = process.env.FLUIDUI_THEME;
assert.ok(!theme || theme === 'light' || theme === 'dark', 'FLUIDUI_THEME must be light or dark');
const output = new URL(`../artifacts/safari-checks/${theme || 'system'}/`, import.meta.url);
await mkdir(output, { recursive: true });
let session;
const report = { browser: 'Safari', passed: false, limitations: ['No operating-system IME candidate-window automation', 'No automated clipboard permission approval'] };
async function request(method, path, body) {
  const response = await fetch(`${driver}${session ? `/session/${session}` : ''}${path}`, {
    method, headers: { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body), signal: AbortSignal.timeout(90000),
  });
  const result = (await response.json()).value;
  if (!response.ok || result?.error) throw new Error(JSON.stringify(result));
  return result;
}
const evaluate = expression => request('POST', '/execute/sync', { script: `return (${expression})`, args: [] });
const state = () => evaluate('JSON.parse(fluiduiInspect())');
async function wait(expression) {
  const deadline = Date.now() + 60000;
  while (Date.now() < deadline) {
    if (await evaluate(expression)) return;
    await new Promise(resolve => setTimeout(resolve, 50));
  }
  throw new Error(`Condition timed out: ${expression}`);
}
const textIs = text => wait(`JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').text===${JSON.stringify(text)}`);
async function click(id) {
  const b = (await state()).widgets.find(w => w.id === id).bounds;
  await request('POST', '/actions', { actions: [{ type: 'pointer', id: 'mouse', parameters: { pointerType: 'mouse' }, actions: [
    { type: 'pointerMove', x: Math.round(b.X+b.W/2), y: Math.round(b.Y+b.H/2), origin: 'viewport' },
    { type: 'pointerDown', button: 0 }, { type: 'pointerUp', button: 0 },
  ] }] });
}
async function keys(text, modifier) {
  const actions = [];
  if (modifier) actions.push({ type: 'keyDown', value: modifier });
  for (const value of text) actions.push({ type: 'keyDown', value }, { type: 'keyUp', value });
  if (modifier) actions.push({ type: 'keyUp', value: modifier });
  await request('POST', '/actions', { actions: [{ type: 'key', id: 'keyboard', actions }] });
}
async function screenshot(name) {
  const bytes = Buffer.from(await request('GET', '/screenshot'), 'base64');
  await writeFile(new URL(`${name}.png`, output), bytes);
  return bytes;
}
try {
  const created = await request('POST', '/session', { capabilities: { alwaysMatch: { browserName: 'safari' } } });
  session = created.sessionId; report.capabilities = created.capabilities;
  await request('POST', '/window/rect', { width: 1280, height: 900 });
  await request('POST', '/url', { url: `${process.env.FLUIDUI_WEB_URL || 'http://127.0.0.1:8842/'}?section=shared-controls&test=1${theme ? `&theme=${theme}` : ''}` });
  await wait("document.documentElement.dataset.fluiduiReady==='true'");
  report.dark = (await state()).dark;
  if (theme) assert.equal(report.dark, theme === 'dark');
  await click('shared-name');
  await wait("JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').focused");
  await keys('a', '\uE03D');
  await wait("JSON.parse(fluiduiInspect()).selection[0]===0 && JSON.parse(fluiduiInspect()).selection[1]===16");
  await keys('Safari café'); await textIs('Safari café');
  await keys('z', '\uE03D'); await textIs('Safari caf');
  await keys('é'); await textIs('Safari café');
  await click('shared-combine');
  await wait("JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-controls-group').parent==='shared-destination'");
  await textIs('Safari café');
  await click('shared-split');
  await wait("JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').bounds.X<250");
  await new Promise(resolve => setTimeout(resolve, 800));
  await screenshot('before');
  await evaluate(`(()=>{window.auditIdentity={};window.auditOriginal=window.auditIdentity;window.auditLost=0;const canvas=document.querySelector('canvas');window.auditLoss=canvas.getContext('webgl2').getExtension('WEBGL_lose_context');canvas.addEventListener('webglcontextlost',()=>window.auditLost++);return !!window.auditLoss})()`);
  for (let cycle=1; cycle<=2; cycle++) {
    await evaluate('auditLoss.loseContext()'); await wait(`auditLost===${cycle}`);
    await new Promise(resolve => setTimeout(resolve, 100));
    await evaluate('auditLoss.restoreContext()'); await wait(`JSON.parse(fluiduiInspect()).graphicsGeneration===${cycle}`);
    await textIs('Safari café'); assert.equal(await evaluate('auditIdentity===auditOriginal'), true);
    await new Promise(resolve => setTimeout(resolve, 500));
    await screenshot(`restored-${cycle}`);
  }
  await request('POST', '/window/rect', { width: 1000, height: 800 });
  await textIs('Safari café');
  report.passed = true; report.recoveryCycles = 2;
  console.log('PASS actual Safari: Unicode typing, undo, shared morph, resize retention, context recovery');
} catch (error) {
  report.error = String(error);
  if (session) await screenshot('failure').catch(() => {});
  throw error;
} finally {
  await writeFile(new URL('report.json', output), `${JSON.stringify(report, null, 2)}\n`);
  if (session) await request('DELETE', '').catch(() => {});
}
