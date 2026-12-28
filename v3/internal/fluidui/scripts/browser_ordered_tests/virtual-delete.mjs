// Coarse-pointer protocol control; actual iOS keyboard proof is separate.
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
    hasTouch: true,
    isMobile: true,
  });
  const page = await context.newPage();
  page.on("pageerror", (error) => report.errors.push(error.message));
  try {
    await page.goto(
      `${process.env.FLUIDUI_WEB_URL}?section=shared-controls&test=1`,
    );
    await page.waitForFunction(
      () => document.documentElement.dataset.fluiduiReady === "true",
    );
    const bounds = await page.evaluate(
      () =>
        JSON.parse(fluiduiInspect()).widgets.find((w) => w.id === "shared-name")
          .bounds,
    );
    await page.touchscreen.tap(
      bounds.X + bounds.W / 2,
      bounds.Y + bounds.H / 2,
    );
    await page.waitForFunction(
      () =>
        document.activeElement.id === "ebitengine-textinput" &&
        document.activeElement.selectionStart === 16,
    );
    await page.evaluate(() => {
      globalThis.virtualDeleteEvents = [];
      for (const type of ["keydown", "beforeinput", "input"])
        document.activeElement.addEventListener(type, (e) =>
          virtualDeleteEvents.push({
            type,
            key: e.key,
            inputType: e.inputType,
            prevented: e.defaultPrevented,
            trusted: e.isTrusted,
          }),
        );
    });
    await page.keyboard.press("Backspace");
    await page.keyboard.type("X");
    await page.waitForFunction(
      () =>
        JSON.parse(fluiduiInspect()).widgets.find((w) => w.id === "shared-name")
          .text === "FluidUI workspacX",
    );
    Object.assign(
      report,
      await page.evaluate(() => ({
        events: virtualDeleteEvents,
        snapshot: JSON.parse(fluiduiInspect()),
        coarse: matchMedia("(pointer: coarse)").matches,
      })),
    );
    report.passed =
      report.coarse &&
      report.errors.length === 0 &&
      report.events.some(
        (e) => e.type === "keydown" && e.key === "Backspace" && !e.prevented,
      ) &&
      report.events.some(
        (e) =>
          e.type === "input" &&
          e.inputType === "deleteContentBackward" &&
          e.trusted,
      );
    await page.keyboard.press("Control+z");
    await page.waitForFunction(
      () =>
        JSON.parse(fluiduiInspect()).widgets.find((w) => w.id === "shared-name")
          .text === "FluidUI workspac",
    );
    await page.keyboard.press("Control+z");
    await page.waitForFunction(
      () =>
        JSON.parse(fluiduiInspect()).widgets.find((w) => w.id === "shared-name")
          .text === "FluidUI workspace",
    );
    report.undo = await page.evaluate(
      () =>
        JSON.parse(fluiduiInspect()).widgets.find((w) => w.id === "shared-name")
          .text,
    );
  } catch (error) {
    report.passed = false;
    report.error = String(error);
    report.state = await page
      .evaluate(() => ({
        events: globalThis.virtualDeleteEvents,
        snapshot: globalThis.fluiduiInspect?.(),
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
    undo: report.undo,
    events: report.events,
  }),
);
if (!report.passed) process.exitCode = 1;
