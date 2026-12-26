// Runs examples/wasm in Node with a minimal page, to check Go, wails_wasm.js and the
// frontend runtime together. Build the example first:
//
//   ../../examples/wasm/build-web.sh && node smoke.mjs [content type of app.wasm]
import assert from "node:assert/strict";
import { copyFile, readFile } from "node:fs/promises";
import vm from "node:vm";

const dist = new URL("../../examples/wasm/dist/", import.meta.url);
const read = async (name) => String(await readFile(new URL(name, dist)));
const contentType = process.argv[2] ?? "application/wasm";
const sleep = (milliseconds) => new Promise((resolve) => setTimeout(resolve, milliseconds));

const document = Object.assign(new EventTarget(), {
    title: "",
    readyState: "complete",
    hasFocus: () => true,
    querySelectorAll: () => [],
    body: Object.assign(new EventTarget(), { querySelectorAll: () => [] }),
    documentElement: new EventTarget(),
    currentScript: { src: "http://localhost/wails_wasm.js", dataset: {} },
});
globalThis.navigator ??= {}; // Node 20 has none
const stored = new Map();
const events = new EventTarget();
Object.assign(globalThis, {
    window: globalThis,
    document,
    MouseEvent: class extends Event {},
    location: new URL("http://localhost/"),
    addEventListener: events.addEventListener.bind(events),
    removeEventListener: events.removeEventListener.bind(events),
    dispatchEvent: events.dispatchEvent.bind(events),
    localStorage: {
        setItem: (key, value) => stored.set(key, value),
        getItem: (key) => stored.get(key) ?? null,
    },
    // Only app.wasm exists. The runtime also asks for an optional script.
    fetch: async (url) =>
        String(url) === "http://localhost/app.wasm"
            ? new Response(await readFile(new URL("app.wasm", dist)), {
                  headers: { "Content-Type": contentType },
              })
            : new Response(null, { status: 404 }),
});
const output = [];
const log = console.log;
console.log = (...args) => output.push(args.join(" "));
console.error = console.log; // some failures are expected
setTimeout(() => {
    log("timeout");
    process.exit(1);
}, 30_000);

vm.runInThisContext(await read("wasm_exec.js"));
vm.runInThisContext(await read("wails_wasm.js"));
// Node needs the .mjs to load it as a module.
const runtime = new URL("wails/runtime.mjs", dist);
await copyFile(new URL("wails/runtime.js", dist), runtime);
const { Application, Call, Events } = await import(runtime);
const call = (method, ...args) => Call.ByName(`main.GreetService.${method}`, ...args);

const greeted = [];
Events.On("greeted", (event) => {
    greeted.push(event.data.name);
    if (event.data.name === "throws") throw new Error("expected: a listener failed");
});

// Go has not started yet, so this waits.
assert.equal(window._wails.environment, undefined);
assert.equal(await call("Greet", "early"), "Hello early!");
assert.equal(window._wails.environment.OS, "js");
await sleep(50);
assert.deepEqual(greeted, ["early"]);

await call("Greet", "throws");
await call("Greet", "after");
await sleep(50);
assert.deepEqual(greeted, ["early", "throws", "after"]);

await assert.rejects(call("Greet", ""), /please enter a name/);
assert.equal(await call("Recall"), "");
await call("Remember", "Ada");
assert.equal(await call("Recall"), "Ada");
assert.equal(document.title, "WebAssembly");

// When the application ends, its shutdown hooks finish, and no call waits forever.
const ended = new Promise((resolve) => addEventListener("wails:wasm:failed", resolve));
const running = assert.rejects(call("Wait", 60_000), /not running/);
await sleep(50);
Application.Quit().catch(() => {});
await ended;
assert.match(output.join("\n"), /saved/);
await running;
await assert.rejects(call("Greet", "late"), /not running/);

log("ok");
process.exit(0);
