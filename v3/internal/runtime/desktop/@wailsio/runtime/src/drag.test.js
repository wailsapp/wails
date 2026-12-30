// Window dragging and frameless resize, observed through the native messages.
import { afterEach, describe, expect, it, vi } from "vitest";
import { install, uninstall } from "./__fixtures__/harness.js";
import { element, makeEvent } from "./__fixtures__/dom.js";

afterEach(uninstall);
vi.setConfig({ testTimeout: 5000 });

async function load({ os = "windows", flags = {}, buttons = true, ...options } = {}) {
    vi.useFakeTimers();
    const env = install({ wails: { environment: { OS: os }, flags }, ...options });
    if (!buttons) vi.stubGlobal("MouseEvent", class { });
    await import("./drag");
    const { window, document } = env;
    Object.assign(document.documentElement, { clientWidth: 800, clientHeight: 600 });
    const draggable = element("div", { css: { "--wails-draggable": "drag" }, clientWidth: 100, clientHeight: 30 }, document.body);
    const plain = element("div", {}, document.body);
    const fire = (type, props = {}) => {
        const event = makeEvent(type, {
            target: draggable, button: 0, buttons: 0, detail: 1,
            offsetX: 5, offsetY: 5, clientX: 400, clientY: 300, ...props,
        });
        window.dispatchEvent(event);
        return event;
    };
    const down = (p) => fire("mousedown", { buttons: 1, ...p });
    const move = (p) => fire("mousemove", { buttons: 1, ...p });
    const up = (p) => fire("mouseup", { buttons: 0, ...p });
    return { ...env, draggable, plain, fire, down, move, up };
}

describe("dragging", () => {
    it("starts on the first move after pressing a draggable element", async () => {
        const t = await load();
        t.down();
        expect(t.messages).toEqual([]);
        t.move();
        t.move();
        expect(t.messages).toEqual(["wails:drag"]);
    });

    it("swallows clicks and extra buttons while dragging, until release", async () => {
        const t = await load();
        t.down();
        t.move();
        expect(t.fire("click").defaultPrevented).toBe(true);
        expect(t.fire("mousedown", { buttons: 3, button: 2 }).defaultPrevented).toBe(true);
        expect(t.up().defaultPrevented).toBe(false);
        expect(t.fire("click").defaultPrevented).toBe(false);
    });

    it.each([
        ["a non-draggable element", (t) => ({ target: t.plain })],
        ["the scrollbar area", () => ({ offsetX: 100 })],
        ["a negative offset", () => ({ offsetY: -1 })],
    ])("does not start on %s", async (_, props) => {
        const t = await load();
        t.down(props(t));
        t.move(props(t));
        expect(t.messages).toEqual([]);
    });

    it("ignores repeated clicks outside Windows only", async () => {
        const linux = await load({ os: "linux" });
        linux.down({ detail: 2 });
        linux.move();
        expect(linux.messages).toEqual([]);
        uninstall();
        const windows = await load();
        windows.down({ detail: 2 });
        windows.move();
        expect(windows.messages).toEqual(["wails:drag"]);
    });

    it("tracks buttons itself when MouseEvent.buttons is unsupported", async () => {
        const t = await load({ buttons: false });
        t.down({ buttons: undefined });
        t.move({ buttons: undefined });
        expect(t.messages).toEqual(["wails:drag"]);
        t.up({ buttons: undefined });
        expect(t.fire("click").defaultPrevented).toBe(false);
    });

    it("does not start when the button is already held on entry", async () => {
        const t = await load({ os: "darwin", bridge: "webkit" });
        t.move(); // press synthesised from a move into a draggable region
        t.move();
        expect(t.messages).toEqual([]);
    });

    it("starts a fresh drag when a new mousedown arrives after a swallowed mouseup", async () => {
        const t = await load({ os: "darwin", bridge: "webkit" });
        t.down();
        t.move();
        expect(t.messages).toEqual(["wails:drag"]);
        // Simulate performWindowDragWithEvent swallowing mouseup: next mousedown
        // arrives while buttons is still 1, synthesising release+press.
        t.down();
        t.move();
        expect(t.messages).toEqual(["wails:drag", "wails:drag"]);
    });

    it("sends a double-click message on macOS draggable regions", async () => {
        const t = await load({ os: "darwin", bridge: "webkit" });
        const event = t.fire("dblclick");
        expect(event.defaultPrevented).toBe(true);
        expect(t.fire("dblclick", { target: t.plain }).defaultPrevented).toBe(false);
        expect(t.messages).toEqual(["wails:drag:doubleclick"]);
    });
});

