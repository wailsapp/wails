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
 * and events until the runtime and the scripts that import it have loaded.
 */
(() => {
    const waitingCalls = [];
    const waitingMessages = [];
    const waitingEvents = [];
    const runningCalls = new Set();
    let go = null; // what Go passed to connect
    let failure = null;
    let listening = false; // whether the frontend has had the chance to add its listeners
    let delivering = false;
    const parsed = new Promise((resolve) => {
        if (document.readyState === "loading") {
            document.addEventListener("DOMContentLoaded", resolve, { once: true });
        } else {
            resolve();
        }
    });

    // Go calls both of these. An exception in the frontend must not end the application.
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
        const unanswered = [...runningCalls, ...waitingCalls.splice(0).map(([id]) => id)];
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
            } else if (go) {
                call(id, payload);
            } else {
                waitingCalls.push([id, payload]);
            }
        },
        invoke(message) {
            if (message === "wails:runtime:ready") {
                // The runtime sends this while it loads, before those that import it run.
                parsed.then(() => setTimeout(() => {
                    listening = true;
                    deliverEvents();
                }));
            }
            if (go) {
                go.message(message);
            } else if (!failure) {
                waitingMessages.push(message);
            }
        },
    };

    // Used by Go, see application_js.go.
    window._wailsWasm = {
        connect(functions) {
            go = functions;
            window._wails.environment = functions.environment;
            window._wails.flags = functions.flags;
            window.dispatchEvent(new Event("wails:runtime-config-ready"));
            for (const message of waitingMessages.splice(0)) {
                go.message(message);
            }
            for (const [id, payload] of waitingCalls.splice(0)) {
                call(id, payload);
            }
        },
        disconnect() {
            fail("it has ended");
        },
        dispatch(event) {
            if (failure) {
                return;
            }
            waitingEvents.push(event);
            deliverEvents();
        },
    };

    async function start(script) {
        const url = new URL(script?.dataset.app || "app.wasm", script?.src || document.baseURI);
        const runner = new Go();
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
        // Streaming needs the right content type, which some hosts do not send.
        const isWasm = response.headers.get("Content-Type")?.startsWith("application/wasm");
        const { instance } = isWasm && WebAssembly.instantiateStreaming
            ? await WebAssembly.instantiateStreaming(response, runner.importObject)
            : await WebAssembly.instantiate(await response.arrayBuffer(), runner.importObject);
        exitCode = (await runner.run(instance)) || exitCode;
        fail(exitCode ? `it ended with exit code ${exitCode}` : "it has ended");
    }

    start(document.currentScript).catch(fail);
})();
