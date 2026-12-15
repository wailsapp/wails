// Immediate first-frame input through Chromium, including an overloaded UI thread.
import assert from 'node:assert/strict';
import { mkdir, writeFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
const { chromium } = await import(process.env.PLAYWRIGHT_MODULE || new URL('../reference/node_modules/playwright/index.mjs', import.meta.url).href);
const output = fileURLToPath(new URL('../artifacts/browser-startup-checks/', import.meta.url));
await mkdir(output, { recursive: true });
const browser = await chromium.launch({
  executablePath: process.env.CHROME_BIN || undefined,
  headless: true,
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader'],
});
const report = { platform: process.platform, browser: browser.version(), softwareWebGL: true, cases: [] };
try {
  for (const colorScheme of ['light', 'dark']) {
    for (const rate of [1, 4]) {
      const context = await browser.newContext({ viewport: { width: 1280, height: 800 }, colorScheme });
      const page = await context.newPage();
      const errors = [];
      page.on('pageerror', error => errors.push(error.message));
      const label = `${colorScheme}-${rate}x`;
      try {
        const input = await context.newCDPSession(page);
        await input.send('Emulation.setCPUThrottlingRate', { rate });
        await page.goto(`${process.env.FLUIDUI_WEB_URL || 'http://127.0.0.1:8840/'}?section=shared-controls&test=1`);
        await page.waitForFunction(() => document.documentElement.dataset.fluiduiReady === 'true', null, { timeout: 90000 });
        const bounds = await page.evaluate(() => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name').bounds);
        // Do not wait for a focused-widget snapshot, hidden textarea activation,
        // select-all acknowledgement, or a settling timer between these events.
        await page.mouse.click(bounds.X + bounds.W / 2, bounds.Y + bounds.H / 2);
        await page.keyboard.press(`${process.platform === 'darwin' ? 'Meta' : 'Control'}+a`);
        const text = 'Burst0123456789';
        await page.keyboard.type(text);
        await page.waitForFunction(text => {
          const state = JSON.parse(fluiduiInspect());
          return state.widgets.find(w => w.id === 'shared-name').text === text && state.selection.every(n => n === text.length);
        }, text, { timeout: 15000 });
        assert.deepEqual(errors, []);
        report.cases.push({ colorScheme, rate, passed: true });
        console.log(`PASS ${label}: immediate click, select-all and unpaced typing`);
      } catch (error) {
        report.cases.push({ colorScheme, rate, passed: false, error: String(error) });
        await page.screenshot({ path: `${output}${label}-failure.png` });
        throw error;
      } finally {
        await context.close();
      }
    }
  }
} finally {
  await writeFile(`${output}report.json`, `${JSON.stringify(report, null, 2)}\n`);
  await browser.close();
}
