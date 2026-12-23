import { mkdir, writeFile } from "node:fs/promises";
const { chromium } = await import(process.env.PLAYWRIGHT_MODULE);
const output = new URL(process.env.ORDERED_OUTPUT);
await mkdir(output, { recursive: true });
const browser = await chromium.launch({
  executablePath: process.env.CHROME_BIN,
  headless: true,
  args: ["--use-angle=swiftshader", "--enable-unsafe-swiftshader"],
});
const report = { errors: [] };
try {
  const context = await browser.newContext({
    viewport: { width: 412, height: 783 },
    permissions: ["clipboard-read", "clipboard-write"],
  });
  const page = await context.newPage();
  page.on("pageerror", (e) => report.errors.push(e.message));
  try {
    await page.addInitScript(() => {
      globalThis.gapTrace = [];
      globalThis.fluiduiInputTrace = (phase, value) =>
        gapTrace.push({ phase, value, time: performance.now() });
      for (const type of ["keydown", "keyup", "beforeinput", "input"])
        addEventListener(
          type,
          (e) =>
            gapTrace.push({
              phase: type,
              key: e.key,
              data: e.data,
              inputType: e.inputType,
              value: e.target.value,
            }),
          true,
        );
    });
    await page.goto(
      `${process.env.FLUIDUI_WEB_URL}?section=shared-controls&test=1&yield=1`,
    );
    await page.waitForFunction(
      () => document.documentElement.dataset.fluiduiReady === "true",
    );
    const b = await page.evaluate(
      () =>
        JSON.parse(fluiduiInspect()).widgets.find((w) => w.id === "shared-name")
          .bounds,
    );
    await page.mouse.click(b.X + b.W / 2, b.Y + b.H / 2);
    await page.waitForFunction(
      () =>
        JSON.parse(fluiduiInspect()).widgets.find((w) => w.id === "shared-name")
          .focused,
    );
    await page.evaluate(() => {
      const original = navigator.clipboard.writeText.bind(navigator.clipboard);
      navigator.clipboard.writeText = (value) =>
        original(value).then(
          () =>
            new Promise((resolve) => {
              globalThis.clipboardRelease = resolve;
              globalThis.clipboardPending = true;
              fluiduiInputTrace("clipboard-await", value);
            }),
        );
    });
    await page.keyboard.press("F2");
    await page.waitForFunction(() => globalThis.fluiduiYieldUpdate > 0);
    await page.keyboard.press("Control+a");
    await page.keyboard.press("Control+x");
    await page.evaluate(() => fluiduiResume());
    await page.waitForFunction(() => globalThis.clipboardPending === true);
    await page.keyboard.type("X");
    await page.evaluate(() => {
      fluiduiInputTrace("clipboard-return", "");
      clipboardRelease();
    });
    await page.waitForFunction(() =>
      JSON.parse(fluiduiInspect())
        .widgets.find((w) => w.id === "shared-name")
        .text.endsWith("X"),
    );
    Object.assign(
      report,
      await page.evaluate(() => ({
        snapshot: JSON.parse(fluiduiInspect()),
        trace: gapTrace,
        dom: [...document.querySelectorAll("textarea")].map((e) => ({
          id: e.id,
          value: e.value,
          anchor: e.selectionStart,
          caret: e.selectionEnd,
        })),
      })),
    );
    report.passed =
      report.snapshot.widgets.find((w) => w.id === "shared-name").text ===
        "X" && report.errors.length === 0;
  } catch (error) {
    report.passed = false;
    report.error = String(error);
    report.state = await page
      .evaluate(() => ({
        snapshot: globalThis.fluiduiInspect?.(),
        trace: globalThis.gapTrace,
      }))
      .catch((e) => ({ error: String(e) }));
  } finally {
    await context.close();
  }
} finally {
  await browser.close();
  await writeFile(
    new URL("report.json", output),
    JSON.stringify(report, null, 2),
  );
}
console.log(
  JSON.stringify({
    passed: report.passed,
    error: report.error,
    text: report.snapshot?.widgets.find((w) => w.id === "shared-name").text,
    legacy: report.trace?.filter((e) => e.phase === "legacy"),
  }),
);

if (!report.passed) process.exitCode = 1;
