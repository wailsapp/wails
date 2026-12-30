// @vitest-environment node
// CancellablePromise combinators and helpers not covered by cancellable.test.js.
import { afterEach, describe, expect, it, vi } from "vitest";
import { CancelError, CancellablePromise, CancelledRejectionError } from "./cancellable";

vi.setConfig({ testTimeout: 5000 });
afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
});

const flush = () => new Promise((resolve) => setImmediate(resolve));

/** Capture the errors the module reports through Promise.reject. */
function reported() {
    const errors = [];
    vi.spyOn(Promise, "reject").mockImplementation((e) => {
        errors.push(e);
        return undefined;
    });
    return errors;
}

/** A pending promise that records the causes it is cancelled with. */
function pending() {
    const causes = [];
    return { causes, promise: new CancellablePromise(() => {}, (c) => { causes.push(c); }) };
}

describe.each(["all", "allSettled", "any", "race"])("CancellablePromise.%s", (name) => {
    it("forwards cancellation to every cancellable input", async () => {
        const errors = reported();
        const a = pending();
        const b = pending();
        const combined = CancellablePromise[name]([a.promise, b.promise]);
        combined.catch(() => {});
        await combined.cancel("stop");
        await flush();
        expect([a.causes, b.causes]).toEqual([["stop"], ["stop"]]);
        await expect(combined).rejects.toBeInstanceOf(CancelError);
        // CURRENT behaviour (suspected bug): cancelling any() also reports an
        // unhandled rejection, because its inputs' CancelErrors arrive wrapped
        // in an AggregateError that is not recognised as the cancellation.
        expect(errors.map((e) => [e.name, e.cause.name])).toEqual(
            name === "any" ? [["CancelledRejectionError", "AggregateError"]] : [],
        );
    });
});

describe("combinator results", () => {
    it("settles with the input values", async () => {
        const inputs = [CancellablePromise.resolve(1), 2];
        await expect(CancellablePromise.all(inputs)).resolves.toEqual([1, 2]);
        await expect(CancellablePromise.allSettled(inputs)).resolves.toEqual([
            { status: "fulfilled", value: 1 }, { status: "fulfilled", value: 2 },
        ]);
        await expect(CancellablePromise.any([CancellablePromise.reject("no"), 3])).resolves.toBe(3);
        await expect(CancellablePromise.race([CancellablePromise.resolve(4)])).resolves.toBe(4);
    });

    // CURRENT behaviour: native Promise.any([]) rejects with AggregateError.
    it("resolves empty input with an empty array, including any()", async () => {
        for (const name of ["all", "allSettled", "any"]) {
            await expect(CancellablePromise[name]([])).resolves.toEqual([]);
        }
    });

    it("skips inputs that cannot be cancelled and reports cancel failures", async () => {
        const errors = reported();
        const thenable = (cancel) => ({ then() {}, cancel });
        const combined = CancellablePromise.race([
            {},
            { then() {} },
            Object.defineProperty({}, "cancel", { get() { throw new Error("hostile"); } }),
            thenable(() => { throw new Error("sync"); }),
            thenable(() => ({ then: (_, reject) => reject(new Error("async")) })),
            thenable(() => undefined),
        ]);
        combined.catch(() => {});
        await combined.cancel();
        const all = CancellablePromise.all([thenable(() => Promise.resolve())]);
        all.catch(() => {});
        await all.cancel();
        await flush();
        expect(errors.map((e) => [e.name, e.message])).toMatchSnapshot();
    });
});

