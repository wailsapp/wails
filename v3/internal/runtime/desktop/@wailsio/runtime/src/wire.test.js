// Wire contract between the runtime APIs and Go: which URL, headers, object id,
// method id and arguments each call produces. The Go message processors decode
// exactly these, so a snapshot diff here is a protocol change.
import { afterEach, describe, expect, it, vi } from "vitest";
import { flush, install, json, stableIds, text, uninstall } from "./__fixtures__/harness.js";

vi.setConfig({ testTimeout: 5000 });
afterEach(uninstall);

/** Every function exported by a namespace, with representative arguments. */
const namespaces = {
    Application: { Hide: [], Show: [], Quit: [] },
    Browser: { OpenURL: ["https://wails.io/x?y=1"] },
    Clipboard: { SetText: ["hello"], Text: [] },
    Dialogs: {
        Info: [{ Title: "t", Message: "m", Buttons: [{ Label: "OK", IsDefault: true }] }],
        Warning: [{ Title: "t" }],
        Error: [{ Title: "t" }],
        Question: [{ Title: "t", Detached: true }],
        OpenFile: [{ CanChooseFiles: true, Filters: [{ DisplayName: "Images", Pattern: "*.png" }] }],
        SaveFile: [{ Filename: "a.txt" }],
    },
    Screens: { GetAll: [], GetPrimary: [], GetCurrent: [], GetByID: ["screen-1"], GetByIndex: [2] },
    System: { IsDarkMode: [], Environment: [], Capabilities: [] },
    "IOS.Haptics": { Impact: ["heavy"] },
    "IOS.Device": { Info: [] },
    "Android.Haptics": { Vibrate: [250] },
    "Android.Device": { Info: [] },
    "Android.Toast": { Show: ["hi"] },
};

/** System functions that never reach the transport. */
const localSystem = [
    "invoke", "IsWindows", "IsLinux", "IsMac", "IsIOS", "IsAndroid", "IsMobile",
    "IsDesktop", "IsAMD64", "IsARM", "IsARM64", "IsDebug",
];

const windowArgs = {
    SetPosition: [10, 20],
    SetAlwaysOnTop: [true],
    SetBackgroundColour: [1, 2, 3, 4],
    SetFrameless: [true],
    SetFullscreenButtonEnabled: [false],
    SetMaxSize: [1920, 1080],
    SetMinSize: [320, 200],
    SetRelativePosition: [5, 6],
    SetResizable: [false],
    SetSize: [640, 480],
    SetTitle: ["Title"],
    SetZoom: [1.5],
    SetScreen: ["screen-2"],
};

const wire = (request) => ({ object: request.body.object, method: request.body.method, args: request.body.args });
const resolvePath = (root, path) => path.split(".").reduce((o, k) => o[k], root);

