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
const cases = [
  {
    name: "double-tab-1x",
    rate: 1,
    keys: ["Tab", "Tab"],
    text: "Third",
    want: ["", "", "Third"],
  },
  {
    name: "double-tab-4x",
    rate: 4,
    keys: ["Tab", "Tab"],
    text: "Third",
    want: ["", "", "Third"],
  },
  {
    name: "tab-end-1x",
    rate: 1,
    query: "&prefill=1",
    keys: ["Tab", "End"],
    text: "X",
    want: ["", "DestX", ""],
  },
  {
    name: "tab-end-4x",
    rate: 4,
    query: "&prefill=1",
    keys: ["Tab", "End"],
    text: "X",
    want: ["", "DestX", ""],
  },
  {
    name: "mutated-value",
    rate: 4,
    query: "&mutation=value",
    keys: ["Tab"],
    text: "N",
    want: ["", "External", ""],
  },
  {
    name: "mutated-focus",
    rate: 4,
    query: "&mutation=focus",
    keys: ["Tab"],
    text: "N",
    want: ["", "", ""],
  },
  { name: "old-ime-protocol", rate: 4, synthetic: true, want: ["", "", ""] },
];
try {
  for (const test of cases) {
    const context = await browser.newContext({
      viewport: { width: 800, height: 500 },
    });
    const page = await context.newPage();
    const errors = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await page.addInitScript(() => {
      globalThis.focusTrace = [];
      for (const type of [
        "keydown",
        "keyup",
        "beforeinput",
        "input",
        "compositionstart",
        "compositionend",
      ])
        addEventListener(
          type,
          (e) => {
            if (focusTrace.length < 1024)
              focusTrace.push({
                type,
                key: e.key,
                code: e.code,
                trusted: e.isTrusted,
                composing: e.isComposing,
                inputType: e.inputType,
                data: e.data,
                id: e.target.id,
                value: e.target.value,
                anchor: e.target.selectionStart,
                caret: e.target.selectionEnd,
              });
          },
          true,
        );
    });
    try {
      const cdp = await context.newCDPSession(page);
      await cdp.send("Emulation.setCPUThrottlingRate", { rate: test.rate });
      await page.goto(
        `${process.env.FLUIDUI_WEB_URL}?view=ordered-fields&test=1${test.query || ""}`,
      );
      await page.waitForFunction(
        () => document.documentElement.dataset.fluiduiReady === "true",
        null,
        { timeout: 90000 },
      );
      await page.mouse.click(80, 56);
      await page.waitForFunction(
        () =>
          document.activeElement.id === "ebitengine-textinput" &&
          JSON.parse(fluiduiInspect()).widgets.find(
            (w) => w.id === "shared-name",
          ).focused,
      );
      if (test.synthetic)
        await page.evaluate(() => {
          const e = document.activeElement;
          e.dispatchEvent(
            new KeyboardEvent("keydown", {
              key: "Tab",
              code: "Tab",
              bubbles: true,
              cancelable: true,
            }),
          );
          e.dispatchEvent(
            new CompositionEvent("compositionstart", {
              data: "",
              bubbles: true,
            }),
          );
          e.value = "あ";
          e.setSelectionRange(1, 1);
          e.dispatchEvent(
            new InputEvent("input", {
              data: "あ",
              inputType: "insertCompositionText",
              isComposing: true,
              bubbles: true,
            }),
          );
          e.dispatchEvent(
            new CompositionEvent("compositionend", {
              data: "あ",
              bubbles: true,
            }),
          );
          e.dispatchEvent(
            new InputEvent("input", {
              data: "あ",
              inputType: "insertText",
              isComposing: false,
              bubbles: true,
            }),
          );
        });
      else {
        for (const key of test.keys) await page.keyboard.press(key);
        await page.keyboard.type(test.text);
      }
      let passed = true;
      try {
        await page.waitForFunction(
          ({ want, focus, mutation }) => {
            const w = JSON.parse(fluiduiInspect()).widgets;
            return (
              ["shared-name", "next-name", "third-name"].every(
                (id, i) => w.find((w) => w.id === id).text === want[i],
              ) &&
              w.find((w) => w.id === focus).focused &&
              (!mutation || globalThis.fluiduiMutationCount === 1)
            );
          },
          {
            want: test.want,
            focus: test.name.startsWith("double-tab")
              ? "third-name"
              : test.name === "mutated-focus"
                ? "shared-name"
                : "next-name",
            mutation: test.name.startsWith("mutated"),
          },
          { timeout: 5000 },
        );
      } catch {
        passed = false;
      }
      // Focus mutation intentionally returns to the first editor; assert its values separately.

      const state = await page.evaluate(() => ({
        events: focusTrace,
        snapshot: JSON.parse(fluiduiInspect()),
        dom: {
          id: document.activeElement.id,
          value: document.activeElement.value,
          anchor: document.activeElement.selectionStart,
          caret: document.activeElement.selectionEnd,
        },
      }));
      await writeFile(
        new URL(`${test.name}.json`, output),
        JSON.stringify(state, null, 2),
      );
      const result = {
        name: test.name,
        passed,
        errors,
        fields: state.snapshot.widgets.map((w) => ({
          id: w.id,
          text: w.text,
          focused: w.focused,
        })),
      };
      report.push(result);
      console.log(JSON.stringify(result));
      await cdp.detach();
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

if (report.some((e) => !e.passed || e.errors.length)) process.exitCode = 1;
