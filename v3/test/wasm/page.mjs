// A minimal page for Node, just enough for wasm_exec.js, wails_wasm.js and the frontend
// runtime. Needs the files that examples/wasm/build-web.sh makes.
import { rmSync } from "node:fs";
import { copyFile, readFile } from "node:fs/promises";
import vm from "node:vm";

const dist = new URL("../../examples/wasm/dist/", import.meta.url);
const read = async (name) => String(await readFile(new URL(name, dist)));
export const sleep = (milliseconds) => new Promise((resolve) => setTimeout(resolve, milliseconds));
export async function until(condition, what) {
    for (const end = Date.now() + 15_000; !condition(); await sleep(10)) {
        if (Date.now() > end) throw new Error(`timeout: waiting for ${what ?? condition}`);
    }
}

const document = Object.assign(new EventTarget(), {
    title: "",
    readyState: "loading",
    hasFocus: () => true,
    querySelectorAll: () => [],
    body: Object.assign(new EventTarget(), { querySelectorAll: () => [] }),
    documentElement: new EventTarget(),
    currentScript: { src: "http://localhost/js/wails_wasm.js", dataset: { app: "go/app.wasm" } },
});
globalThis.navigator ??= {}; // Node 20 has none
const stored = new Map();
const events = new EventTarget();
let app = null;
export const page = { blocksStorage: false };
Object.assign(globalThis, {
    window: globalThis,
    document,
    MouseEvent: class extends Event {},
    location: new URL("http://localhost/"),
    addEventListener: events.addEventListener.bind(events),
    removeEventListener: events.removeEventListener.bind(events),
    dispatchEvent: events.dispatchEvent.bind(events),
    // Only the module exists. The runtime also asks for an optional script.
    fetch: async (url) =>
        String(url) === "http://localhost/js/go/app.wasm" && app.module
            ? new Response(await readFile(new URL(app.module, dist)), {
                  headers: { "Content-Type": app.contentType },
              })
            : new Response(null, { status: 404 }),
});
// A browser throws when the page reads the property, if the user blocks storage.
Object.defineProperty(globalThis, "localStorage", {
    configurable: true,
    get() {
        if (page.blocksStorage) throw new Error("expected: storage is blocked");
        return {
            setItem: (key, value) => stored.set(key, value),
            getItem: (key) => stored.get(key) ?? null,
        };
    },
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
        // A browser does this once the module scripts have run.
        document.readyState = "interactive";
        document.dispatchEvent(new Event("DOMContentLoaded"));
    }
}
