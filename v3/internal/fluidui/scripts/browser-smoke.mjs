// Run after scripts/browser.py --serve; see docs/browser.md.
import assert from 'node:assert/strict';
import { assertRenderedCaret } from './browser-caret-pixels.mjs';
import { mkdir, writeFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
const { chromium } = await import(process.env.PLAYWRIGHT_MODULE || new URL('../reference/node_modules/playwright/index.mjs', import.meta.url).href);
const output = fileURLToPath(new URL('../artifacts/browser-checks/', import.meta.url));
const command = process.platform === 'darwin' ? 'Meta' : 'Control';
await mkdir(output, { recursive: true });
const browser = await chromium.launch({
  executablePath: process.env.CHROME_BIN || undefined,
  headless: true,
  // Explicit software WebGL: this suite makes no hardware performance claim.
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader'],
});
const report = { platform: process.platform, browser: browser.version(), softwareWebGL: true, clipboardFormats: false, cases: [] };
try {
  if (process.env.FLUIDUI_CLIPBOARD_TESTS === '1') {
    const context = await browser.newContext({ permissions: ['clipboard-read', 'clipboard-write'] });
    try {
      const page = await context.newPage();
      page.on('console', message => console.log(message.text()));
      await page.goto(new URL('test.html', process.env.FLUIDUI_WEB_URL || 'http://127.0.0.1:8840/').href);
      await page.waitForFunction(() => document.documentElement.dataset.testExit !== undefined, null, { timeout: 60000 });
      assert.equal(await page.evaluate(() => document.documentElement.dataset.testExit), '0', await page.locator('#status').textContent());
      report.clipboardFormats = true;
    } finally {
      await context.close();
    }
  }
  for (const colorScheme of ['light', 'dark']) {
    const context = await browser.newContext({ viewport: { width: 1280, height: 800 }, colorScheme, permissions: ['clipboard-read', 'clipboard-write'] });
    const page = await context.newPage();
    const errors = [];
    page.on('pageerror', e => errors.push(e.message));
    try {
      await page.goto(`${process.env.FLUIDUI_WEB_URL || 'http://127.0.0.1:8840/'}?section=shared-controls&test=1`);
      await page.waitForFunction(() => document.documentElement.dataset.fluiduiReady === 'true', null, { timeout: 60000 });
      const snapshot = () => page.evaluate(() => JSON.parse(fluiduiInspect()));
      const widget = async id => (await snapshot()).widgets.find(w => w.id === id);
      const waitText = text => page.waitForFunction(text => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name').text === text, text);
      const click = async id => {
        const { bounds: b } = await widget(id);
        await page.mouse.click(b.X + b.W / 2, b.Y + b.H / 2);
      };
      await page.waitForFunction(dark => JSON.parse(fluiduiInspect()).dark === dark, colorScheme === 'dark');
      await click('shared-name');
      await page.waitForFunction(() => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name').focused);
      await page.keyboard.press(`${command}+a`);
      await page.waitForFunction(() => {
        const { selection } = JSON.parse(fluiduiInspect());
        return selection[0] === 0 && selection[1] === 'FluidUI workspace'.length;
      });
      await page.keyboard.type('Browser edit');
      await waitText('Browser edit');
      await page.evaluate(() => navigator.clipboard.writeText(' · café'));
      await page.keyboard.press(`${command}+v`);
      await waitText('Browser edit · café');
      await page.keyboard.press(`${command}+a`);
      await page.keyboard.press(`${command}+c`);
      await page.waitForFunction(async () => await navigator.clipboard.readText() === 'Browser edit · café');
      // Exercise Chromium's composition path, not direct widget mutation.
      // This does not automate the operating system's IME candidate window.
      const input = await context.newCDPSession(page);
      await input.send('Input.imeSetComposition', { text: '日本語', selectionStart: 3, selectionEnd: 3 });
      await page.waitForFunction(() => document.getElementById('ebitengine-textinput').value.includes('日本語'));
      assert.equal((await widget('shared-name')).text, 'Browser edit · café');
      // Candidate windows use this DOM caret anchor, including during preedit.
      await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
      const preeditAnchor = await page.locator('#ebitengine-textinput').boundingBox();
      const fieldBounds = (await widget('shared-name')).bounds;
      assert.ok(preeditAnchor.x >= fieldBounds.X && preeditAnchor.x <= fieldBounds.X + fieldBounds.W && preeditAnchor.y >= fieldBounds.Y && preeditAnchor.y <= fieldBounds.Y + fieldBounds.H, 'IME caret anchor is outside the rendered field');
      // The hidden textarea's default padding/border enlarges its bounding box;
      // compare the requested content geometry to independently captured ink.
      const requestedCaret = await page.locator('#ebitengine-textinput').evaluate(input => ({
        x: parseFloat(input.style.left), y: parseFloat(input.style.top),
        width: parseFloat(input.style.width), height: parseFloat(input.style.height),
      }));
      const preeditCaret = await assertRenderedCaret(page, fieldBounds, requestedCaret, colorScheme === 'dark', `${output}${colorScheme}-preedit-caret.png`);
      await input.send('Input.insertText', { text: '日本語' });
      await waitText('日本語');
      await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
      const committedAnchor = await page.locator('#ebitengine-textinput').boundingBox();
      assert.ok(Math.abs(preeditAnchor.x - committedAnchor.x) <= 1 && Math.abs(preeditAnchor.y - committedAnchor.y) <= 1, 'IME candidate anchor moved only after committing');
      await page.keyboard.press(`${command}+z`);
      await waitText('Browser edit · café');
      await input.detach();
      const before = await widget('shared-name');
      const originalParent = (await widget('shared-controls-group')).parent;
      await click('shared-combine');
      await page.waitForFunction(() => {
        const w = JSON.parse(fluiduiInspect()).widgets;
        const group = w.find(w => w.id === 'shared-controls-group');
        const input = w.find(w => w.id === 'shared-name');
        const destination = w.find(w => w.id === 'shared-destination');
        const b = input.bounds;
        const d = destination.bounds;
        return group.parent === destination.id && input.parent === group.id
          && b.X >= d.X && b.Y >= d.Y
          && b.X + b.W <= d.X + d.W && b.Y + b.H <= d.Y + d.H;
      });
      assert.ok((await widget('shared-name')).bounds.X > before.bounds.X);
      await waitText('Browser edit · café');
      await click('shared-split');
      await page.waitForFunction(({ before, originalParent }) => {
        const w = JSON.parse(fluiduiInspect()).widgets;
        const group = w.find(w => w.id === 'shared-controls-group');
        const input = w.find(w => w.id === before.id);
        return group.parent === originalParent && input.parent === before.parent
          && input.kind === before.kind
          && ['X', 'Y', 'W', 'H'].every(key => Math.abs(input.bounds[key] - before.bounds[key]) < 1);
      }, { before, originalParent });
      await page.screenshot({ path: `${output}${colorScheme}.png` });
      await page.emulateMedia({ colorScheme: colorScheme === 'dark' ? 'light' : 'dark', reducedMotion: 'reduce' });
      await page.waitForFunction(dark => {
        const state = JSON.parse(fluiduiInspect());
        return state.dark === dark && state.reducedMotion;
      }, colorScheme !== 'dark');
      const sectionY = (await widget('shared-controls')).bounds.Y;
      for (const width of [1000, 680, 1280]) {
        await page.setViewportSize({ width, height: 760 });
        await page.waitForFunction(width => {
          const gallery = JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'gallery').bounds;
          return Math.abs(gallery.X + gallery.W - width) < 1;
        }, width);
        assert.ok(Math.abs((await widget('shared-controls')).bounds.Y - sectionY) < 1, 'responsive reflow lost the reading position');
        await waitText('Browser edit · café');
      }
      assert.deepEqual(errors, []);
      report.cases.push({ colorScheme, passed: true, preeditCaret });
      console.log(`PASS ${colorScheme}: typing, clipboard, composition/undo, shared morph, anchored responsive resize, live scheme and reduced motion`);
    } catch (error) {
      report.cases.push({ colorScheme, passed: false, error: String(error) });
      await page.screenshot({ path: `${output}${colorScheme}-failure.png` });
      throw error;
    } finally {
      await context.close();
    }
  }
} finally {
  await writeFile(`${output}report.json`, `${JSON.stringify(report, null, 2)}\n`);
  await browser.close();
}
