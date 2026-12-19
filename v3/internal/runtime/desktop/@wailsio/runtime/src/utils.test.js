// Small helpers: readiness, capability probes, id generation, logging.
import { afterEach, describe, expect, it, vi } from "vitest";
import { install, uninstall } from "./__fixtures__/harness.js";
import { makeEvent } from "./__fixtures__/dom.js";

afterEach(uninstall);
vi.setConfig({ testTimeout: 5000 });

describe("whenReady", () => {
    it("runs at once after DOMContentLoaded has been seen", async () => {
        const env = install({ readyState: "loading" });
        const { whenReady } = await import("./utils");
        env.document.dispatchEvent(makeEvent("DOMContentLoaded"));
        const callback = vi.fn();
        whenReady(callback);
        expect(callback).toHaveBeenCalledTimes(1);
    });

    // CURRENT behaviour: imported after DOMContentLoaded but before `load`
    // (readyState "interactive"), the callback waits for an event that is gone.
    it("does not run when imported late with readyState interactive", async () => {
        install({ readyState: "interactive" });
        const { whenReady } = await import("./utils");
        const callback = vi.fn();
        whenReady(callback);
        expect(callback).not.toHaveBeenCalled();
    });
});

describe("capability probes", () => {
    it("canTrackButtons", async () => {
        install();
        const { canTrackButtons } = await import("./utils");
        expect(canTrackButtons()).toBe(true);
        vi.stubGlobal("MouseEvent", class { });
        expect(canTrackButtons()).toBe(false);
    });

    it("canAbortListeners", async () => {
        install();
        const { canAbortListeners } = await import("./utils");
        expect(canAbortListeners()).toBe(true);
        vi.stubGlobal("EventTarget", class {
            addEventListener(_, fn) { this.fn = fn; }
            dispatchEvent() { this.fn(); }
        });
        expect(canAbortListeners()).toBe(false);
        vi.stubGlobal("AbortSignal", undefined);
        expect(canAbortListeners()).toBe(false);
    });

    it("debugLog formats a badge", async () => {
        install();
        const { debugLog } = await import("./utils");
        const log = vi.spyOn(console, "log").mockImplementation(() => {});
        debugLog("message");
        expect(log.mock.calls[0]).toMatchSnapshot();
    });
});

describe("nanoid", () => {
    it("uses Web Crypto when available", async () => {
        const { nanoid } = await import("./nanoid");
        vi.stubGlobal("crypto", { getRandomValues: (b) => b.forEach((_, i) => { b[i] = i + 64; }) });
        expect(nanoid(4)).toBe("usea");
    });

    it("falls back to Math.random", async () => {
        const { nanoid } = await import("./nanoid");
        vi.stubGlobal("crypto", undefined);
        vi.spyOn(Math, "random").mockReturnValue(0);
        expect(nanoid(3)).toBe("uuu");
        expect(nanoid()).toHaveLength(21);
    });
});