describe("wire messages", () => {
    it("envelope: URL, verb and headers", async () => {
        const env = install();
        const { Application, clientId } = await import("./index");
        env.requests.length = 0;
        await Application.Quit();
        expect(env.requests).toEqual([{
            url: "http://wails.localhost/wails/runtime",
            method: "POST",
            headers: { "x-wails-client-id": clientId, "Content-Type": "application/json" },
            body: { object: 2, method: 2 },
        }]);
    });

    it.each(Object.keys(namespaces))("%s", async (path) => {
        const env = install();
        const api = resolvePath(await import("./index"), path);
        const sent = {};
        for (const [name, args] of Object.entries(namespaces[path])) {
            env.requests.length = 0;
            await api[name](...args);
            expect(env.requests).toHaveLength(1);
            sent[name] = wire(env.requests[0]);
        }
        expect(sent).toMatchSnapshot();
    });

    it("covers every function of every namespace", async () => {
        install();
        const runtime = await import("./index");
        const functions = (o, prefix) => Object.entries(o).flatMap(([k, v]) =>
            typeof v === "function" ? [`${prefix}.${k}`]
                : prefix === "IOS" || prefix === "Android" ? functions(v, `${prefix}.${k}`) : []);
        const actual = ["Application", "Browser", "Clipboard", "Dialogs", "Screens", "System", "IOS", "Android"]
            .flatMap((ns) => functions(runtime[ns], ns)).sort();
        const exercised = [
            ...Object.entries(namespaces).flatMap(([ns, fns]) => Object.keys(fns).map((fn) => `${ns}.${fn}`)),
            ...localSystem.map((fn) => `System.${fn}`),
        ].sort();
        expect(actual).toEqual(exercised);
    });

    it("default arguments", async () => {
        const env = install();
        const { IOS, Android, Events } = await import("./index");
        env.requests.length = 0;
        await IOS.Haptics.Impact();
        await Android.Haptics.Vibrate();
        await Events.Emit("no-data");
        expect(env.requests.map(wire)).toMatchSnapshot();
    });

    it("OpenURL stringifies URL objects", async () => {
        const env = install();
        const { Browser } = await import("./index");
        env.requests.length = 0;
        await Browser.OpenURL(new URL("https://wails.io"));
        expect(env.requests[0].body.args).toEqual({ url: "https://wails.io/" });
    });

    it("every Window method, on this window and on a named one", async () => {
        const env = install();
        const { Window } = await import("./index");
        const methods = Object.keys(Window).filter((k) => typeof Window[k] === "function")
            .filter((k) => k !== "Get" && k !== "HandlePlatformFileDrop").sort();
        const sent = {};
        for (const name of methods) {
            env.requests.length = 0;
            await Window[name](...(windowArgs[name] ?? []));
            await Window.Get("other")[name](...(windowArgs[name] ?? []));
            const [own, named] = env.requests;
            expect(own.headers).not.toHaveProperty("x-wails-window-name");
            expect(named.headers["x-wails-window-name"]).toBe("other");
            expect(named.body).toEqual(own.body);
            sent[name] = wire(own);
        }
        expect(sent).toMatchSnapshot();
    });

    it("Window methods stay bound when detached", async () => {
        const env = install();
        const { Window } = await import("./index");
        env.requests.length = 0;
        const { Show } = Window.Get("detached");
        await Show();
        expect(env.requests[0].headers["x-wails-window-name"]).toBe("detached");
    });

    it("binding calls by name and by id", async () => {
        const env = install();
        const { Call } = await import("./index");
        env.requests.length = 0;
        await Call.ByName("main.Greet.Hello", "world", 2);
        await Call.ByID(1234567, { a: 1 });
        await Call.ByID(1);
        await Call.Call({ methodName: "x.y", args: [] });
        expect(stableIds(env.requests.map(wire))).toMatchSnapshot();
    });

    it("Events.Emit", async () => {
        const env = install();
        const { Events } = await import("./index");
        env.requests.length = 0;
        await Events.Emit("custom", { n: 1 });
        await Events.Emit("zero", 0);
        await Events.Emit("undef", undefined);
        expect(env.requests.map(wire)).toMatchSnapshot();
    });
});

describe("responses", () => {
    async function answer(response) {
        install({ bridge: "none", respond: () => response() });
        vi.spyOn(console, "warn").mockImplementation(() => {});
        return import("./runtime");
    }

    it("parses JSON and returns other content as text", async () => {
        let runtime = await answer(() => json({ a: [1] }));
        await expect(runtime.newRuntimeCaller(0)(0)).resolves.toEqual({ a: [1] });
        runtime = await answer(() => text("plain"));
        await expect(runtime.newRuntimeCaller(0)(0)).resolves.toBe("plain");
        runtime = await answer(() => new Response(null));
        await expect(runtime.newRuntimeCaller(0)(0)).resolves.toBe("");
    });

    it.each(["ReferenceError", "TypeError", "RuntimeError", "Other"])("maps kind %s to an error", async (kind) => {
        const runtime = await answer(() => json({ kind, message: "boom", cause: { code: 7 } }, { status: 422 }));
        const error = await runtime.newRuntimeCaller(0)(0).catch((e) => e);
        expect({ name: error.name, message: error.message, cause: error.cause }).toMatchSnapshot();
        expect(error instanceof runtime.RuntimeError).toBe(kind === "RuntimeError");
    });

    // CURRENT behaviour: the `?? []` in OpenFile applies to the promise, not its
    // result, so a null reply reaches the caller as null.
    it("OpenFile resolves a null reply as null", async () => {
        install();
        const Dialogs = await import("./dialogs");
        await expect(Dialogs.OpenFile({ AllowsMultipleSelection: true })).resolves.toBeNull();
    });

    it("uses the body text for a non-JSON failure", async () => {
        const runtime = await answer(() => text("nope", { status: 500 }));
        await expect(runtime.newRuntimeCaller(0)(0)).rejects.toThrow(new Error("nope"));
    });
});

