// Actual browser input and geometry checks for the shared narrow gallery.
// Run against scripts/browser.py --serve with FLUIDUI_WEB_URL if nondefault.
// Selection barriers establish the resize fixture. Keep browser-startup-smoke.mjs
// as the separate unpaced input gate; this suite does not accept input ordering.
import assert from 'node:assert/strict';
import { mkdir, writeFile } from 'node:fs/promises';
const { chromium } = await import(process.env.PLAYWRIGHT_MODULE || new URL('../reference/node_modules/playwright/index.mjs', import.meta.url).href);
const output = new URL('../artifacts/browser-gallery-responsive/', import.meta.url);
await mkdir(output, { recursive: true });
const browser = await chromium.launch({ executablePath: process.env.CHROME_BIN || undefined, headless: true,
  args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader'] });
const command = process.platform === 'darwin' ? 'Meta' : 'Control';
const report = { browser: browser.version(), softwareWebGL: true, cases: [], toolbar: [] };
try {
  for (const colorScheme of ['light', 'dark']) {
    const context = await browser.newContext({ viewport: { width: 412, height: 783 }, colorScheme });
    let page;
    try {
      page = await context.newPage();
      const errors = [];
      page.on('pageerror', e => errors.push(e.message));
      await page.goto(`${process.env.FLUIDUI_WEB_URL || 'http://127.0.0.1:8840/'}?section=shared-controls&test=1`);
      await page.waitForFunction(() => document.documentElement.dataset.fluiduiReady === 'true', null, { timeout: 60000 });
      const widget = id => page.evaluate(id => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === id), id);
      const click = async id => {
        const b = (await widget(id)).bounds;
        await page.mouse.click(b.X + b.W / 2, b.Y + b.H / 2);
      };
      await click('shared-name');
      await page.waitForFunction(() => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name').focused);
      await page.keyboard.press(`${command}+a`);
      await page.waitForFunction(() => { const s = JSON.parse(fluiduiInspect()).selection; return s[0] === 0 && s[1] === 'FluidUI workspace'.length; });
      await page.keyboard.type('Retained narrow edit');
      await page.waitForFunction(() => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'shared-name').text === 'Retained narrow edit');
      for (const width of [320, 412, 680, 1280, 412]) {
        await page.setViewportSize({ width, height: 783 });
        await page.waitForFunction(width => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'app').bounds.W === width, width);
        const compact = width < 640;
        assert.equal((await widget('sidebar')).hidden, compact);
        assert.equal((await widget('compact-navigation')).hidden, !compact);
        assert.equal((await widget('shared-name')).text, 'Retained narrow edit');
        for (const id of ['brand-lockup', 'gallery-motion', 'theme', 'status']) {
          const b = (await widget(id)).bounds;
          assert.ok(b.X >= 0 && b.X + b.W <= width + .01, `${id} overflows ${width}`);
        }
        if (compact) {
          assert.equal((await widget('gallery')).bounds.W, width);
          assert.ok((await widget('shared-name')).bounds.W >= 200);
          const source = (await widget('shared-source')).bounds;
          assert.ok((await widget('shared-destination')).bounds.Y >= source.Y + source.H);
        }
        report.cases.push({ colorScheme, width, compact, retainedEditor: true });
      }
      await page.screenshot({ path: new URL(`${colorScheme}-shared.png`, output).pathname });
      const snapshot = () => page.evaluate(() => JSON.parse(fluiduiInspect()));
      const beforeMotion = (await snapshot()).reducedMotion;
      await click('gallery-motion');
      await page.waitForFunction(before => JSON.parse(fluiduiInspect()).reducedMotion !== before, beforeMotion);
      const afterMotion = await snapshot();
      assert.equal((await widget('gallery-motion')).checked, !afterMotion.reducedMotion);
      assert.equal((await widget('dynamic-motion')).checked, !afterMotion.reducedMotion);
      await click('theme');
      await page.waitForFunction(dark => JSON.parse(fluiduiInspect()).dark !== dark, colorScheme === 'dark');
      assert.equal((await widget('shared-name')).text, 'Retained narrow edit');
      await click('theme');
      await page.waitForFunction(dark => JSON.parse(fluiduiInspect()).dark === dark, colorScheme === 'dark');
      report.toolbar.push({fromColorScheme: colorScheme, sharedMotionGate: true, themeChange: true, themeRestored: true, retainedEditor: true});

      // Search and select through the real editable combo, without direct
      // model mutation. The compact route reaches the same retained Map.
      await click('gallery-section-picker::input');
      await page.waitForFunction(() => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'gallery-section-picker::input').focused);
      await page.keyboard.press(`${command}+a`);
      const label = (await widget('gallery-section-picker::input')).text;
      await page.waitForFunction(length => { const s = JSON.parse(fluiduiInspect()).selection; return s[0] === 0 && s[1] === length; }, label.length);
      await page.keyboard.type('Map');
      await page.waitForFunction(() => JSON.parse(fluiduiInspect()).widgets.find(w => w.id === 'gallery-section-picker::input').text === 'Map');
      await page.keyboard.press('ArrowDown');
      await page.keyboard.press('Enter');
      await page.waitForFunction(() => {
        const widgets = JSON.parse(fluiduiInspect()).widgets;
        const map = widgets.find(w => w.id === 'maps').bounds;
        const gallery = widgets.find(w => w.id === 'gallery').bounds;
        return map.Y >= gallery.Y - .01 && map.Y < gallery.Y + gallery.H;
      });
      await page.screenshot({ path: new URL(`${colorScheme}-map.png`, output).pathname });

      assert.deepEqual(errors, []);
    } catch (error) {
      if (page) {
        const captures = await Promise.allSettled([
          page.screenshot({ path: new URL(`${colorScheme}-failure.png`, output).pathname }),
          page.evaluate(() => fluiduiInspect()).then(snapshot =>
            writeFile(new URL(`${colorScheme}-failure.json`, output), snapshot)),
        ]);
        for (const capture of captures) {
          if (capture.status === 'rejected') console.error('Failure evidence capture:', capture.reason);
        }
      }
      throw error;
    } finally { await context.close(); }
  }
} finally {
  await writeFile(new URL('report.json', output), JSON.stringify(report, null, 2));
  await browser.close();
}
console.log(JSON.stringify(report));