describe("static helpers", () => {
    it("cancel() returns an already cancelled promise", async () => {
        await expect(CancellablePromise.cancel("c")).rejects.toMatchObject({ name: "CancelError", cause: "c" });
    });

    it("sleep resolves after the delay with the value", async () => {
        vi.useFakeTimers();
        const done = vi.fn();
        CancellablePromise.sleep(100, "v").then(done);
        await vi.advanceTimersByTimeAsync(99);
        expect(done).not.toHaveBeenCalled();
        await vi.advanceTimersByTimeAsync(1);
        expect(done).toHaveBeenCalledWith("v");
    });

    it("timeout uses AbortSignal.timeout", async () => {
        await expect(CancellablePromise.timeout(1, "late")).rejects.toMatchObject({ cause: "late" });
    });

    it("timeout falls back to setTimeout", async () => {
        vi.stubGlobal("AbortSignal", class { });
        vi.useFakeTimers();
        const assertion = expect(CancellablePromise.timeout(50, "late")).rejects.toMatchObject({ cause: "late" });
        await vi.advanceTimersByTimeAsync(50);
        await assertion;
    });

    it("finally runs on both outcomes and passes non-functions through", async () => {
        const ran = vi.fn();
        await expect(CancellablePromise.resolve(1).finally(ran)).resolves.toBe(1);
        await expect(CancellablePromise.reject("r").finally(ran)).rejects.toBe("r");
        await expect(CancellablePromise.resolve(2).finally(null)).resolves.toBe(2);
        expect(ran).toHaveBeenCalledTimes(2);
    });

    it("rejects invalid receivers and subclassing", () => {
        for (const method of ["then", "finally"]) {
            expect(() => CancellablePromise.prototype[method].call({})).toThrow(TypeError);
        }
        class Sub extends CancellablePromise {
            static get [Symbol.species]() { return Sub; }
        }
        expect(() => new Sub(() => {})).toThrow("does not support transparent subclassing");
    });
});

describe("edge cases", () => {
    it("rejects self-resolution and a throwing then getter", async () => {
        const self = CancellablePromise.withResolvers();
        self.resolve(self.promise);
        await expect(self.promise).rejects.toThrow("cannot be resolved with itself");
        const bad = Object.defineProperty({}, "then", { get() { throw new Error("getter"); } });
        await expect(new CancellablePromise((resolve) => resolve(bad))).rejects.toThrow("getter");
        await expect(new CancellablePromise((resolve) => resolve({ then() { throw new Error("then"); } })))
            .rejects.toThrow("then");
    });

    it("logs an executor that throws after resolving with a thenable", () => {
        const log = vi.spyOn(console, "log").mockImplementation(() => {});
        new CancellablePromise((resolve) => { resolve({ then() {} }); throw new Error("after"); });
        expect(log).toHaveBeenCalledWith("Unhandled exception in CancellablePromise executor.", expect.any(Error));
    });

    it("cancels a cancellable that is supplied after cancellation", async () => {
        const inner = pending();
        let resolve;
        const outer = new CancellablePromise((res) => { resolve = res; });
        outer.catch(() => {});
        await outer.cancel("x");
        resolve(inner.promise);
        await flush();
        expect(inner.causes).toEqual(["x"]);
    });

    it("reports a throwing or rejecting oncancelled callback", async () => {
        const errors = reported();
        for (const oncancelled of [() => { throw new Error("sync"); }, () => Promise.resolve().then(() => { throw new Error("async"); })]) {
            const p = new CancellablePromise(() => {}, oncancelled);
            p.catch(() => {});
            void p.cancel();
        }
        await flush();
        expect(errors.map((e) => e.message)).toMatchSnapshot();
        expect(errors.every((e) => e instanceof CancelledRejectionError)).toBe(true);
    });

    it("describes reasons of any shape", () => {
        const circular = {};
        circular.self = circular;
        const unprintable = { toString: Object.prototype.toString, toJSON() { throw new Error(); } };
        const worst = new Proxy({}, { get() { throw new Error(); }, getPrototypeOf() { throw new Error(); } });
        const messages = [new Error("e"), "s", undefined, { a: 1 }, circular, unprintable, worst]
            .map((reason) => new CancelledRejectionError(CancellablePromise.resolve(), reason, "Info.").message);
        expect(messages).toMatchSnapshot();
    });
});
