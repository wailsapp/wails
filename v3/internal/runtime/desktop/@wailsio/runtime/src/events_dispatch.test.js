// Event dispatch behaviour not covered by events.test.js.
import { afterEach, describe, expect, it, vi } from "vitest";
import { install, uninstall } from "./__fixtures__/harness.js";

afterEach(uninstall);
vi.setConfig({ testTimeout: 5000 });

async function load() {
    const env = install();
    const Events = await import("./events");
    const Create = await import("./create");
    const dispatch = (event) => env.window._wails.dispatchWailsEvent(event);
    return { env, Events, Create, dispatch };
}

describe("dispatch", () => {
    it("passes name, data and sender, and applies a registered creator", async () => {
        const { Events, Create, dispatch } = await load();
        Create.Events["typed"] = (data) => ({ wrapped: data });
        const seen = [];
        Events.On("typed", (ev) => seen.push({ ...ev }));
        Events.On("plain", (ev) => seen.push({ ...ev }));
        dispatch({ name: "typed", data: 1, sender: "main" });
        dispatch({ name: "plain" });
        dispatch({ name: "nobody-listens" });
        expect(seen).toEqual([
            { name: "typed", data: { wrapped: 1 }, sender: "main" },
            { name: "plain", data: null },
        ]);
    });

    it("isolates a throwing listener", async () => {
        const { Events, dispatch } = await load();
        const error = vi.spyOn(console, "error").mockImplementation(() => {});
        const second = vi.fn();
        Events.On("e", () => { throw new Error("listener"); });
        Events.On("e", second);
        dispatch({ name: "e" });
        expect(second).toHaveBeenCalled();
        expect(error).toHaveBeenCalledWith(expect.any(Error));
    });

    it("maxCallbacks of 0 means unlimited", async () => {
        const { Events, dispatch } = await load();
        const callback = vi.fn();
        Events.OnMultiple("e", callback, 0);
        for (let i = 0; i < 3; i++) dispatch({ name: "e" });
        expect(callback).toHaveBeenCalledTimes(3);
    });

    it("unsubscribing twice, or after OffAll, is harmless", async () => {
        const { Events, dispatch } = await load();
        const a = vi.fn();
        const b = vi.fn();
        const offA = Events.On("e", a);
        const offB = Events.On("e", b);
        offA();
        offA();
        dispatch({ name: "e" });
        Events.OffAll();
        offB();
        dispatch({ name: "e" });
        expect(a).not.toHaveBeenCalled();
        expect(b).toHaveBeenCalledTimes(1);
    });

    it("removes only the expired listener", async () => {
        const { Events, dispatch } = await load();
        const once = vi.fn();
        const always = vi.fn();
        Events.Once("e", once);
        Events.On("e", always);
        dispatch({ name: "e" });
        dispatch({ name: "e" });
        expect([once.mock.calls.length, always.mock.calls.length]).toEqual([1, 2]);
    });

    it("survives OffAll from inside an expiring listener", async () => {
        const { Events, dispatch } = await load();
        const again = vi.fn();
        Events.Once("e", () => Events.OffAll());
        Events.On("e", again);
        dispatch({ name: "e" });
        dispatch({ name: "e" });
        expect(again).toHaveBeenCalledTimes(1);
    });

    // CURRENT behaviour (suspected bug): `name in Create.Events` walks the
    // prototype chain, so these names are run through Object.prototype members.
    it("event names that exist on Object.prototype corrupt the data", async () => {
        const { Events, Create, dispatch } = await load();
        const seen = {};
        for (const name of ["toString", "constructor", "valueOf"]) {
            Events.On(name, (ev) => { seen[name] = ev.data; });
        }
        dispatch({ name: "toString", data: "payload" });
        dispatch({ name: "constructor", data: "payload" });
        expect(seen.toString).toBe("[object Object]");
        expect(seen.constructor).toBeInstanceOf(String);
        dispatch({ name: "valueOf", data: "payload" });
        expect(seen.valueOf).toBe(Create.Events); // the creator table itself
    });
});
