/*
 * Starts a Wails application that was compiled with GOOS=js GOARCH=wasm.
 *
 *   <script src="wasm_exec.js"></script>
 *   <script src="wails_wasm.js" data-app="app.wasm"></script>
 *   <script type="module" src="your-frontend.js"></script>
 *
 * It must run before @wailsio/runtime loads, which looks for window.wails once. This
 * needs no other care: classic scripts always run before module scripts.
 *
 * The frontend can start before Go does. Calls and messages wait until Go connects,
 * and events until the runtime and the scripts that import it have loaded. Scripts that
 * add listeners after a top-level await can miss the first events.
 *
 * data-app is relative to this script, not to the page.
 */
(() => {
    const waiting = []; // calls and messages for Go, in the order the page made them
    const waitingEvents = [];
    const runningCalls = new Set();
    let runner = null; // the Go object of wasm_exec.js
    let go = null; // what Go passed to connect
    let failure = null;
    let sending = false;
    let listening = false; // whether the frontend has had the chance to add its listeners
    let delivering = false;
    const parsed = new Promise((resolve) => {
        if (document.readyState === "loading") {
            document.addEventListener("DOMContentLoaded", resolve, { once: true });
        } else {
            resolve();
        }
    });

    // An exception must neither end the application nor stop the queues.
    function guarded(work) {
        try {
            work();
        } catch (error) {
            console.error("[wails]", error);
        }
    }

    const answer = (id, response, error) =>
        guarded(() => window._wailsAndroidCallback(id, response, error));

    function call(id, payload) {
        runningCalls.add(id);
        go.call(payload, (response) => {
            if (runningCalls.delete(id)) {
                answer(id, response, null);
            }
        });
    }

    // Go can end during any of these. What is still waiting then is left for fail.
    function send() {
        if (sending) {
            return;
        }
        sending = true;
        while (go && !runner.exited && waiting.length > 0) {
            const { id, payload, message } = waiting.shift();
            guarded(() => (id === undefined ? go.message(message) : call(id, payload)));
        }
        sending = false;
    }

    function deliverEvents() {
        // A listener can cause another event, which has to wait for its turn.
        if (!listening || delivering) {
            return;
        }
        delivering = true;
        while (waitingEvents.length > 0) {
            const event = waitingEvents.shift();
            guarded(() => window._wails.dispatchWailsEvent(JSON.parse(event)));
        }
        delivering = false;
    }

    function fail(error) {
        if (failure) {
            return;
        }
        failure = `The application is not running: ${error?.message ?? error}`;
        go = null;
        window._wailsWasm.failure = failure; // for those that load after the event
        console.error("[wails]", failure);
        const calls = waiting.splice(0).filter(({ id }) => id !== undefined);
        const unanswered = [...runningCalls, ...calls.map(({ id }) => id)];
        runningCalls.clear();
        for (const id of unanswered) {
            answer(id, null, failure);
        }
        window.dispatchEvent(new CustomEvent("wails:wasm:failed", { detail: failure }));
    }

    window._wails = window._wails || {};
    window._wails.flags = window._wails.flags || {};

    // Used by @wailsio/runtime. The names are those of the Android bridge.
    window.wails = {
        ...window.wails,
        invokeAsync(id, payload) {
            if (failure) {
                // The runtime expects the answer after this returns.
                queueMicrotask(() => answer(id, null, failure));
                return;
            }
            waiting.push({ id, payload });
            send();
        },
        invoke(message) {
            if (message === "wails:runtime:ready") {
                // The runtime sends this while it loads, before those that import it run.
                parsed.then(() => setTimeout(() => {
                    listening = true;
                    deliverEvents();
                }));
            }
            if (!failure) {
                waiting.push({ message });
                send();
            }
        },
    };

    // Used by Go, see application_js.go.
    window._wailsWasm = {
        connect(functions) {
            window._wails.environment = functions.environment;
            window._wails.flags = functions.flags;
            window.dispatchEvent(new Event("wails:runtime-config-ready"));
            // A call can end Go, which must not happen while Go waits for this to return.
            queueMicrotask(() => {
                go = failure ? null : functions;
                send();
            });
        },
        disconnect(reason) {
            fail(reason);
        },
        dispatch(event) {
            if (failure) {
                return;
            }
            waitingEvents.push(event);
            deliverEvents();
        },
    };

    // A crash of a TinyGo module is a trap, which its wasm_exec.js does not report. This
    // passes run an instance with exports that do.
    function reportTraps(instance) {
        const exports = { ...instance.exports };
        for (const [name, value] of Object.entries(exports)) {
            if (typeof value !== "function") {
                continue;
            }
            exports[name] = (...args) => {
                try {
                    return value(...args);
                } catch (error) {
                    if (error instanceof WebAssembly.RuntimeError) {
                        fail(`it crashed: ${error.message}`);
                    }
                    throw error;
                }
            };
        }
        return new Proxy(instance, {
            get: (target, name) => (name === "exports" ? exports : Reflect.get(target, name)),
        });
    }

    async function start(script) {
        const url = new URL(script?.dataset.app || "app.wasm", script?.src || document.baseURI);
        runner = new Go();
        // Go's wasm_exec.js passes the exit code to this function, TinyGo's returns it from run.
        let exitCode = 0;
        const { exit } = runner;
        runner.exit = (code) => {
            exitCode = code;
            exit?.(code);
        };
        const response = await fetch(url);
        if (!response.ok) {
            throw new Error(`${url}: HTTP ${response.status}`);
        }
        // Streaming needs exactly this content type, without parameters. Not every host sends it.
        const type = response.headers.get("Content-Type")?.trim().toLowerCase();
        const { instance } = type === "application/wasm" && WebAssembly.instantiateStreaming
            ? await WebAssembly.instantiateStreaming(response, runner.importObject)
            : await WebAssembly.instantiate(await response.arrayBuffer(), runner.importObject);
        // Go reports its own crashes with an exit code.
        exitCode = (await runner.run(instance.exports.go_scheduler ? reportTraps(instance) : instance)) || exitCode;
        fail(exitCode ? `it ended with exit code ${exitCode}` : "it has ended");
    }

    start(document.currentScript).catch(fail);
})();
