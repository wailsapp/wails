// A minimal page for Node, just enough for wasm_exec.js, wails_wasm.js and the frontend
// runtime. Needs the files that examples/wasm/build-web.sh makes.
import { rmSync } from "node:fs";
import { copyFile, readFile } from "node:fs/promises";
import vm from "node:vm";

const dist = new URL("../../examples/wasm/dist/", import.meta.url);
const read = async (name) => String(await readFile(new URL(name, dist)));
export const sleep = (milliseconds) => new Promise((resolve) => setTimeout(resolve, milliseconds));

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
let app = null;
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
    // Only the module exists. The runtime also asks for an optional script.
    fetch: async (url) =>
        String(url) === "http://localhost/app.wasm"
            ? new Response(await readFile(new URL(app.module, dist)), {
                  headers: { "Content-Type": app.contentType },
              })
            : new Response(null, { status: 404 }),
});

export async function startGo(module = "app.wasm", contentType = "application/wasm") {
    app = { module, contentType };
    vm.runInThisContext(await read("wasm_exec.js"));
    vm.runInThisContext(await read("wails_wasm.js"));
}

export async function loadRuntime() {
    // Node needs the .mjs to load it as a module.
    const runtime = new URL(`wails/runtime-${process.pid}.mjs`, dist);
    await copyFile(new URL("wails/runtime.js", dist), runtime);
    try {
        return await import(runtime);
    } finally {
        rmSync(runtime); // waiting here would let events pass before the caller can listen
    }
}
