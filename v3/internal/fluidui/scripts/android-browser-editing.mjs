// Native Gboard input after the unchanged first-opening assertion has passed.
// Keyboard geometry must be inspected in the exact owned-device screenshot.
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { readFile, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';

export async function verifyAndroidEditing({ adb, read, page, output, report }) {
  const keymapPath = process.env.FLUIDUI_ANDROID_KEYMAP;
  assert.ok(keymapPath, 'FLUIDUI_ANDROID_KEYMAP is required for native keyboard input');
  const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));
  const waitFor = async (expression, message) => {
    const deadline = Date.now() + 10000;
    while (Date.now() < deadline) {
      if (await read(expression)) return;
      await sleep(50);
    }
    throw Error(message);
  };
  const image = await readFile(resolve(output, 'acceptance-screen.png'));
  const imageHash = createHash('sha256').update(image).digest('hex');
  // The caller reviews acceptance-screen.png before creating this map. No
  // guessed fallback points are allowed when the keyboard layout changes.
  let keymap;
  const deadline = Date.now() + 120000;
  while (Date.now() < deadline) {
    try { keymap = JSON.parse(await readFile(keymapPath, 'utf8')); break; }
    catch (error) { if (error.code !== 'ENOENT') throw error; }
    await sleep(200);
  }
  assert.ok(keymap, 'native keyboard geometry was not supplied');
  assert.equal(keymap.screenshotSHA256, imageHash, 'keymap belongs to another screenshot');
  const display = adb('shell', 'wm', 'size').match(/Physical size: (\d+)x(\d+)/);
  assert.ok(display, 'owned display dimensions unavailable');
  const [width, height] = display.slice(1).map(Number);
  for (const name of ['h', 'i', 'Space', 'Delete']) {
    const point = keymap.keys[name];
    assert.ok(Array.isArray(point) && point.length === 2 && point.every(Number.isInteger), `invalid ${name} point`);
    assert.ok(point[0] >= 0 && point[0] < width && point[1] >= 0 && point[1] < height, `outside ${name} point`);
  }
  const result = report.editRecovery = { nativeKeyTaps: [], shortcutInput: 'browser driver', contextCycles: [], keymap };
  const tapKey = name => {
    const [x, y] = keymap.keys[name];
    adb('shell', 'input', 'tap', String(x), String(y));
    result.nativeKeyTaps.push(name);
  };
  const currentText = "JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').text";
  const originalText = await read(currentText);
  await page.keyboard.press('Control+a');
  await waitFor(`JSON.parse(fluiduiInspect()).selection.join(',')==='0,${originalText.length}'`, 'select-all failed');
  for (const [key, expected] of [['h', 'h'], ['i', 'hi'], ['Space', 'hi '], ['Delete', 'hi'], ['h', 'hih']]) {
    tapKey(key);
    await waitFor(`${currentText}===${JSON.stringify(expected)}`, `native ${key} failed`);
  }
  await page.keyboard.press('Control+z');
  await waitFor(`${currentText}==='hi'`, 'undo continued typing failed');
  await page.keyboard.press('Control+z');
  await waitFor(`${currentText}==='hi '`, 'undo native deletion failed');
  result.nativeEditingAndUndo = true;
  await read(`(()=>{
    window.androidRecoveryIdentity={};window.expectedAndroidRecoveryIdentity=androidRecoveryIdentity;
    const canvas=document.querySelector('canvas');
    window.androidLoss=canvas.getContext('webgl2').getExtension('WEBGL_lose_context');
    if(!androidLoss)throw Error('WEBGL_lose_context unavailable');
    window.androidLossCount=0;canvas.addEventListener('webglcontextlost',()=>androidLossCount++);
  })()`);
  const generation = await read('JSON.parse(fluiduiInspect()).graphicsGeneration');
  for (let cycle = 1; cycle <= 3; cycle++) {
    const before = await read('JSON.parse(fluiduiInspect())');
    await read('androidLoss.loseContext()');
    await waitFor(`androidLossCount===${cycle}`, 'context loss was not observed');
    await sleep(100);
    await read('androidLoss.restoreContext()');
    await waitFor(`JSON.parse(fluiduiInspect()).graphicsGeneration===${generation + cycle}`, 'graphics generation did not recover');
    assert.equal(await read('androidRecoveryIdentity===expectedAndroidRecoveryIdentity'), true, 'page reloaded');
    const after = await read('JSON.parse(fluiduiInspect())');
    assert.equal(after.widgets.find(w => w.id === 'shared-name').text, 'hi ');
    assert.equal(after.widgets.find(w => w.id === 'shared-name').focused, true);
    assert.deepEqual(after.selection, before.selection, 'selection changed across recovery');
    result.contextCycles.push({ cycle, generation: generation + cycle, text: 'hi ', focused: true, selection: after.selection });
    await page.screenshot({ path: resolve(output, `recovery-${cycle}.png`) });
  }
  tapKey('h');
  await waitFor(`${currentText}==='hi h'`, 'native input failed after repeated recovery');
  await page.keyboard.press('Tab');
  await waitFor("!JSON.parse(fluiduiInspect()).widgets.find(w=>w.id==='shared-name').focused", 'blur failed');
  assert.equal(await read(currentText), 'hi h', 'blur discarded committed native input');
  result.finalText = 'hi h';
  result.blurRetention = true;
  await writeFile(resolve(output, 'editing-result.json'), JSON.stringify(result, null, 2) + '\n');
}
