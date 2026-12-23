// Read-only diagnostic: prepare.py builds the tracing overlay; serve its bundle on loopback.
// Six bounded cases are retained regardless of outcome; no frequency claim.
const { chromium } = await import(
  process.env.PLAYWRIGHT_MODULE ||
    new URL(
      "../../reference/node_modules/playwright/index.mjs",
      import.meta.url,
    ).href
);
import { writeFile } from "node:fs/promises";
const out = new URL(process.env.ORDERED_OUTPUT);
await (await import("node:fs/promises")).mkdir(out, { recursive: true });
const browser = await chromium.launch({
  executablePath: process.env.CHROME_BIN || undefined,
  headless: true,
  args: ["--use-angle=swiftshader", "--enable-unsafe-swiftshader"],
});
const reports = [];
try {
  for (let trial = 0; trial < 6; trial++) {
    const context = await browser.newContext({
      viewport: { width: 412, height: 783 },
    });
    const page = await context.newPage();
    await page.addInitScript(() => {
      let seq = 0,
        update = 0;
      window.orderTrace = [];
      window.orderArmed = false;
      window.fluiduiOrderTrace = (phase, key, frame, open) => {
        if (phase === "update") update = frame;
        if (window.orderArmed && window.orderTrace.length < 4096)
          window.orderTrace.push({
            seq: ++seq,
            time: performance.now(),
            phase,
            key,
            update,
            frame,
            open,
          });
      };
      for (const kind of ["keydown", "keyup"])
        window.addEventListener(
          kind,
          (e) => {
            if (window.orderArmed)
              window.orderTrace.push({
                seq: ++seq,
                time: performance.now(),
                phase: "dom-" + kind,
                key: e.key,
                update,
                trusted: e.isTrusted,
              });
          },
          true,
        );
    });
    try {
      await page.goto(
        `${process.env.FLUIDUI_WEB_URL || "http://127.0.0.1:8863/"}?section=shared-controls&test=1`,
      );
      await page.waitForFunction(
        () => document.documentElement.dataset.fluiduiReady === "true",
        null,
        { timeout: 60000 },
      );
      const w = await page.evaluate(() =>
        JSON.parse(fluiduiInspect()).widgets.find(
          (w) => w.id === "gallery-section-picker::input",
        ),
      );
      await page.mouse.click(
        w.bounds.X + w.bounds.W / 2,
        w.bounds.Y + w.bounds.H / 2,
      );
      await page.waitForFunction(
        () =>
          JSON.parse(fluiduiInspect()).widgets.find(
            (w) => w.id === "gallery-section-picker::input",
          ).focused,
      );
      const label = await page.evaluate(
        () =>
          JSON.parse(fluiduiInspect()).widgets.find(
            (w) => w.id === "gallery-section-picker::input",
          ).text,
      );
      await page.keyboard.press("Control+a");
      await page.waitForFunction((n) => {
        const s = JSON.parse(fluiduiInspect()).selection;
        return s[0] === 0 && s[1] === n;
      }, label.length);
      await page.keyboard.type("Map");
      await page.waitForFunction(
        () =>
          JSON.parse(fluiduiInspect()).widgets.find(
            (w) => w.id === "gallery-section-picker::input",
          ).text === "Map",
      );
      await page.evaluate(() => (window.orderArmed = true));
      await page.keyboard.press("ArrowDown");
      await page.keyboard.press("Enter");
      await page.waitForFunction(() =>
        orderTrace.some((e) => e.phase === "frame" && e.key === "maps"),
      );
      await page.waitForFunction(() =>
        orderTrace.some(
          (e) => e.phase === "frame" && e.key === "maps" && e.open === false,
        ),
      );
      const result = await page.evaluate(() => ({
        trace: orderTrace,
        snapshot: JSON.parse(fluiduiInspect()),
      }));
      reports.push({ trial, ...result });
      await page.screenshot({
        path: new URL(`trial-${trial}.png`, out).pathname,
      });
      await writeFile(
        new URL(`trial-${trial}.json`, out),
        JSON.stringify(reports.at(-1), null, 2),
      );
      const native = result.trace.filter((e) => e.phase === "native");
      if (
        native.map((e) => e.key).join(",") !== "down,enter" ||
        result.trace.filter((e) => e.phase === "frame").at(-1).open
      )
        throw new Error("Picker key order or final closed state differs");
      console.log(
        JSON.stringify({
          trial,
          native,
          final: result.trace.filter((e) => e.phase === "frame").at(-1),
        }),
      );
    } finally {
      await context.close();
    }
  }
  await writeFile(
    new URL("report.json", out),
    JSON.stringify({ browser: browser.version(), reports }, null, 2),
  );
} finally {
  await browser.close();
}
