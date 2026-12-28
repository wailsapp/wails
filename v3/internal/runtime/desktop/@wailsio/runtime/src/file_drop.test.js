// File drag-and-drop: DOM listeners and the hooks Go calls on Linux/macOS.
import { afterEach, describe, expect, it, vi } from "vitest";
import { flush, install, uninstall } from "./__fixtures__/harness.js";
import { element, makeEvent } from "./__fixtures__/dom.js";

afterEach(uninstall);
vi.setConfig({ testTimeout: 5000 });

const ACTIVE = "file-drop-target-active";

async function load({ flags = {}, additionalObjects = true } = {}) {
    vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] });
    const native = [];
    const env = install({
        wails: { environment: { OS: "windows" }, flags },
        setup: (window) => {
            if (additionalObjects) {
                window.chrome.webview.postMessageWithAdditionalObjects = (message, files) => native.push({ message, files });
            }
        },
    });
    await import("./index");
    const { document, window } = env;
    const zone = element("div", { attrs: { id: "zone", "data-file-drop-target": "", "data-x": "1" } }, document.body);
    zone.classList.add("box");
    const inner = element("span", {}, zone);
    const other = element("div", { attrs: { "data-file-drop-target": "" } }, document.body);
    const outside = element("div", {}, document.body);
    const fire = (type, { types = ["Files"], items, files, ...props } = {}) => {
        const event = makeEvent(type, {
            clientX: 3, clientY: 4, relatedTarget: outside,
            dataTransfer: { types, items, files, dropEffect: "unset" }, ...props,
        });
        document.documentElement.dispatchEvent(event);
        return event;
    };
    const over = (hit, type = "dragover") => { document.hit = hit; return fire(type); };
    env.requests.length = 0;
    return { ...env, hooks: window._wails, zone, inner, other, outside, fire, over, native };
}

const active = (el) => el.classList.contains(ACTIVE);

describe("DOM drag events", () => {
    it("highlights the nearest drop target and moves the highlight", async () => {
        const t = await load();
        expect(t.over(t.inner, "dragenter").dataTransfer.dropEffect).toBe("copy");
        expect(active(t.zone)).toBe(true);
        t.over(t.other, "dragenter");
        expect([active(t.zone), active(t.other)]).toEqual([false, true]);
        t.over(t.zone);
        t.over(t.zone);
        expect([active(t.zone), active(t.other)]).toEqual([true, false]);
        expect(t.over(t.outside).dataTransfer.dropEffect).toBe("none");
        expect(active(t.zone)).toBe(false);
        expect(t.over(null, "dragenter").dataTransfer.dropEffect).toBe("none");
        t.over(t.zone, "dragenter");
        t.over(t.outside, "dragenter");
        expect(active(t.zone)).toBe(false);
    });

    it("clears on leaving the target, but ignores dragleave without relatedTarget", async () => {
        const t = await load();
        t.over(t.zone, "dragenter");
        t.fire("dragleave", { relatedTarget: null });
        expect(active(t.zone)).toBe(true);
        t.over(t.zone, "dragenter");
        t.fire("dragleave", { relatedTarget: t.inner }); // still inside
        expect(active(t.zone)).toBe(true);
        t.fire("dragleave");
        expect(active(t.zone)).toBe(false);
    });

    it("ignores drags that carry no files", async () => {
        const t = await load();
        t.document.hit = t.zone;
        for (const type of ["dragenter", "dragover", "dragleave", "drop"]) {
            expect(t.fire(type, { types: ["text/plain"] }).defaultPrevented).toBe(false);
        }
        expect(active(t.zone)).toBe(false);
    });

    it("refuses drops when file drop is disabled", async () => {
        const t = await load({ flags: { enableFileDrop: false } });
        for (const type of ["dragenter", "dragover"]) {
            const event = t.over(t.zone, type);
            expect([event.defaultPrevented, event.dataTransfer.dropEffect]).toEqual([true, "none"]);
        }
        expect(t.fire("dragleave").defaultPrevented).toBe(true);
        expect(t.fire("drop").defaultPrevented).toBe(true);
        t.hooks.handleDragEnter();
        t.hooks.handleDragOver(1, 1);
        t.hooks.handlePlatformFileDrop(["/a"], 1, 1);
        expect(active(t.zone)).toBe(false);
        expect(t.requests).toHaveLength(0);
    });

    it("hands dropped File objects to WebView2", async () => {
        const t = await load({ flags: { enableFileDrop: true } });
        t.over(t.zone, "dragenter");
        t.fire("drop", {
            items: [
                { kind: "file", getAsFile: () => "A" },
                { kind: "string" },
                { kind: "file", getAsFile: () => null },
            ],
        });
        t.fire("drop", { files: ["B"] });
        t.fire("drop", { files: [] });
        t.fire("drop");
        expect(active(t.zone)).toBe(false);
        expect(t.native).toEqual([
            { message: "file:drop:3:4", files: ["A"] },
            { message: "file:drop:3:4", files: ["B"] },
        ]);
    });

    it.each([
        ["without the WebView2 API", { flags: { enableFileDrop: true }, additionalObjects: false }],
        ["without the enableFileDrop flag", {}],
    ])("leaves the drop to native code %s", async (_, options) => {
        const t = await load(options);
        t.fire("drop", { files: ["B"] });
        expect(t.native).toEqual([]);
    });
});

describe("hooks called by Go", () => {
    it("shows hover state only between drag enter and leave", async () => {
        const t = await load();
        t.document.hit = t.zone;
        t.hooks.handleDragOver(1, 1);
        expect(active(t.zone)).toBe(false);
        t.hooks.handleDragEnter();
        t.hooks.handleDragOver(1, 1);
        expect(active(t.zone)).toBe(true);
        t.document.hit = t.other;
        t.hooks.handleDragOver(1, 1);
        expect([active(t.zone), active(t.other)]).toEqual([false, true]);
        t.document.hit = t.outside;
        t.hooks.handleDragOver(1, 1);
        expect(active(t.other)).toBe(false);
        t.document.hit = t.zone;
        t.hooks.handleDragOver(1, 1);
        t.hooks.handleDragLeave();
        expect(active(t.zone)).toBe(false);
    });

    it("forwards a platform drop with the target's details", async () => {
        const t = await load();
        t.document.hit = t.inner;
        t.hooks.handleDragEnter();
        t.hooks.handleDragOver(1, 1);
        t.hooks.handlePlatformFileDrop(["/tmp/a"], 7, 8);
        await flush();
        expect(t.requests.map((r) => r.body)).toMatchSnapshot();
        expect(active(t.zone)).toBe(false);
    });

    it("ignores a platform drop outside any target", async () => {
        const t = await load();
        t.hooks.handlePlatformFileDrop(["/tmp/a"], 7, 8);
        t.document.hit = t.outside;
        t.hooks.handlePlatformFileDrop(["/tmp/a"], 7, 8);
        expect(t.requests).toHaveLength(0);
    });
});