describe("large payloads are chunked", () => {
    const LIMIT = 512 * 1024;

    it("splits the UTF-8 body and repeats the headers on each chunk", async () => {
        const bodies = [];
        const env = install({
            respond: (request) => {
                bodies.push(request.body);
                return text("done");
            },
        });
        const { newRuntimeCaller } = await import("./runtime");
        // The fake fetch only JSON-parses string bodies; chunks are bytes.
        const payload = "é".repeat(LIMIT) + "\u{1F600}";
        await expect(newRuntimeCaller(6, "w")(34, { title: payload })).resolves.toBe("done");

        expect(stableIds(env.requests.map(({ headers, body }) => ({ headers, bytes: body.byteLength })))).toMatchSnapshot();
        const joined = new Uint8Array(bodies.reduce((n, b) => n + b.byteLength, 0));
        bodies.reduce((offset, b) => (joined.set(b, offset), offset + b.byteLength), 0);
        expect(JSON.parse(new TextDecoder().decode(joined))).toEqual({ object: 6, method: 34, args: { title: payload } });
    });

    it("stops at the first rejected chunk", async () => {
        const env = install({ respond: () => text("too big", { status: 413 }) });
        const { newRuntimeCaller } = await import("./runtime");
        await expect(newRuntimeCaller(0)(0, "x".repeat(LIMIT * 2))).rejects.toThrow("too big");
        expect(env.requests).toHaveLength(1);
    });

    it("sends a body at the threshold in one request", async () => {
        const env = install();
        const { newRuntimeCaller } = await import("./runtime");
        const overhead = JSON.stringify({ object: 0, method: 0, args: "" }).length;
        await newRuntimeCaller(0)(0, "x".repeat(LIMIT - overhead));
        expect(env.requests).toHaveLength(1);
        expect(env.requests[0].headers).not.toHaveProperty("x-wails-chunk-id");
    });
});

describe("custom transport", () => {
    it("replaces fetch and receives (object, method, windowName, args)", async () => {
        const env = install();
        const { setTransport, getTransport, Window, Application, Call } = await import("./index");
        env.requests.length = 0;
        const call = vi.fn(async () => "via-transport");
        const transport = { call };
        expect(getTransport()).toBeNull();
        setTransport(transport);
        expect(getTransport()).toBe(transport);
        await expect(Window.Get("w").SetTitle("t")).resolves.toBe("via-transport");
        await Application.Quit();
        await Call.ByID(5, 1);
        expect(stableIds(call.mock.calls)).toMatchSnapshot();
        expect(env.requests).toHaveLength(0);
        setTransport(null);
        await Application.Quit();
        expect(env.requests).toHaveLength(1);
    });
});

describe("Android JavascriptInterface transport", () => {
    async function android({ invokeAsync } = {}) {
        const payloads = [];
        const env = install({
            bridge: "none",
            setup: (window) => {
                window.wails = {
                    invoke() {},
                    invokeAsync: invokeAsync ?? ((id, payload) => payloads.push({ id, payload: JSON.parse(payload) })),
                };
            },
        });
        const runtime = await import("./runtime");
        const reply = (response, error = null, index = payloads.length - 1) =>
            env.window._wailsAndroidCallback(payloads[index].id, response, error);
        return { env, runtime, payloads, reply };
    }

    it("sends the envelope through the bridge instead of fetch", async () => {
        const { env, runtime, payloads, reply } = await android();
        const first = runtime.newRuntimeCaller(12, "main")(2, { message: "hi" });
        reply(JSON.stringify({ ok: true, data: { a: 1 } }));
        await expect(first).resolves.toEqual({ a: 1 });
        const second = runtime.newRuntimeCaller(1)(1);
        reply(JSON.stringify({ ok: true, text: "clip" }));
        await expect(second).resolves.toBe("clip");
        expect(payloads.map((p) => p.payload.clientId)).toEqual([runtime.clientId, runtime.clientId]);
        expect(stableIds(payloads.map((p) => p.payload))).toMatchSnapshot();
        expect(env.fetch).not.toHaveBeenCalled();
    });

    it.each([
        ["bridge error", null, "bridge down", "bridge down"],
        ["error envelope", '{"ok":false,"error":"bad"}', null, "bad"],
        ["envelope without message", '{"ok":false}', null, "unknown runtime call error"],
        ["null response", null, null, "unknown runtime call error"],
    ])("rejects on %s", async (_, response, error, message) => {
        const { runtime, reply } = await android();
        const pending = runtime.newRuntimeCaller(0)(0);
        reply(response, error);
        await expect(pending).rejects.toThrow(message);
    });

    it("rejects malformed JSON, and ignores unknown or repeated callback ids", async () => {
        const { env, runtime, reply } = await android();
        const pending = runtime.newRuntimeCaller(0)(0);
        env.window._wailsAndroidCallback("unknown", "{}", null);
        reply("{not json");
        await expect(pending).rejects.toBeInstanceOf(SyntaxError);
        expect(() => reply("{}")).not.toThrow();
    });

    it("rejects when the bridge throws synchronously", async () => {
        const { runtime } = await android({ invokeAsync: () => { throw new Error("gone"); } });
        await expect(runtime.newRuntimeCaller(0)(0)).rejects.toThrow("gone");
        await flush();
    });
});
