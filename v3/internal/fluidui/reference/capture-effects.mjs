// Independent CSS reference for the shared GPU effects. No Go/shader raster data.
// Run: node reference/capture-effects.mjs [output directory]
import fs from 'node:fs/promises';
import path from 'node:path';
import {fileURLToPath} from 'node:url';
import {chromium} from 'playwright';
import {softwareBrowserOptions} from './software-browser.mjs';
const here = path.dirname(fileURLToPath(import.meta.url));
const out = path.resolve(process.argv[2] ?? path.join(here, '../artifacts/effects-reference'));
await fs.mkdir(out, {recursive: true});
const red = 'rgb(230 50 70)', blue = 'rgb(40 100 230)';
const cases = [
  {name: 'border', css: `background:${red};border:3px solid ${blue}`},
  {name: 'linear', css: `background:linear-gradient(90deg in srgb,${red},${blue})`},
  {name: 'alpha', css: `background:linear-gradient(90deg in srgb,rgb(230 50 70 / .5),rgb(40 100 230 / 0))`},
  {name: 'radial', css: `background:radial-gradient(ellipse 60px 35px at 50% 50% in srgb,${red},${blue})`},
  {name: 'hard-stop', css: `background:linear-gradient(90deg in srgb,${red} 50%,${blue} 50%)`},
  {name: 'gradient-border', css: `padding:4px;background:linear-gradient(90deg in srgb,${red},${blue})`, child: '<div style="height:100%;border-radius:8px;background:var(--bg)"></div>'},
  {name: 'outer', css: 'background:var(--fill);box-shadow:3px 6px 12px 0 rgb(0 0 0 / .5)'},
  {name: 'inset', css: 'background:var(--fill);box-shadow:inset 3px 6px 12px 0 rgb(0 0 0 / .5)'},
  {name: 'spread', css: 'background:var(--fill);box-shadow:0 3px 8px 5px rgb(0 0 0 / .5)'},
  {name: 'layered', css: 'background:var(--fill);box-shadow:0 2px 4px -1px rgb(0 0 0 / .4),0 10px 20px -2px rgb(40 100 230 / .4)'},
  {name: 'small-shadow', css: 'width:32px;height:24px;left:104px;top:68px;border-radius:10px;background:var(--fill);box-shadow:0 2px 24px 0 rgb(0 0 0 / .6)'},
  {name: 'zero-shadow', css: 'background:var(--fill);box-shadow:5px 7px 0 -2px rgb(0 0 0 / .5)'},
  {name: 'inset-border', css: `background:var(--fill);border:5px solid ${blue};box-shadow:inset 3px 6px 12px 0 rgb(0 0 0 / .5)`},
  {name: 'spread-corner', css: 'border-radius:3px;background:var(--fill);box-shadow:0 3px 6px 12px rgb(0 0 0 / .5)'},
  {name: 'empty-inset', css: 'background:var(--fill);box-shadow:inset 0 0 8px 65px rgb(0 0 0 / .5)'},
  {name: 'transform', css: `background:${red};transform:translate(7px,-3px) rotate(.2rad) scale(.9,1.1);opacity:.7`},
  {name: 'opacity', css: 'opacity:.5', child: `<div style="position:absolute;left:0;top:0;width:85px;height:60px;background:${red}"></div><div style="position:absolute;left:35px;top:10px;width:85px;height:60px;background:${blue};opacity:.5"></div>`},
  {name: 'fade', css: `background:${blue};mask-image:linear-gradient(90deg,transparent,black 20px,black calc(100% - 20px),transparent)`},
];
const width = 720, height = Math.ceil(cases.length / 3) * 160;
const browser = await chromium.launch(softwareBrowserOptions());
const manifest = {browser: browser.version(), width, height, cases: cases.map(c => c.name), pages: []};
try {
  for (const dark of [false, true]) for (const scale of [1, 1.25, 2]) {
    const id = `${dark ? 'dark' : 'light'}-${scale}`;
    const background = dark ? [25, 30, 40] : [255, 255, 255];
    const fill = dark ? [65, 75, 95] : [225, 230, 240];
    const page = await browser.newPage({viewport: {width, height}, deviceScaleFactor: scale});
    const html = cases.map((c, i) => `<div class="cell" style="left:${i % 3 * 240}px;top:${Math.floor(i / 3) * 160}px"><div class="box" style="${c.css}">${c.child ?? ''}</div></div>`).join('');
    await page.setContent(`<style>*{box-sizing:border-box}body{margin:0;--bg:rgb(${background.join(' ')});--fill:rgb(${fill.join(' ')});background:var(--bg)}.cell{position:absolute;width:240px;height:160px}.box{position:absolute;left:60px;top:45px;width:120px;height:70px;border-radius:12px}</style>${html}`);
    await page.screenshot({path: path.join(out, `browser-${id}.png`)});
    manifest.pages.push({id, scale, background, fill});
    await page.close();
  }
} finally { await browser.close(); }
await fs.writeFile(path.join(out, 'manifest.json'), JSON.stringify(manifest, null, 2) + '\n');
console.log(`${cases.length} CSS cases × ${manifest.pages.length} theme/density combinations`);
