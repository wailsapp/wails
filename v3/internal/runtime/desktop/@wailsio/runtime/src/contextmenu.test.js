// Context menu suppression rules and the custom context menu message.
import { afterEach, describe, expect, it, vi } from "vitest";
import { flush, install, uninstall } from "./__fixtures__/harness.js";
import { element, makeEvent, Node } from "./__fixtures__/dom.js";

afterEach(uninstall);
vi.setConfig({ testTimeout: 5000 });

async function load(environment = {}) {
    const env = install({ wails: { environment } });
    await import("./contextmenu");
    const open = (target, props = {}) => {
        const event = makeEvent("contextmenu", { target, clientX: 11, clientY: 22, ...props });
        env.window.dispatchEvent(event);
        return event;
    };
    const add = (tag, options) => element(tag, options, env.document.body);
    return { ...env, open, add };
}

const select = (rect) => ({
    toString: () => "selected",
    rangeCount: 1,
    getRangeAt: () => ({ getClientRects: () => [rect] }),
});

describe("custom context menu", () => {
    it("opens it with position and data", async () => {
        const t = await load();
        const el = t.add("div", { css: { "--custom-contextmenu": " menu1 ", "--custom-contextmenu-data": "d" } });
        expect(t.open(el).defaultPrevented).toBe(true);
        await flush();
        expect(t.requests.map((r) => r.body)).toMatchSnapshot();
    });

    it("resolves text nodes to their parent and non-nodes to body", async () => {
        const t = await load();
        const el = t.add("div", { css: { "--custom-contextmenu": "parent" } });
        const textNode = el.appendChild(new Node());
        t.open(textNode);
        t.document.body.css["--custom-contextmenu"] = "body";
        t.open(new Node());
        t.open({});
        await flush();
        expect(t.requests.map((r) => r.body.args.id)).toEqual(["parent", "body", "body"]);
    });
});

describe("default context menu", () => {
    it("is always shown in debug builds", async () => {
        const t = await load({ Debug: true });
        expect(t.open(t.add("div")).defaultPrevented).toBe(false);
    });

    it.each([
        ["plain element", "div", {}, true],
        ["show", "div", { css: { "--default-contextmenu": "show" } }, false],
        ["hide", "div", { css: { "--default-contextmenu": "hide" } }, true],
        ["contenteditable", "div", { isContentEditable: true }, false],
        ["input", "input", {}, false],
        ["textarea", "textarea", {}, false],
        ["read-only input", "input", { readOnly: true }, true],
        ["disabled textarea", "textarea", { disabled: true }, true],
    ])("%s", async (_, tag, options, suppressed) => {
        const t = await load();
        expect(t.open(t.add(tag, options)).defaultPrevented).toBe(suppressed);
        expect(t.requests).toHaveLength(0);
    });

    it("is shown over the selected text", async () => {
        const t = await load();
        const el = t.add("div");
        t.window.selection = select({ left: 1, top: 2 });
        t.document.hit = el;
        expect(t.open(el).defaultPrevented).toBe(false);
        t.document.hit = t.document.body;
        expect(t.open(el).defaultPrevented).toBe(true);
    });

    it("is shown on a read-only input while any text is selected", async () => {
        const t = await load();
        t.window.selection = select({ left: 1, top: 2 });
        expect(t.open(t.add("input", { readOnly: true })).defaultPrevented).toBe(false);
    });
});
