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
  for (const kind of ["overflow", "blur", "pagehide", "commit-blur"]) {
    const context = await browser.newContext({
      viewport: { width: 800, height: 500 },
    });
    const page = await context.newPage();
    const entry = { name: kind, errors: [] };
    report.push(entry);
    page.on("pageerror", (e) => entry.errors.push(e.message));
    try {
      await page.goto(
        `${process.env.FLUIDUI_WEB_URL}?view=ordered-fields&test=1&yield=${kind === "commit-blur" ? "commit" : "1"}`,
      );
      await page.waitForFunction(
        () => document.documentElement.dataset.fluiduiReady === "true",
        null,
        { timeout: 90000 },
      );
      await page.mouse.click(80, 56);
      await page.waitForFunction(
        () => document.activeElement.id === "ebitengine-textinput",
      );
      if (kind === "commit-blur")
        await page.evaluate(() => {
          const e = document.activeElement;
          for (const text of ["A", "AB", "ABC"]) {
            e.value = text;
            e.setSelectionRange(text.length, text.length);
            e.dispatchEvent(
              new InputEvent("input", {
                inputType: "insertText",
                data: text.at(-1),
                bubbles: true,
              }),
            );
          }
        });
      else await page.keyboard.press("F2");
      await page.waitForFunction(() => globalThis.fluiduiYieldUpdate > 0);
      if (kind === "overflow")
        await page.evaluate(() => {
          const e = document.activeElement;
          for (let i = 0; i < 4100; i++)
            e.dispatchEvent(
              new KeyboardEvent("keydown", {
                key: "F3",
                code: "F3",
                bubbles: true,
              }),
            );
        });
      else
        await page.evaluate(
          (type) => window.dispatchEvent(new Event(type)),
          kind === "pagehide" ? "pagehide" : "blur",
        );
      if (kind !== "commit-blur") await page.keyboard.type("X");
      await page.evaluate(() => fluiduiResume());
      await page.waitForFunction(
        () =>
          globalThis.fluiduiYieldReturned > 0 &&
          globalThis.fluiduiFrameUpdate >= fluiduiYieldReturned,
      );
      entry.state = await page.evaluate(() => ({
        snapshot: JSON.parse(fluiduiInspect()),
        dom: [...document.querySelectorAll("textarea")].map((e) => ({
          id: e.id,
          value: e.value,
        })),
        yieldUpdate: fluiduiYieldUpdate,
        returnUpdate: fluiduiYieldReturned,
        frame: fluiduiFrameUpdate,
      }));
      const expected = kind === "commit-blur" ? "A" : "";
      entry.passed =
        entry.state.snapshot.widgets.find((w) => w.id === "shared-name")
          .text === expected && entry.errors.length === 0;
    } catch (error) {
      entry.passed = false;
      entry.error = String(error);
      entry.state = await page
        .evaluate(() => ({
          snapshot: globalThis.fluiduiInspect?.(),
          yieldUpdate: globalThis.fluiduiYieldUpdate,
          returnUpdate: globalThis.fluiduiYieldReturned,
          frame: globalThis.fluiduiFrameUpdate,
        }))
        .catch((e) => ({ error: String(e) }));
    } finally {
      await writeFile(
        new URL(`${kind}.json`, output),
        JSON.stringify(entry, null, 2),
      );
      await context.close();
    }
    console.log(
      JSON.stringify({
        name: entry.name,
        passed: entry.passed,
        error: entry.error,
      }),
    );
  }
} finally {
  await browser.close();
  await writeFile(
    new URL("report.json", output),
    JSON.stringify(report, null, 2),
  );
}
if (report.some((e) => !e.passed)) process.exitCode = 1;
