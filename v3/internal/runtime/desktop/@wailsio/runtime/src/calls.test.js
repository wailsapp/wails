// Lifecycle and cancellation of binding calls.
import { afterEach, describe, expect, it, vi } from "vitest";
import { flush, install, json, stableIds, text, uninstall } from "./__fixtures__/harness.js";

vi.setConfig({ testTimeout: 5000 });
afterEach(uninstall);

/** Binding calls stay pending until the test settles them; cancels resolve. */
async function load(cancelResponse = () => json(null)) {
    const pending = [];
    const env = install({
        respond: (request) => request.body.object === 10
            ? cancelResponse()
            : new Promise((resolve) => pending.push(resolve)),
    });
    const calls = await import("./calls");
    return { env, calls, pending };
}

describe("binding calls", () => {
    it("resolves and rejects with the transport result", async () => {
        const { calls, pending } = await load();
        const ok = calls.ByID(1);
        const bad = calls.ByName("a.b");
        await flush();
        pending[0](json(42));
        pending[1](text("failed", { status: 500 }));
        await expect(ok).resolves.toBe(42);
        await expect(bad).rejects.toThrow("failed");
    });

    it("gives each in-flight call its own id", async () => {
        const { env, calls } = await load();
        calls.ByID(1);
        calls.ByID(1);
        await flush();
        const ids = env.requests.map((r) => r.body.args["call-id"]);
        expect(new Set(ids).size).toBe(2);
    });

    it("regenerates an id that collides with a pending call", async () => {
        const { env, calls } = await load();
        let n = 0;
        const sequence = [1, 1, 2];
        vi.stubGlobal("crypto", { getRandomValues: (bytes) => bytes.fill(sequence[n++] ?? 9) });
        calls.ByID(1);
        calls.ByID(1);
        await flush();
        expect(env.requests.map((r) => r.body.args["call-id"])).toEqual(["s".repeat(21), "e".repeat(21)]);
    });

    it("sends a cancel message for a running call", async () => {
        const { env, calls, pending } = await load();
        const call = calls.ByID(7);
        const settled = expect(call).rejects.toMatchObject({ name: "CancelError", cause: "why" });
        await call.cancel("why");
        await settled;
        expect(stableIds(env.requests.map((r) => r.body))).toMatchSnapshot();
        pending[0](json("late")); // the late result is discarded
        await flush();
    });

    it("logs, rather than rejects, when cancellation itself fails", async () => {
        const { calls } = await load(() => text("cannot cancel", { status: 500 }));
        const log = vi.spyOn(console, "error").mockImplementation(() => {});
        const call = calls.ByID(7);
        call.catch(() => {});
        await expect(call.cancel()).resolves.toBeUndefined();
        expect(log).toHaveBeenCalledWith("Error while requesting binding call cancellation:", expect.any(Error));
    });

    it("does not send a cancel message once the call has resolved", async () => {
        const { env, calls, pending } = await load();
        const call = calls.ByID(7);
        await flush();
        pending[0](json(1));
        await call;
        await call.cancel();
        expect(env.requests).toHaveLength(1);
    });

    it("cancelling a chained promise cancels the call", async () => {
        const { env, calls } = await load();
        const chained = calls.ByID(7).then((x) => x);
        chained.catch(() => {});
        await chained.cancel();
        expect(env.requests.map((r) => r.body.object)).toEqual([0, 10]);
    });

    it("re-exports RuntimeError", async () => {
        const { calls } = await load();
        const runtime = await import("./runtime");
        expect(calls.RuntimeError).toBe(runtime.RuntimeError);
    });
});
