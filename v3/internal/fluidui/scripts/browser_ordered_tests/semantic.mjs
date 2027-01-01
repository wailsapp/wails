import { mkdir, writeFile } from "node:fs/promises";
const { chromium } = await import(process.env.PLAYWRIGHT_MODULE);
const output = new URL(process.env.ORDERED_OUTPUT);
await mkdir(output, { recursive: true });
const browser = await chromium.launch({
  executablePath: process.env.CHROME_BIN,
  headless: true,
  args: ["--use-angle=swiftshader", "--enable-unsafe-swiftshader"],
});
const cases = [
  [
    "home-type",
    async (p) => {
      await p.keyboard.press("Home");
      await p.keyboard.type("X");
      return { text: "XFluidUI workspace", selection: [1, 1] };
    },
  ],
  [
    "left-type",
    async (p) => {
      await p.keyboard.press("ArrowLeft");
      await p.keyboard.type("X");
      return { text: "FluidUI workspacXe", selection: [16, 16] };
    },
  ],
  [
    "type-home-type",
    async (p) => {
      await p.keyboard.type("X");
      await p.keyboard.press("Home");
      await p.keyboard.type("Y");
      return { text: "YFluidUI workspaceX", selection: [1, 1] };
    },
  ],
  [
    "select-home-type",
    async (p) => {
      await p.keyboard.press("Control+a");
      await p.keyboard.press("Home");
      await p.keyboard.type("X");
      return { text: "XFluidUI workspace", selection: [1, 1] };
    },
  ],
  [
    "select-delete-type",
    async (p) => {
      await p.keyboard.press("Control+a");
      await p.keyboard.press("Delete");
      await p.keyboard.type("X");
      return { text: "X", selection: [1, 1] };
    },
  ],
  [
    "select-paste-type",
    async (p) => {
      await p.evaluate(() => navigator.clipboard.writeText("PASTE"));
      await p.keyboard.press("Control+a");
      await p.keyboard.press("Control+v");
      await p.keyboard.type("X");
      return { text: "PASTEX", selection: [6, 6] };
    },
  ],
  [
    "select-copy-type",
    async (p) => {
      await p.evaluate(() => navigator.clipboard.writeText("sentinel"));
      await p.keyboard.press("Control+a");
      await p.keyboard.press("Control+c");
      await p.keyboard.type("X");
      await p.waitForFunction(
        async () =>
          (await navigator.clipboard.readText()) === "FluidUI workspace",
      );
      return { text: "X", selection: [1, 1] };
    },
  ],
  [
    "select-cut-type",
    async (p) => {
      await p.keyboard.press("Control+a");
      await p.keyboard.press("Control+x");
      await p.keyboard.type("X");
      await p.waitForFunction(
        async () =>
          (await navigator.clipboard.readText()) === "FluidUI workspace",
      );
      return { text: "X", selection: [1, 1] };
    },
  ],

  [
    "select-copy",
    async (p) => {
      await p.evaluate(() => navigator.clipboard.writeText("sentinel"));
      await p.keyboard.press("Control+a");
      await p.keyboard.press("Control+c");
      await p.waitForFunction(
        async () =>
          (await navigator.clipboard.readText()) === "FluidUI workspace",
        null,
        { timeout: 15000 },
      );
      return { text: "FluidUI workspace", selection: [0, 16] };
    },
  ],
  [
    "select-only",
    async (p) => {
      await p.keyboard.press("Control+a");
      return { text: "FluidUI workspace", selection: [0, 16] };
    },
  ],
  [
    "repeated-select-type",
    async (p) => {
      await p.keyboard.press("Control+a");
      await p.keyboard.press("Control+a");
      await p.keyboard.type("Repeated");
      return { text: "Repeated", selection: [8, 8] };
    },
  ],
  [
    "type-then-select",
    async (p) => {
      await p.keyboard.type("X");
      await p.keyboard.press("Control+a");
      return { text: "FluidUI workspaceX", selection: [0, 17] };
    },
  ],
  [
    "replace-undo",
    async (p) => {
      await p.keyboard.press("Control+a");
      await p.keyboard.insertText("Replacement");
      await expected(p, { text: "Replacement", selection: [11, 11] });
      await p.keyboard.press("Control+z");
      return { text: "FluidUI workspace" };
    },
  ],
  [
    "reverse-selection",
    async (p) => {
      await p.keyboard.press("End");
      await p.keyboard.press("Shift+Home");
      await expected(p, { text: "FluidUI workspace", selection: [16, 0] });
      await p.keyboard.press("Control+a");
      await p.keyboard.type("Reverse");
      return { text: "Reverse", selection: [7, 7] };
    },
  ],
  [
    "unicode-replacement",
    async (p) => {
      await p.keyboard.press("Control+a");
      await p.keyboard.insertText("é😀あ");
      return { text: "é😀あ", selection: [3, 3] };
    },
  ],
];
async function expected(p, want) {
  await p.waitForFunction(
    (want) => {
      const s = JSON.parse(fluiduiInspect());
      const w = s.widgets.find((x) => x.id === "shared-name");
      return (
        w.text === want.text &&
        (!want.selection ||
          want.selection.every((n, i) => s.selection[i] === n))
      );
    },
    want,
    { timeout: 15000 },
  );
}
const report = [];
try {
  for (const [name, action] of cases) {
    const context = await browser.newContext({
      viewport: { width: 412, height: 783 },
      colorScheme: "light",
      permissions: ["clipboard-read", "clipboard-write"],
    });
    const page = await context.newPage();
    const entry = { name, errors: [] };
    report.push(entry);
    page.on("pageerror", (e) => entry.errors.push(e.message));
    try {
      await page.goto(
        `${process.env.FLUIDUI_WEB_URL}?section=shared-controls&test=1`,
      );
      await page.waitForFunction(
        () => document.documentElement.dataset.fluiduiReady === "true",
      );
      const b = await page.evaluate(
        () =>
          JSON.parse(fluiduiInspect()).widgets.find(
            (w) => w.id === "shared-name",
          ).bounds,
      );
      await page.mouse.click(b.X + b.W / 2, b.Y + b.H / 2);
      await page.waitForFunction(
        () =>
          JSON.parse(fluiduiInspect()).widgets.find(
            (w) => w.id === "shared-name",
          ).focused,
      );
      entry.expected = await action(page);
      await expected(page, entry.expected);
      entry.passed = true;
    } catch (e) {
      entry.passed = false;
      entry.error = String(e);
    } finally {
      entry.state = await page
        .evaluate(() => {
          const s = JSON.parse(fluiduiInspect());
          return {
            widget: s.widgets.find((w) => w.id === "shared-name"),
            selection: s.selection,
            goTrace: window.fluiduiGoTrace,
            dom: [...document.querySelectorAll("textarea")].map((e) => ({
              id: e.id,
              value: e.value,
              start: e.selectionStart,
              end: e.selectionEnd,
            })),
          };
        })
        .catch((e) => ({ error: String(e) }));
      await writeFile(
        new URL(`${name}.json`, output),
        JSON.stringify(entry, null, 2),
      );
      await context.close();
    }
  }
} finally {
  await writeFile(
    new URL("report.json", output),
    JSON.stringify(
      report.map(({ state, ...rest }) => rest),
      null,
      2,
    ),
  );
  await browser.close();
}
console.log(JSON.stringify(report.map(({ state, ...rest }) => rest)));
if (report.some((x) => !x.passed)) process.exitCode = 1;
