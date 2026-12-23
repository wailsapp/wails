import { mkdir, writeFile } from "node:fs/promises";
const { chromium } = await import(process.env.PLAYWRIGHT_MODULE);
const output = new URL(process.env.ORDERED_OUTPUT);
await mkdir(output, { recursive: true });
const browser = await chromium.launch({
  executablePath: process.env.CHROME_BIN,
  headless: true,
  args: ["--use-angle=swiftshader", "--enable-unsafe-swiftshader"],
});
const report = [];
try {
  for (const name of ["held-paste", "distinct-paste", "navigation-repeat"]) {
    const context = await browser.newContext({
      viewport: { width: 1280, height: 800 },
      permissions: ["clipboard-read", "clipboard-write"],
    });
    const page = await context.newPage();
    await page.addInitScript(() => {
      globalThis.keyContract = [];
      globalThis.paint = 0;
      globalThis.fluiduiOrderTrace = (phase) => {
        if (phase === "frame") paint++;
      };
      globalThis.fluiduiKeyContract = (phase, key) =>
        keyContract.push({ phase, key, paint });
    });
    try {
      await page.goto(
        `${process.env.FLUIDUI_WEB_URL}?section=shared-controls&test=1&keycontract=1`,
      );
      await page.waitForFunction(
        () => document.documentElement.dataset.fluiduiReady === "true",
        null,
        { timeout: 90000 },
      );
      const b = await page.evaluate(
        () =>
          JSON.parse(fluiduiInspect()).widgets.find(
            (w) => w.id === "shared-name",
          ).bounds,
      );
      await page.mouse.click(b.X + b.W / 2, b.Y + b.H / 2);
      await page.waitForFunction(
        () => document.activeElement.id === "ebitengine-textinput",
      );
      let expected;
      if (name === "navigation-repeat") {
        await page.keyboard.press("End");
        await page.keyboard.down("ArrowLeft");
        await page.keyboard.down("ArrowLeft");
        await page.keyboard.up("ArrowLeft");
        await page.waitForFunction(() =>
          keyContract.some((e) => e.phase === "up" && e.key === "left"),
        );
        expected = { text: "FluidUI workspace", selection: [14, 14] };
      } else {
        await page.evaluate(() => navigator.clipboard.writeText("Paste"));
        await page.keyboard.press("Control+a");
        if (name === "held-paste") {
          await page.keyboard.down("Control");
          await page.keyboard.down("v");
          await page.keyboard.down("v");
          await page.keyboard.up("v");
          await page.keyboard.up("Control");
        } else {
          await page.keyboard.press("Control+v");
          await page.keyboard.press("Control+v");
        }
        await page.waitForFunction(
          (n) =>
            keyContract.filter((e) => e.phase === "up" && e.key === "v")
              .length === n,
          name === "held-paste" ? 1 : 2,
        );
        expected = { text: name === "held-paste" ? "Paste" : "PastePaste" };
      }
      await page.waitForFunction(
        () => paint > keyContract.filter((e) => e.phase === "up").at(-1).paint,
      );
      const state = await page.evaluate(() => ({
        events: keyContract,
        snapshot: JSON.parse(fluiduiInspect()),
      }));
      const text = state.snapshot.widgets.find(
        (w) => w.id === "shared-name",
      ).text;
      const passed =
        text === expected.text &&
        (!expected.selection ||
          expected.selection.every(
            (n, i) => state.snapshot.selection[i] === n,
          ));
      report.push({
        name,
        passed,
        expected,
        text,
        selection: state.snapshot.selection,
        events: state.events,
      });
    } finally {
      await context.close();
    }
  }
} finally {
  await browser.close();
  await writeFile(
    new URL("report.json", output),
    JSON.stringify(report, null, 2),
  );
}
console.log(JSON.stringify(report));
if (report.some((x) => !x.passed)) process.exitCode = 1;
