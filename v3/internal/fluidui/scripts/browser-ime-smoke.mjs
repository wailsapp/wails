// Launched by browser-ime-smoke.py inside its private X11/IBus session.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { writeFile } from 'node:fs/promises';
const { chromium } = await import(process.env.PLAYWRIGHT_MODULE || new URL('../reference/node_modules/playwright/index.mjs', import.meta.url).href);
const output = process.env.FLUIDUI_IME_OUTPUT;
assert.ok(output, 'use browser-ime-smoke.py to isolate input and settings');
const command = (name, args) => execFileSync(name, args, { encoding: 'utf8', timeout: 15000 });
const browser = await chromium.launch({
  executablePath: process.env.CHROME_BIN || undefined, headless: false,
  args: ['--ozone-platform=x11', '--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--window-position=0,0'],
});
const report = { browser: browser.version(), engine: 'libpinyin', softwareWebGL: true, cases: [] };
try {
  for (const colorScheme of ['light', 'dark']) {
    const context = await browser.newContext({ viewport: { width: 1100, height: 780 }, colorScheme });
    const page = await context.newPage();
    const errors = [];
    page.on('pageerror', error => errors.push(error.message));
    try {
      await page.goto(`${process.env.FLUIDUI_WEB_URL || 'http://127.0.0.1:8840/'}?section=shared-controls&test=1`);
      await page.waitForFunction(() => document.documentElement.dataset.fluiduiReady === 'true', null, { timeout: 60000 });
      const read = () => page.evaluate(() => ({
        widget: JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name'),
        input: { value: document.getElementById('ebitengine-textinput').value, rect: document.getElementById('ebitengine-textinput').getBoundingClientRect().toJSON() },
        window: { screenX, screenY, innerWidth, innerHeight, outerWidth, outerHeight },
      }));
      const original = await page.evaluate(() => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name'));
      const windows = command('xdotool', ['search', '--onlyvisible', '--name', 'FluidUI.*Borealis']).trim().split('\n');
      command('xdotool', ['windowfocus', '--sync', windows.at(-1)]);
      await page.mouse.click(original.bounds.X + 20, original.bounds.Y + original.bounds.H / 2);
      await page.waitForFunction(() => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name').focused);
      command('xdotool', ['key', 'ctrl+a']);
      await page.waitForFunction(length => {
        const { selection } = JSON.parse(fluiduiInspect());
        return selection[0] === 0 && selection[1] === length;
      }, Array.from(original.text).length);
      command('ibus', ['engine', 'libpinyin']);
      assert.equal(command('ibus', ['engine']).trim(), 'libpinyin');
      // Real X11 keyboard events enter the OS IME; no CDP composition injection.
      command('xdotool', ['type', '--delay', '100', 'nihao']);
      await page.waitForFunction(() => document.getElementById('ebitengine-textinput').value === '你好');
      await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
      const composing = await read();
      assert.equal(composing.widget.text, original.text, 'preedit changed the committed value');
      const anchor = composing.input.rect;
      assert.ok(anchor.x >= original.bounds.X && anchor.x <= original.bounds.X + original.bounds.W &&
        anchor.y >= original.bounds.Y && anchor.y <= original.bounds.Y + original.bounds.H, 'caret anchor is outside the focused control');
      const contentTop = composing.window.screenY + composing.window.outerHeight - composing.window.innerHeight;
      const aligned = popup => popup && Math.abs(popup.X - anchor.x - composing.window.screenX) < 24 &&
        Math.abs(popup.Y - anchor.bottom - contentTop) < 24;
      let popup;
      const popupStart = Date.now();
      // The native IBus panel updates asynchronously after the browser's layout.
      // Wait for its geometry acknowledgement; never replay typing or selection.
      while (Date.now() - popupStart < 2000) {
        let popups = [];
        try {
          const popupIDs = command('xdotool', ['search', '--onlyvisible', '--class', 'Ibus-ui-gtk3']).trim().split('\n').filter(Boolean);
          popups = popupIDs.map(id => Object.fromEntries(command('xdotool', ['getwindowgeometry', '--shell', id]).trim().split('\n').map(line => {
            const [key, value] = line.split('='); return [key, Number(value)];
          })));
        } catch (error) {
          // Exit 1 means no matching window, or a window closed mid-query.
          // Missing tools, timeouts and other failures remain immediate errors.
          if (error.status !== 1) throw error;
        }
        popup = popups.find(p => p.WIDTH > 100 && p.HEIGHT > 20);
        if (aligned(popup)) break;
        await page.waitForTimeout(40);
      }
      assert.ok(aligned(popup), `candidate popup detached from caret: ${JSON.stringify({ anchor, popup, contentTop })}`);
      const popupAckMS = Date.now() - popupStart;
      command('import', ['-window', 'root', `${output}/${colorScheme}-candidate.png`]);
      command('xdotool', ['key', 'space']);
      await page.waitForFunction(() => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name').text === '你好');
      await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
      const committed = await read();
      assert.ok(Math.abs(anchor.x - committed.input.rect.x) <= 1 && Math.abs(anchor.y - committed.input.rect.y) <= 1, 'candidate anchor only moved after commit');
      await page.screenshot({ path: `${output}/${colorScheme}-committed.png` });
      command('xdotool', ['key', 'ctrl+z']);
      await page.waitForFunction(text => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name').text === text, original.text);
      assert.deepEqual(errors, []);
      report.cases.push({ colorScheme, passed: true, composing, committed, popup, popupAckMS, undo: true });
    } catch (error) {
      report.cases.push({ colorScheme, passed: false, error: String(error) });
      command('import', ['-window', 'root', `${output}/${colorScheme}-failure.png`]);
      throw error;
    } finally {
      await context.close();
    }
  }
} finally {
  await writeFile(`${output}/report.json`, `${JSON.stringify(report, null, 2)}\n`);
  await browser.close();
}
