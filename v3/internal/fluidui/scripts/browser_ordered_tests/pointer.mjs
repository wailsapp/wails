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
  for (const rate of [1, 4]) {
    for (const pointer of ["left", "right", "touch", "touch-tap"]) {
      const context = await browser.newContext({
        viewport: { width: 640, height: 400 },
        hasTouch: true,
      });
      const page = await context.newPage();
      const cdp = await context.newCDPSession(page);
      await cdp.send("Emulation.setCPUThrottlingRate", { rate });
      const entry = { rate, pointer, errors: [] };
      report.push(entry);
      page.on("pageerror", (e) => entry.errors.push(e.message));
      try {
        await page.goto(
          `${process.env.FLUIDUI_WEB_URL}?view=ordered-fields&test=1&yield=1`,
        );
        await page.waitForFunction(
          () => document.documentElement.dataset.fluiduiReady === "true",
        );
        await page.mouse.click(120, 56);
        await page.waitForFunction(
          () => document.activeElement.id === "ebitengine-textinput",
        );
        await page.keyboard.type("A");
        await page.waitForFunction(
          () => JSON.parse(fluiduiInspect()).widgets.find(
            (w) => w.id === "shared-name",
          ).text === "A",
        );
        // Hold one application callback so text and the pointer edge reach the
        // same next Update. This controls ordering, rather than input latency.
        await page.keyboard.press("F2");
        await page.waitForFunction(() => typeof fluiduiResume === "function");
        await page.keyboard.type("X");
        if (pointer.startsWith("touch")) {
          await cdp.send("Input.dispatchTouchEvent", {
            type: "touchStart", touchPoints: [{ x: 120, y: 116 }],
          });
          if (pointer === "touch-tap") {
            await cdp.send("Input.dispatchTouchEvent", {
              type: "touchEnd", touchPoints: [],
            });
          }
        } else {
          await page.mouse.move(120, 116);
          await page.mouse.down({ button: pointer });
        }
        await page.evaluate(() => fluiduiResume());
        await page.waitForFunction(
          () => fluiduiYieldReturned > 0 && fluiduiFrameUpdate >= fluiduiYieldReturned,
        );
        if (pointer === "touch") {
          await cdp.send("Input.dispatchTouchEvent", {
            type: "touchEnd", touchPoints: [],
          });
        } else if (pointer !== "touch-tap") {
          await page.mouse.up({ button: pointer });
        }
        await page.waitForFunction(
          () => JSON.parse(fluiduiInspect()).widgets.find(
            (w) => w.id === "shared-name",
          ).text === "AX",
          null, { timeout: 5000 },
        );
        if (pointer !== "right") {
          await page.waitForFunction(
            () => JSON.parse(fluiduiInspect()).widgets.find(
              (w) => w.id === "next-name",
            ).focused,
          );
          await page.keyboard.type("Y");
          await page.waitForFunction(
            () => JSON.parse(fluiduiInspect()).widgets.find(
              (w) => w.id === "next-name",
            ).text === "Y",
          );
        } else {
          const focused = await page.evaluate(
            () => JSON.parse(fluiduiInspect()).widgets.filter((w) => w.focused).map((w) => w.id),
          );
          if (focused.length !== 1 || focused[0] !== "shared-name") {
            throw new Error(`Right-click changed editor focus: ${JSON.stringify(focused)}`);
          }
        }
        if (entry.errors.length) throw new Error(entry.errors.join("\n"));
        entry.passed = true;
      } catch (error) {
        entry.passed = false;
        entry.error = String(error);
      } finally {
        entry.state = await page.evaluate(
          () => JSON.parse(fluiduiInspect()).widgets.filter(
            (w) => ["shared-name", "next-name"].includes(w.id),
          ),
        ).catch((error) => ({ error: String(error) }));
        await context.close();
      }
    }
  }
} finally {
  await writeFile(new URL("report.json", output), JSON.stringify(report, null, 2));
  await browser.close();
}
console.log(JSON.stringify(report.map(({ state, ...entry }) => entry)));
if (report.some((entry) => !entry.passed)) process.exitCode = 1;
