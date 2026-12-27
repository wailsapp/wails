// Checks that an application in the browser starts, runs and ends as on other platforms.
// Build first, in v3:
//
//   ./examples/wasm/build-web.sh
//   GOOS=js GOARCH=wasm go build -o examples/wasm/dist/lifecycle.wasm ./test/wasm/lifecycle
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";

const reports = [];
const messages = [];
const output = [];
let page, runtime;
const call = (method, ...args) => runtime.Call.ByName(`main.First.${method}`, ...args);
const position = (what) => {
    assert.ok(reports.includes(what), `"${what}" is missing in: ${reports.join(", ")}`);
    return reports.indexOf(what);
};
const inOrder = (...all) => assert.deepEqual(all, [...all].sort((a, b) => position(a) - position(b)));
async function start() {
    globalThis.report = (what) => reports.push(what);
    addEventListener("wails:wasm:failed", (event) => reports.push(`failed: ${event.detail}`));
    await page.startGo("lifecycle.wasm");
}
const ended = "failed: The application is not running: it has ended";

const scenarios = {
    // The page calls before Go runs.
    async "calls wait for the start"() {
        await start();
        runtime = await page.loadRuntime();
        await call("Call");
        inOrder("started", "call");
    },
    // The runtime loads after Go runs, with a Content-Security-Policy that has no 'unsafe-eval'.
    async "events and windows"() {
        globalThis.eval = () => {
            throw new EvalError("not allowed");
        };
        await start();
        await page.sleep(500);
        runtime = await page.loadRuntime();
        const second = [];
        const windowEvents = [];
        runtime.Events.On("message", ({ data }) => {
            messages.push(data);
            if (data === "early 1") call("Emit", "nested");
        });
        runtime.Events.On("message", ({ data }) => second.push(data));
        for (const name of ["WindowRuntimeReady", "WindowClosing"]) {
            runtime.Events.On(`common:${name}`, () => windowEvents.push(name));
        }
        await page.sleep(100);
        assert.deepEqual(messages, ["early 1", "early 2", "nested"]);
        assert.deepEqual(second, messages);
        inOrder("one shown", "one ready");

        await call("Close");
        await page.sleep(50);
        assert.deepEqual(windowEvents, ["WindowRuntimeReady", "WindowClosing"]);

        // Without a window, calls still work and can be cancelled, and a new one takes over.
        const waiting = call("Wait");
        await page.sleep(50);
        waiting.cancel();
        await assert.rejects(waiting);
        await page.sleep(50);
        position("call cancelled");
        await call("Open", "two");
        await page.sleep(50);
        position("two shown");
        position("two ready");
        assert.equal(document.title, "two");
        assert.doesNotMatch(output.join("\n"), /not allowed/);
    },
    // The application closes its only window before the frontend loads, and makes one later.
    async "ready without a window"() {
        await start();
        await page.sleep(500);
        runtime = await page.loadRuntime();
        await page.sleep(50);
        assert.ok(!reports.includes("one ready"));
        await call("Open", "two");
        await page.sleep(50);
        position("two ready");
    },
    async "quit can be refused"() {
        await start();
        runtime = await page.loadRuntime();
        runtime.Events.On("message", ({ data }) => messages.push(data));
        await call("Call");
        await runtime.Application.Quit();
        await call("Call");
        position("asked to quit");
        assert.ok(!reports.includes("shutdown hook"));

        await call("AllowQuit");
        runtime.Application.Quit().catch(() => {});
        await page.sleep(200);
        inOrder("shutdown hook", "first service stopped", ended);
        assert.ok(!messages.includes("after the end"));
    },
    async "fail while starting"() {
        await start();
        await page.sleep(500);
        inOrder("first service stopped", ended);
        assert.ok(!reports.includes("started"));
    },
    async "quit while starting"() {
        await start();
        await page.sleep(500);
        inOrder("shutdown hook", "first service stopped", ended);
        assert.ok(!reports.includes("started"));
        window.wails.invoke("ignored"); // throws if the page still calls Go
    },
    async "exit code"() {
        await start();
        runtime = await page.loadRuntime();
        await call("Call");
        await assert.rejects(call("Exit"), /ended with exit code 3/);
    },
};

const [name] = process.argv.slice(2);
if (!name) {
    for (const each of Object.keys(scenarios)) {
        const { status } = spawnSync(process.execPath, [fileURLToPath(import.meta.url), each], {
            stdio: "inherit",
            timeout: 30_000,
        });
        if (status !== 0) process.exit(1);
    }
    process.exit(0);
}

globalThis.scenario = name;
const { log } = console;
console.log = console.warn = console.error = (...args) => output.push(args.join(" "));
page = await import("./page.mjs");
try {
    await scenarios[name]();
    log("ok", name);
    process.exit(0);
} catch (error) {
    log("FAILED", name, error, reports, messages, output);
    process.exit(1);
}
