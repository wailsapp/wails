// WML (wml-* / data-wml-* attributes).
import { afterEach, describe, expect, it, vi } from "vitest";
import { flush, install, json, uninstall } from "./__fixtures__/harness.js";
import { element, makeEvent } from "./__fixtures__/dom.js";

afterEach(uninstall);
vi.setConfig({ testTimeout: 5000 });

/** abortable=false selects the WeakMap registry used by engines without {signal}. */
async function load({ abortable = true, answer = "Yes", readyState } = {}) {
    vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] });
    const env = install({ readyState, respond: (r) => json(r.body?.object === 5 ? answer : null) });
    if (!abortable) vi.stubGlobal("AbortController", undefined);
    const WML = await import("./wml");
    const add = (attrs) => element("button", { attrs }, env.document.body);
    const fire = async (el, type = "click") => {
        el.dispatchEvent(makeEvent(type));
        await flush();
    };
    const bodies = () => env.requests.map((r) => ({ ...r.body, window: r.headers["x-wails-window-name"] }));
    return { ...env, WML, add, fire, bodies };
}

describe.each([["AbortSignal registry", true], ["WeakMap registry", false]])("WML with %s", (_, abortable) => {
    it("runs event, window method and URL effects", async () => {
        const t = await load({ abortable });
        const el = t.add({ "wml-event": "hello", "wml-window": "Center", "wml-target-window": "w2", "wml-openurl": "https://a" });
        const data = t.add({ "data-wml-event": "d", "data-wml-window": "Hide", "data-wml-target-window": "w3", "data-wml-openurl": "https://b" });
        t.add({ class: "unrelated" });
        t.WML.Reload();
        await t.fire(el);
        await t.fire(data);
        expect(t.bodies()).toMatchSnapshot();
    });

    it("uses the listed triggers, and Reload does not duplicate listeners", async () => {
        const t = await load({ abortable });
        const el = t.add({ "wml-event": "e", "wml-trigger": " mouseover  focus " });
        const data = t.add({ "data-wml-event": "e", "data-wml-trigger": "keyup" });
        t.WML.Reload();
        t.WML.Reload();
        await t.fire(el, "click");
        expect(t.requests).toHaveLength(0);
        await t.fire(el, "focus");
        await t.fire(el, "mouseover");
        await t.fire(data, "keyup");
        expect(t.requests).toHaveLength(3);
    });

    it("removes listeners from elements that lost their attributes", async () => {
        const t = await load({ abortable });
        const el = t.add({ "wml-event": "e" });
        const second = t.add({ "wml-event": "e" });
        t.add({});
        t.WML.Reload();
        el.attrs.clear();
        second.attrs.clear();
        t.WML.Reload();
        await t.fire(el);
        await t.fire(second);
        expect(t.requests).toHaveLength(0);
    });
});

describe("WML confirmation and errors", () => {
    it.each([["Yes", 2], ["No", 1]])("answering %s", async (answer, count) => {
        const t = await load({ answer });
        const el = t.add({ "wml-event": "e", "wml-confirm": "Sure?" });
        t.WML.Reload();
        await t.fire(el);
        await flush();
        expect(t.requests).toHaveLength(count);
        expect(t.bodies()[0]).toMatchSnapshot();
    });

    it("logs unknown and throwing window methods", async () => {
        const t = await load();
        const error = vi.spyOn(console, "error").mockImplementation(() => {});
        const missing = t.add({ "wml-window": "Nope" });
        const Window = (await import("./window")).default;
        const throwing = t.add({ "data-wml-window": "Center" });
        vi.spyOn(Window, "Get").mockReturnValue({ Center() { throw new Error("x"); } });
        t.WML.Reload();
        await t.fire(missing);
        await t.fire(throwing);
        expect(error.mock.calls.map((c) => c[0])).toEqual([
            "Window method 'Nope' not found",
            "Error calling window method 'Center': ",
        ]);
    });

    it("Enable defers until DOMContentLoaded", async () => {
        const t = await load({ readyState: "loading" });
        const el = t.add({ "wml-event": "e" });
        t.WML.Enable();
        await t.fire(el);
        expect(t.requests).toHaveLength(0);
        t.document.dispatchEvent(makeEvent("DOMContentLoaded"));
        await t.fire(el);
        expect(t.requests).toHaveLength(1);
    });
});
