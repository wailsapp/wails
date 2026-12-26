// Runs examples/wasm in Node with a minimal page, to check what the browser build needs
// from Go and from wails_wasm.js. Build the example first:
//
//   ../../examples/wasm/build-web.sh && node smoke.mjs
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import vm from "node:vm";

const dist = new URL("../../examples/wasm/dist/", import.meta.url);
const read = (name) => readFile(new URL(name, dist));

const page = new EventTarget();
page._wails = {};
page.innerWidth = 800;
page.innerHeight = 600;
const stored = new Map();
globalThis.window = page;
globalThis.document = {
    title: "",
    hasFocus: () => true,
    currentScript: { src: "http://localhost/wails_wasm.js", dataset: {} },
};
globalThis.localStorage = {
    setItem: (key, value) => stored.set(key, value),
    getItem: (key) => stored.get(key) ?? null,
};
globalThis.fetch = async (url) =>
    new Response(await read(url.pathname.slice(1)), {
        headers: { "Content-Type": globalThis.contentType },
    });
globalThis.contentType = process.argv[2] ?? "application/wasm";

const answers = new Map();
page._wailsAndroidCallback = (id, response, error) => {
    answers.get(id)(error ? { ok: false, error } : JSON.parse(response));
};
let nextID = 0;
function runtimeCall(object, method, args) {
    const id = String(nextID++);
    return new Promise((resolve) => {
        answers.set(id, resolve);
        page.wails.invokeAsync(id, JSON.stringify({ object, method, args }));
    });
}
const call = (name, ...args) =>
    runtimeCall(0, 0, { "call-id": `call-${nextID}`, methodName: `main.GreetService.${name}`, args });

vm.runInThisContext(String(await read("wasm_exec.js")));
vm.runInThisContext(String(await read("wails_wasm.js")));
globalThis._wailsWasm = page._wailsWasm;

// Go has not started yet, so all of this waits.
page.wails.invoke("wails:runtime:ready");
const early = call("Greet", "early");
const events = [];

assert.deepEqual(await early, { ok: true, text: "Hello early!" });
assert.equal(page._wails.environment.OS, "js");

// The event of the first call waited for the runtime.
page._wails.dispatchWailsEvent = (event) => {
    events.push(event.data.name);
    if (event.data.name === "throws") throw new Error("expected: a listener failed");
};
await call("Greet", "throws");
await call("Greet", "after");
assert.deepEqual(events, ["early", "throws", "after"]);

const failed = await call("Greet", "");
assert.equal(failed.ok, false);
assert.match(failed.error, /please enter a name/);

assert.deepEqual(await call("Recall"), { ok: true, text: "" });
await call("Remember", "Ada");
assert.deepEqual(await call("Recall"), { ok: true, text: "Ada" });

assert.equal(document.title, "WebAssembly");

// Calls fail, rather than wait forever, once the application has ended.
const ended = new Promise((resolve) => page.addEventListener("wails:wasm:failed", resolve));
void runtimeCall(2, 2); // Application.Quit
await ended;
const late = await call("Greet", "late");
assert.equal(late.ok, false);
assert.match(late.error, /not running/);

console.log("ok");
process.exit(0);
