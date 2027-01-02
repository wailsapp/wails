// Runs examples/wasm in Node with a minimal page, to check Go, wails_wasm.js and the
// frontend runtime together. Build the example first:
//
//   ../../examples/wasm/build-web.sh && node smoke.mjs [content type of app.wasm]
import assert from "node:assert/strict";
import { loadRuntime, page, sleep, startGo } from "./page.mjs";

const output = [];
const log = console.log;
console.log = (...args) => output.push(args.join(" "));
console.error = console.log; // some failures are expected
setTimeout(() => {
    log("timeout", output);
    process.exit(1);
}, 30_000);
process.on("uncaughtException", (error) => {
    log("FAILED", error, output);
    process.exit(1);
});

await startGo("app.wasm", process.argv[2]);
const { Application, Call, Dialogs, Events, Screens, System } = await loadRuntime();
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

// Errors and empty results are the same as on the desktop.
await assert.rejects(call("Greet", ""), { message: "please enter a name" });
assert.deepEqual(await call("Remember", ""), {});
assert.equal(await call("Recall"), "");
await call("Remember", "Ada");
assert.equal(await call("Recall"), "Ada");
assert.equal(document.title, "WebAssembly");

page.blocksStorage = true;
await assert.rejects(call("Recall"), /storage is blocked/);
page.blocksStorage = false;
assert.equal(await call("Recall"), "Ada");

// What a page does not have gives an error instead of waiting forever.
for (const dialog of ["Info", "Warning", "Error", "Question", "OpenFile", "SaveFile"]) {
    await assert.rejects(Dialogs[dialog]({ Message: "?" }), /not available in the browser/);
}
await assert.rejects(Screens.GetAll(), /not available in the browser/);
await assert.rejects(Screens.GetPrimary(), /not available in the browser/);
assert.ok(!System.IsAndroid() && !System.IsMobile() && !System.IsDesktop());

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
