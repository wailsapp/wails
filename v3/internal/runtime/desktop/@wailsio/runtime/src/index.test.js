// Side effects of importing the package entry point.
import { afterEach, describe, expect, it, vi } from "vitest";
import { flush, install, uninstall } from "./__fixtures__/harness.js";

afterEach(uninstall);
vi.setConfig({ testTimeout: 5000 });

const script = (type, init) => new Response("", { headers: type ? { "content-type": type } : {}, ...init });

describe("import side effects", () => {
    it("announces readiness once and installs the Go-facing hooks", async () => {
        vi.useFakeTimers();
        const env = install();
        const runtime = await import("./index");
        expect(env.messages).toEqual(["wails:runtime:ready"]);
        expect(Object.keys(env.window._wails).sort()).toMatchSnapshot();
        expect(env.window._wails.clientId).toBe(runtime.clientId);
        env.window._wails.invoke("custom");
        expect(env.messages.at(-1)).toBe("custom");
        env.requests.length = 0;
    });

    it("keeps an existing window._wails", async () => {
        vi.useFakeTimers();
        const env = install({ wails: { flags: { kept: true } } });
        await import("./index");
        expect(env.window._wails.flags).toEqual({ kept: true });
    });

    it("probes for /wails/custom.js with HEAD", async () => {
        vi.useFakeTimers();
        const env = install();
        await import("./index");
        expect(env.requests).toEqual([{ url: "/wails/custom.js", method: "HEAD", headers: undefined }]);
    });
});

describe("loadOptionalScript", () => {
    it.each([
        ["JavaScript", () => script("Text/JavaScript; charset=utf-8"), 1],
        ["an HTML fallback", () => script("text/html"), 0],
        ["no content type", () => script(null), 0],
        ["a 404", () => script("text/javascript", { status: 404 }), 0],
        ["a network failure", () => Promise.reject(new TypeError("offline")), 0],
    ])("with %s", async (_, respond, injected) => {
        vi.useFakeTimers();
        const env = install({ respond: (r) => r.url === "/x.js" ? respond() : script(null, { status: 404 }) });
        const { loadOptionalScript } = await import("./index");
        await expect(loadOptionalScript("/x.js")).resolves.toBeUndefined();
        const scripts = env.document.head.childNodes;
        expect(scripts).toHaveLength(injected);
        if (injected) expect(scripts[0].src).toBe("/x.js");
    });
});
