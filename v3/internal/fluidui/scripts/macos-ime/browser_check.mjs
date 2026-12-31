// Observe an already focused owned browser page inside with_source.py.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { writeFile } from 'node:fs/promises';
const { chromium } = await import(process.env.PLAYWRIGHT_MODULE || new URL('../../reference/node_modules/playwright/index.mjs', import.meta.url).href);
const pid = process.env.FLUIDUI_IME_PID;
const keys = process.env.FLUIDUI_IME_KEYS;
const output = process.env.FLUIDUI_IME_OUTPUT;
assert.ok(pid && keys && output, 'owned browser PID, physical-key helper and output path required');
const browser = await chromium.connectOverCDP(process.env.FLUIDUI_IME_CDP || 'http://127.0.0.1:9227');
const page = browser.contexts()[0].pages().find(page => page.url().includes('section=shared-controls'));
assert.ok(page, 'owned shared-controls page missing');
const cdp = await page.context().newCDPSession(page);
const evaluate = async expression => {
  const result = await cdp.send('Runtime.evaluate', { expression, returnByValue: true, userGesture: false });
  if (result.exceptionDetails) throw Error(JSON.stringify(result.exceptionDetails));
  return result.result.value;
};
const read = () => evaluate(`({
  widget: JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name'),
  selection: JSON.parse(fluiduiInspect()).selection,
  input: {value: document.getElementById('ebitengine-textinput').value,
    rect: document.getElementById('ebitengine-textinput').getBoundingClientRect().toJSON()},
  trace: window.fluiduiIMETrace, composing: window.fluiduiIMEComposing
})`);
const report = { browser: browser.version(), input: 'physical CGEvent keycodes through macOS IME', states: {} };
const wait = async (name, predicate) => {
  const start = Date.now();
  while (Date.now() - start < 5000) {
    const state = await read();
    if (predicate(state)) { report.states[name] = state; return state; }
    await new Promise(resolve => setTimeout(resolve, 40));
  }
  throw Error(`${name} timeout: ${JSON.stringify(await read())}`);
};
const key = action => execFileSync(keys, [pid, action], { timeout: 10000 });
try {
  await evaluate(`window.fluiduiIMETrace = []; window.fluiduiIMEComposing = false;
    window.fluiduiIMEObserver = event => {
      fluiduiIMETrace.push({type:event.type, data:event.data, trusted:event.isTrusted});
      if(event.type === 'compositionstart') window.fluiduiIMEComposing = true;
      if(event.type === 'compositionend') window.fluiduiIMEComposing = false;
    };
    for (const type of ['compositionstart','compositionupdate','compositionend'])
      document.addEventListener(type, fluiduiIMEObserver, true);`);
  const original = await read();
  assert.equal(original.widget.focused, true);
  key('select-all');
  await wait('selected', state => state.selection[0] === 0 && state.selection[1] === Array.from(original.widget.text).length);
  key('nihao');
  const preedit = await wait('preedit', state => state.composing && state.trace.some(event => event.type === 'compositionupdate' && event.trusted));
  assert.equal(preedit.widget.text, original.widget.text, 'preedit mutated committed value');
  await page.screenshot({ path: `${output}-preedit.png` });
  key('escape');
  await wait('cancelled', state => !state.composing && state.widget.text === original.widget.text);
  key('select-all');
  await wait('selectedAgain', state => state.selection[0] === 0 && state.selection[1] === Array.from(original.widget.text).length);
  key('nihao');
  await wait('preeditAgain', state => state.composing);
  key('space');
  await wait('committed', state => !state.composing && state.widget.text === '你好');
  await page.screenshot({ path: `${output}-committed.png` });
  key('undo');
  await wait('undo', state => state.widget.text === original.widget.text);
  report.passed = true;
} finally {
  await writeFile(`${output}.json`, `${JSON.stringify(report, null, 2)}\n`);
  await evaluate(`for (const type of ['compositionstart','compositionupdate','compositionend'])
    document.removeEventListener(type, window.fluiduiIMEObserver, true);`);
  await cdp.detach();
  await browser.close();
}
