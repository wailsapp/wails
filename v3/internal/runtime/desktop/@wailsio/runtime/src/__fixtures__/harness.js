// Installs the DOM shim plus a recording transport, then lets a test import the
// runtime fresh. Runtime modules do their setup at import time, so every test
// must call install() *before* `await import(...)`.
import { vi } from "vitest";
import * as dom from "./dom.js";

export function json(value, init = {}) {
    return new Response(JSON.stringify(value), {
        ...init,
        headers: { "Content-Type": "application/json", ...init.headers },
    });
}

export function text(value, init = {}) {
    return new Response(value, { ...init, headers: { "Content-Type": "text/plain", ...init.headers } });
}

/**
 * @param bridge  which native message channel the page exposes:
 *                "webview2" | "webkit" | "android" | "none"
 */
const installed = [];

export function install({ bridge = "webview2", readyState, wails, setup, respond } = {}) {
    vi.resetModules();

    const window = dom.createWindow();
    installed.push(window);
    const document = dom.createDocument({ readyState });
    const messages = [];
    const post = function (message) { messages.push(message); };
    if (bridge === "webview2") window.chrome = { webview: { postMessage: post } };
    if (bridge === "webkit") window.webkit = { messageHandlers: { external: { postMessage: post } } };
    if (bridge === "android") window.wails = { invoke: post };
    if (wails) window._wails = wails;
    setup?.(window, document);

    const requests = [];
    const fetch = vi.fn(async (url, init = {}) => {
        const request = { url: String(url), method: init.method, headers: init.headers };
        if (typeof init.body === "string") request.body = JSON.parse(init.body);
        else if (init.body !== undefined) request.body = init.body;
        requests.push(request);
        return respond ? respond(request, init) : json(null);
    });

    // Deterministic but never constant: calls.ts loops until an id is unused.
    let seed = 0;
    vi.stubGlobal("crypto", {
        getRandomValues(bytes) {
            seed++;
            for (let i = 0; i < bytes.length; i++) bytes[i] = (seed + i) & 63;
            return bytes;
        },
    });

    const globals = {
        window,
        document,
        fetch,
        navigator: { userAgent: "Wails test" },
        Node: dom.Node,
        Element: dom.Element,
        HTMLElement: dom.HTMLElement,
        HTMLInputElement: dom.HTMLInputElement,
        HTMLTextAreaElement: dom.HTMLTextAreaElement,
        MouseEvent: dom.MouseEvent,
    };
    for (const [key, value] of Object.entries(globals)) vi.stubGlobal(key, value);

    return { window, document, messages, requests, fetch };
}

export function uninstall() {
    // drag.ts starts an interval that must not outlive the stubbed window.
    for (const window of installed.splice(0)) window.intervals.forEach((id) => clearInterval(id));
    vi.useRealTimers();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
}

const ID_KEYS = new Set(["call-id", "clientId", "x-wails-client-id", "x-wails-chunk-id"]);

/**
 * Replace generated ids with placeholders, so snapshots do not depend on how
 * many ids were drawn earlier. Equal ids get equal placeholders.
 */
export function stableIds(value) {
    const seen = new Map();
    const walk = (v, key) => {
        if (ID_KEYS.has(key)) {
            if (typeof v !== "string" || v.length !== 21) throw new Error(`bad ${key}: ${v}`);
            if (!seen.has(v)) seen.set(v, `<id ${seen.size + 1}>`);
            return seen.get(v);
        }
        if (Array.isArray(v)) return v.map((item) => walk(item));
        if (v && Object.getPrototypeOf(v) === Object.prototype) {
            return Object.fromEntries(Object.entries(v).map(([k, item]) => [k, walk(item, k)]));
        }
        return v;
    };
    return walk(value);
}

/** Let queued promise callbacks run. */
export function flush() {
    return new Promise((resolve) => setImmediate(resolve));
}
