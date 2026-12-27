// Checks that an application in the browser starts, runs and ends as on other platforms.
// Build first, in v3:
//
//   ./examples/wasm/build-web.sh
//   GOOS=js GOARCH=wasm go build -o examples/wasm/dist/lifecycle.wasm ./test/wasm/lifecycle
//
// node lifecycle.mjs [scenario]
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";

const reports = [];
const messages = [];
const output = [];
let page, runtime;
let evaluated = 0;
let darkMode = null;
const call = (method, ...args) => runtime.Call.ByName(`main.First.${method}`, ...args);
const reported = (what) => page.until(() => reports.includes(what), what);
const position = (what) => {
    const found = reports.filter((report) => report === what).length;
    assert.equal(found, 1, `"${what}" is there ${found} times in: ${reports.join(", ")}`);
    return reports.indexOf(what);
};
const inOrder = (...all) => assert.deepEqual(all, [...all].sort((a, b) => position(a) - position(b)));
const failed = (what) => `failed: The application is not running: ${what}`;
const ended = failed("it has ended");
const failedToStart = (service, what) => failed(`it could not start: error starting service '${service}': ${what}`);

async function start(module = "lifecycle.wasm") {
    globalThis.report = (what) => reports.push(what);
    // As with a Content-Security-Policy that has no 'unsafe-eval'.
    globalThis.eval = () => {
        evaluated++;
        throw new EvalError("not allowed");
    };
    darkMode = Object.assign(new EventTarget(), { matches: false });
    globalThis.matchMedia = () => darkMode;
    addEventListener("wails:wasm:failed", (event) => reports.push(`failed: ${event.detail}`));
    await page.startGo(module);
}

