// Windows non-client region tracking (--wails-non-client-region).
import { afterEach, describe, expect, it, vi } from "vitest";
import { install, uninstall } from "./__fixtures__/harness.js";
import { element, makeEvent } from "./__fixtures__/dom.js";

afterEach(uninstall);
vi.setConfig({ testTimeout: 5000 });

let observers;

async function load({ wails, resizeObserver = true, readyState } = {}) {
    observers = {};
    const env = install({ wails, readyState });
    vi.stubGlobal("MutationObserver", class {
        constructor(callback) { observers.mutate = callback; }
        observe(target, options) { observers.observed = options; }
    });
    vi.stubGlobal("ResizeObserver", resizeObserver ? class {
        elements = new Set();
        constructor(callback) { observers.resize = this; this.callback = callback; }
        observe(el) { this.elements.add(el); }
        unobserve(el) { this.elements.delete(el); }
    } : undefined);
    env.window.visualViewport = new (env.window.constructor)();
    await import("./appregion");
    const prefix = "wails:non-client-region:";
    const sent = () => env.messages.map((m) => JSON.parse(m.slice(prefix.length)));
    const region = (kind, rect, parent = env.document.body, css = {}) => element("div", {
        css: { "--wails-non-client-region": kind, ...css },
        rect: { width: rect[2] - rect[0], height: rect[3] - rect[1], left: rect[0], top: rect[1], right: rect[2], bottom: rect[3] },
    }, parent);
    return { ...env, sent, region };
}

const windows = { environment: { OS: "windows" }, flags: { nonClientRegionTracking: true } };

describe("non-client regions", () => {
    it("reports outermost visible regions in physical pixels", async () => {
        const t = await load({ wails: windows });
        t.window.devicePixelRatio = 1.5;
        const caption = t.region(" Caption ", [0, 0, 101, 31]);
        t.region("caption", [1, 1, 50, 20], caption); // inherited: not repeated
        t.region("close", [90, 0, 101, 31], caption); // different kind: reported
        t.region("minimize", [0, 0, 10, 10], t.document.body, { display: "none" });
        t.region("maximize", [0, 0, 10, 10], t.document.body, { visibility: "hidden" });
        t.region("maximize", [0, 0, 10, 10], t.document.body, { contentVisibility: "hidden" });
        t.region("maximize", [0, 0, 0, 10]);
        t.region("bogus", [0, 0, 10, 10]);
        t.document.body.appendChild(new (await import("./__fixtures__/dom.js")).Element("svg"));
        t.window.runFrames();
        expect(t.sent()).toMatchSnapshot();
        expect(observers.resize.elements.size).toBe(2);
    });

    it("batches updates per frame and skips unchanged payloads", async () => {
        const t = await load({ wails: windows });
        t.window.runFrames();
        expect(t.sent()).toEqual([{ version: 1, regions: [] }]);
        observers.mutate();
        observers.mutate();
        expect(t.window.frames_).toHaveLength(1);
        t.window.runFrames();
        expect(t.messages).toHaveLength(1);
    });

    it("updates on resize, scroll, mutation and element resize, and unobserves", async () => {
        const t = await load({ wails: windows });
        const el = t.region("caption", [0, 0, 10, 10]);
        t.window.runFrames();
        const triggers = [
            () => t.window.dispatchEvent(makeEvent("resize")),
            () => t.window.dispatchEvent(makeEvent("scroll")),
            () => t.window.visualViewport.dispatchEvent(makeEvent("resize")),
            () => t.window.visualViewport.dispatchEvent(makeEvent("scroll")),
            () => observers.resize.callback(),
        ];
        for (const trigger of triggers) {
            trigger();
            expect(t.window.frames_).toHaveLength(1);
            t.window.runFrames();
        }
        el.css["--wails-non-client-region"] = "none";
        observers.mutate();
        t.window.runFrames();
        expect(t.sent().at(-1).regions).toEqual([]);
        expect(observers.resize.elements.size).toBe(0);
        expect(observers.observed).toEqual({ attributes: true, childList: true, subtree: true });
    });

    it("works without ResizeObserver", async () => {
        const t = await load({ wails: windows, resizeObserver: false });
        t.region("caption", [0, 0, 10, 10]);
        t.window.runFrames();
        expect(t.sent()[0].regions).toHaveLength(1);
    });

    it("waits for the runtime config event", async () => {
        const t = await load();
        expect(t.window.frames_).toHaveLength(0);
        Object.assign(t.window._wails, windows);
        t.window.dispatchEvent(new Event("wails:runtime-config-ready"));
        expect(t.window.frames_).toHaveLength(1);
    });

    it("waits for DOMContentLoaded while the document is loading", async () => {
        const t = await load({ wails: windows, readyState: "loading" });
        expect(t.window.frames_).toHaveLength(0);
        t.document.dispatchEvent(makeEvent("DOMContentLoaded"));
        expect(t.window.frames_).toHaveLength(1);
    });

    it.each([
        ["another OS", { environment: { OS: "linux" }, flags: { nonClientRegionTracking: true } }],
        ["the flag off", { environment: { OS: "windows" }, flags: {} }],
    ])("does nothing with %s", async (_, wails) => {
        const t = await load({ wails });
        expect(t.window.frames_).toHaveLength(0);
    });
});