describe("frameless resize", () => {
    const edges = [
        ["se-resize", "nwse-resize", 799, 599],
        ["sw-resize", "nesw-resize", 1, 599],
        ["nw-resize", "nwse-resize", 1, 1],
        ["ne-resize", "nesw-resize", 799, 1],
        ["w-resize", "ew-resize", 1, 300],
        ["n-resize", "ns-resize", 400, 1],
        ["s-resize", "ns-resize", 400, 599],
        ["e-resize", "ew-resize", 799, 300],
    ];

    async function resizable(options) {
        const t = await load(options);
        t.window._wails.setResizable(true);
        t.document.body.style.cursor = "text";
        t.hover = (clientX, clientY) => t.fire("mousemove", { clientX, clientY });
        return t;
    }

    it.each(edges)("%s", async (edge, cursor, x, y) => {
        const t = await resizable();
        t.hover(x, y);
        expect(t.document.body.style.cursor).toBe(cursor);
        t.down({ clientX: x, clientY: y });
        t.move({ clientX: x, clientY: y });
        expect(t.messages).toEqual([`wails:resize:${edge}`]);
        expect(t.fire("click").defaultPrevented).toBe(true);
        t.up();
    });

    it("restores the previous cursor away from the edges", async () => {
        const t = await resizable();
        t.hover(1, 300);
        t.hover(400, 300);
        expect(t.document.body.style.cursor).toBe("text");
        t.hover(1, 300);
        t.window._wails.setResizable(false);
        expect(t.document.body.style.cursor).toBe("text");
    });

    it("in a corner band but on no edge clears the cursor", async () => {
        const t = await resizable();
        t.hover(1, 300);
        t.hover(8, 300);
        expect(t.document.body.style.cursor).toBe("text");
    });

    it("is off on macOS and on framed Linux, on for frameless Linux", async () => {
        for (const [os, flags, cursor] of [["darwin", {}, "text"], ["linux", {}, "text"], ["linux", { frameless: true }, "ew-resize"]]) {
            const t = await resizable({ os, flags });
            t.hover(1, 300);
            expect(t.document.body.style.cursor).toBe(cursor);
            uninstall();
        }
    });

    it("drops the active edge if the platform stops allowing resize", async () => {
        const t = await resizable();
        t.hover(1, 300);
        t.window._wails.environment.OS = "darwin";
        t.hover(1, 300);
        expect(t.document.body.style.cursor).toBe("text");
    });

    it("honours the handle size flags", async () => {
        const t = await resizable({ flags: { "system.resizeHandleWidth": 50, "system.resizeHandleHeight": 50, resizeCornerExtra: 1 } });
        t.hover(40, 300);
        expect(t.document.body.style.cursor).toBe("ew-resize");
    });

    // CURRENT behaviour (suspected bug): Go sends these nested under "system"
    // (application_windows.go GetFlags), but the lookup is for a dotted flat key.
    it("ignores handle sizes in the nested shape Go sends", async () => {
        const t = await resizable({ flags: { system: { resizeHandleWidth: 50, resizeHandleHeight: 50 } } });
        t.hover(40, 300);
        expect(t.document.body.style.cursor).toBe("text");
    });

    it("moves the right and bottom zones inside the scrollbars", async () => {
        const t = await resizable();
        Object.assign(t.document.documentElement, { clientWidth: 783, clientHeight: 583 });
        t.hover(799, 300);
        expect(t.document.body.style.cursor).toBe("text");
        t.hover(782, 300);
        expect(t.document.body.style.cursor).toBe("ew-resize");
    });

    it("does not arm a resize when the button is already held on entry", async () => {
        const t = await resizable();
        t.hover(1, 300);
        t.move({ clientX: 1 }); // press synthesised from a move
        t.move({ clientX: 1 });
        expect(t.messages).toEqual([]);
    });

    // CURRENT behaviour: hovering before the flags arrive throws from GetFlag.
    it("throws on mousemove when resizable but flags are unset", async () => {
        const t = await resizable();
        delete t.window._wails.flags;
        expect(() => t.hover(1, 300)).toThrow("Unable to retrieve flag");
    });
});

describe("listener installation", () => {
    const mouse = (window) => window.listeners.filter((l) => l.type === "mousedown").length;

    it.each(["ios", "android"])("is skipped on %s", async (os) => {
        const t = await load({ os });
        t.document.dispatchEvent(makeEvent("DOMContentLoaded"));
        vi.advanceTimersByTime(10_000);
        expect(mouse(t.window)).toBe(0);
        expect(vi.getTimerCount()).toBe(0);
    });

    // CURRENT behaviour: the user-agent heuristic is documented as a fallback
    // for an unknown environment, but it also overrides a desktop one.
    it("is skipped for a mobile user agent, even once a desktop OS is reported", async () => {
        vi.useFakeTimers();
        const env = install();
        vi.stubGlobal("navigator", { userAgent: "Mozilla/5.0 (iPhone)" });
        await import("./drag");
        env.window._wails.environment = { OS: "windows" };
        vi.advanceTimersByTime(50);
        expect(mouse(env.window)).toBe(0);
        // A later poll attaches once the heuristic no longer matches.
        vi.stubGlobal("navigator", { userAgent: "desktop" });
        vi.advanceTimersByTime(50);
        expect(mouse(env.window)).toBe(1);
        vi.advanceTimersByTime(50);
        expect(vi.getTimerCount()).toBe(0);
    });

    it("gives up polling after about five seconds", async () => {
        vi.useFakeTimers();
        const env = install();
        vi.stubGlobal("navigator", { userAgent: "iPad" });
        await import("./drag");
        vi.advanceTimersByTime(10_000);
        expect(vi.getTimerCount()).toBe(0);
        expect(mouse(env.window)).toBe(0);
    });

    it("installs once and stops polling", async () => {
        const t = await load();
        vi.advanceTimersByTime(100);
        t.document.dispatchEvent(makeEvent("DOMContentLoaded"));
        expect(mouse(t.window)).toBe(1);
        expect(vi.getTimerCount()).toBe(0);
    });
});