const scenarios = {
    // The page calls before Go runs.
    async "calls wait for the start"() {
        await start();
        runtime = await page.loadRuntime();
        await call("Call");
        await reported("one ready"); // this message waits as well
        inOrder("started", "call");
    },
    // The runtime loads after Go runs.
    async "events and windows"() {
        await start();
        await reported("started");
        await page.sleep(100); // both events are out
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
        await page.until(() => messages.length === 3, "messages");
        await reported("one ready");
        assert.deepEqual(messages, ["early 1", "early 2", "nested"]);
        assert.deepEqual(second, messages);
        inOrder("one shown", "one ready");

        // The next window takes over when the first one closes.
        await call("Open", "two");
        await call("Script", "two", "for a window that was not shown");
        await page.sleep(50);
        assert.ok(!reports.includes("two shown"));
        await call("Close");
        await reported("two ready");
        inOrder("two shown", "two ready");
        assert.equal(document.title, "two");
        await page.sleep(50);
        assert.deepEqual(windowEvents, ["WindowRuntimeReady", "WindowClosing", "WindowRuntimeReady"]);
        assert.equal(evaluated, 0);

        // Without a window, calls still work and can be cancelled, and a new one takes over.
        await call("Close");
        await page.sleep(50);
        const waiting = call("Wait");
        await page.sleep(50);
        waiting.cancel();
        await assert.rejects(waiting);
        await reported("call cancelled");
        await call("Open", "three");
        await reported("three ready");
        position("three shown");
        assert.equal(document.title, "three");
    },
    // The application closes its only window before the frontend loads, and makes one later.
    async "ready without a window"() {
        await start();
        await reported("no window");
        runtime = await page.loadRuntime();
        await page.sleep(100);
        assert.ok(!reports.includes("one ready"));
        await call("Open", "two");
        await reported("two ready");
    },
    async "events and messages from the page"() {
        await start();
        runtime = await page.loadRuntime();
        const echoed = [];
        runtime.Events.On("hello", () => echoed.push("hello"));
        await runtime.Events.Emit("hello"); // waits for the start
        await reported("hello from " + (await runtime.Window.Name()));
        await page.sleep(50);
        assert.deepEqual(echoed, ["hello"]);

        runtime.System.invoke("text");
        await reported("raw text from http://localhost");
        darkMode.matches = true;
        darkMode.dispatchEvent(new Event("change"));
        await reported("dark true");
    },
    async "custom transport"() {
        await start();
        runtime = await page.loadRuntime();
        runtime.Events.On("message", ({ data }) => messages.push(data));
        await call("Emit", "hello");
        await page.until(() => messages.includes("hello"), "the event");
        assert.ok(reports.includes("transport message"));
    },
    async "links"() {
        const opened = [];
        globalThis.open = (url) => opened.push(url) && {};
        await start();
        runtime = await page.loadRuntime();
        for (const url of ["javascript:alert(1)", " JAVA\nscript:alert(1)", "data:text/html,x"]) {
            assert.match(await call("OpenURL", url), /cannot open a (javascript|data): URL/);
        }
        assert.match(await call("OpenFile", "/etc/passwd"), /cannot be opened/);
        assert.deepEqual(opened, []);
        await call("OpenURL", "https://wails.io");
        assert.deepEqual(opened, ["https://wails.io"]);
    },
    async "quit can be refused"() {
        await start();
        runtime = await page.loadRuntime();
        runtime.Events.On("message", ({ data }) => messages.push(data));
        await call("Call");
        await runtime.Application.Quit();
        await call("Emit", "still here");
        position("asked to quit");
        assert.ok(!reports.includes("shutdown hook"));

        await call("AllowQuit");
        runtime.Application.Quit().catch(() => {});
        await reported(ended);
        await page.sleep(100);
        inOrder("shutdown hook", "first service stopped", ended);
        assert.ok(!messages.includes("after the end"));
        runtime.System.invoke("ignored");
        await assert.rejects(call("Call"), /it has ended/);
        assert.equal(reports.filter((report) => report === "call").length, 1);
        assert.deepEqual(output, [`[wails] ${window._wailsWasm.failure}`]);
    },
    // main goes on after these two, so the page only knows if Run tells it.
    async "fail while starting"() {
        await start();
        runtime = await page.loadRuntime();
        await assert.rejects(call("Call"), /it could not start/);
        inOrder("first service stopped", failedToStart("main.Second", "expected: a service failed"));
        assert.ok(!reports.includes("started") && !reports.includes("call"));
    },
    async "fail at once"() {
        await start();
        runtime = await page.loadRuntime();
        await assert.rejects(call("Call"), /it could not start/);
        position(failedToStart("main.First", "expected: the first service failed"));
        assert.ok(!reports.includes("first service stopped"));
    },
    async "panic while starting"() {
        await start();
        runtime = await page.loadRuntime();
        await assert.rejects(call("Call"), /not running/);
        assert.match(reports.at(-1), /exit code 2|crashed/); // TinyGo has no exit code
    },
    async "quit while starting"() {
        await start();
        runtime = await page.loadRuntime();
        await assert.rejects(call("Call"), /it has ended/);
        await page.sleep(100);
        inOrder("asked to quit", "shutdown hook", "first service stopped", ended);
        assert.ok(!reports.includes("started") && !reports.includes("call"));
    },
    async "module is missing"() {
        await start(null);
        runtime = await page.loadRuntime();
        await assert.rejects(call("Call"), /HTTP 404/);
        await page.sleep(50);
        assert.equal(reports.length, 1);
        assert.equal(reports[0], `failed: ${window._wailsWasm.failure}`);
    },
    async "exit code"() {
        await start();
        runtime = await page.loadRuntime();
        await call("Call");
        await assert.rejects(call("Exit"), /ended with exit code 3/);
    },
    // Go ends while the calls that waited for it are on their way.
    async "exit with calls waiting"() {
        await start();
        runtime = await page.loadRuntime();
        const calls = ["Exit", "Call", "Call", "Call"].map((method) => call(method));
        for (const { reason } of await Promise.allSettled(calls)) {
            assert.match(reason.message, /ended with exit code 3/);
        }
    },
    async "crash"() {
        await start();
        runtime = await page.loadRuntime();
        const waiting = call("Wait");
        call("Panic").catch(() => {});
        await assert.rejects(waiting, /exit code 2|crashed/);
        await assert.rejects(call("Call"), /not running/);
    },
};

const [name] = process.argv.slice(2);
if (!name) {
    for (const each of Object.keys(scenarios)) {
        const { status, signal } = spawnSync(process.execPath, [fileURLToPath(import.meta.url), each], {
            stdio: "inherit",
            timeout: 30_000,
        });
        if (status !== 0) {
            console.log("FAILED", each, signal ?? `status ${status}`);
            process.exit(1);
        }
    }
    process.exit(0);
}

globalThis.scenario = name;
const { log } = console;
console.log = console.warn = console.error = (...args) => output.push(args.join(" "));
page = await import("./page.mjs");
const finish = (error) => {
    if (error) log("FAILED", name, error, reports, messages, output);
    else log("ok", name);
    process.exit(error ? 1 : 0);
};
// A TinyGo crash also ends up here, as in the console of a browser.
process.on("uncaughtException", (error) => error instanceof WebAssembly.RuntimeError || finish(error));
try {
    await scenarios[name]();
    assert.equal(evaluated, 0, "Wails evaluated a script");
    finish();
} catch (error) {
    finish(error);
}
