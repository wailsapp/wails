// Regression for the coarse-pointer input path; real OS keyboard acceptance is separate.
import assert from 'node:assert/strict';
import { mkdir, writeFile } from 'node:fs/promises';
const { chromium } = await import(process.env.PLAYWRIGHT_MODULE || new URL('../reference/node_modules/playwright/index.mjs', import.meta.url).href);
const output = new URL('../artifacts/browser-mobile-input/', import.meta.url);
await mkdir(output, { recursive: true });
const browser = await chromium.launch({
  executablePath: process.env.CHROME_BIN || undefined, headless: true,
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader'],
});
const report = { browser: browser.version(), emulatedTouch: true, softwareWebGL: true, cases: [] };
try {
  for (const colorScheme of ['light', 'dark']) {
    const context = await browser.newContext({ viewport: { width: 680, height: 900 }, hasTouch: true, isMobile: true, colorScheme });
    try {
      const page = await context.newPage();
      const errors = [];
      page.on('pageerror', error => errors.push(error.message));
      await page.goto(`${process.env.FLUIDUI_WEB_URL || 'http://127.0.0.1:8840/'}?section=shared-controls&test=1`);
      await page.waitForFunction(() => document.documentElement.dataset.fluiduiReady === 'true', null, { timeout: 60000 });
      assert.equal(await page.evaluate(() => matchMedia('(pointer: coarse)').matches), true);
      const input = await context.newCDPSession(page);
      const tap = async (x, y) => {
        await input.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [{ x, y }] });
        await input.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
      };
      const widget = () => page.evaluate(() => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name'));
      const waitText = text => page.waitForFunction(text => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name').text === text, text, { timeout: 5000 });
      const original = await widget();
      const focus = async () => {
        const { bounds } = await widget();
        await tap(bounds.X + 20, bounds.Y + bounds.H / 2);
        await page.waitForFunction(() => document.activeElement.id === 'ebitengine-textinput');
      };
      await focus();
      await page.keyboard.press('Control+a');
      await page.waitForFunction(length => JSON.parse(fluiduiInspect()).selection.join(',') === `0,${length}`, original.text.length);
      await page.keyboard.insertText('Mobile café');
      await waitText('Mobile café');
      await tap(250, 120);
      await page.waitForFunction(() => !JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name').focused);
      assert.equal((await widget()).text, 'Mobile café', 'ordinary mobile typing was lost on blur');
      await focus();
      await page.keyboard.press('End');
      await page.locator('#ebitengine-textinput').evaluate(input => {
        input.setRangeText('Mobile corrected', 0, input.value.length, 'end');
        input.dispatchEvent(new InputEvent('input', { inputType: 'insertReplacementText', data: 'Mobile corrected', bubbles: true }));
      });
      await waitText('Mobile corrected');
      await page.keyboard.press('Control+z');
      await waitText('Mobile café');
      await input.send('Input.imeSetComposition', { text: '日本語', selectionStart: 3, selectionEnd: 3 });
      await page.waitForFunction(() => document.getElementById('ebitengine-textinput').value.includes('日本語'));
      assert.equal((await widget()).text, 'Mobile café', 'true composition committed prematurely');
      await input.send('Input.insertText', { text: '日本語' });
      await waitText('Mobile café日本語');
      await page.keyboard.press('Control+z');
      await waitText('Mobile café');
      await input.detach();
      assert.deepEqual(errors, []);
      report.cases.push({ colorScheme, passed: true });
    } catch (error) {
      report.cases.push({ colorScheme, passed: false, error: String(error) });
      throw error;
    } finally {
      await context.close();
    }
  }
} finally {
  await writeFile(new URL('report.json', output), `${JSON.stringify(report, null, 2)}\n`);
  await browser.close();
}
