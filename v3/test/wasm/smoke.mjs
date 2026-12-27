// Runs examples/wasm in Node with a minimal page, to check Go, wails_wasm.js and the
// frontend runtime together. Build the example first:
//
//   ../../examples/wasm/build-web.sh && node smoke.mjs [content type of app.wasm]
import assert from "node:assert/strict";
import { loadRuntime, sleep, startGo } from "./page.mjs";

const output = [];
const log = console.log;
console.log = (...args) => output.push(args.join(" "));
console.error = console.log; // some failures are expected
setTimeout(() => {
    log("timeout");
    process.exit(1);
}, 30_000);

await startGo("app.wasm", process.argv[2]);
const { Application, Call, Events } = await loadRuntime();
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
