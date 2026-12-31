// Native message bridge selection, environment predicates and flags.
import { afterEach, describe, expect, it, vi } from "vitest";
import { install, uninstall } from "./__fixtures__/harness.js";

afterEach(uninstall);
vi.setConfig({ testTimeout: 5000 });

describe("invoke bridge", () => {
    it.each(["webview2", "webkit", "android"])("posts through the %s channel", async (bridge) => {
        const env = install({ bridge });
        const System = await import("./system");
        System.invoke("wails:drag");
        expect(env.messages).toEqual(["wails:drag"]);
    });

    it("JSON encodes non-strings for Android only", async () => {
        const env = install({ bridge: "android" });
        const System = await import("./system");
        System.invoke({ a: 1 });
        expect(env.messages).toEqual(['{"a":1}']);
    });

    it("warns and drops messages in a plain browser", async () => {
        const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
        const env = install({ bridge: "none" });
        const System = await import("./system");
        expect(() => System.invoke("x")).not.toThrow();
        expect(env.messages).toEqual([]);
        expect(warn.mock.calls[0][0]).toContain("Browser Environment Detected");
    });

    it("treats a throwing bridge probe as no bridge", async () => {
        vi.spyOn(console, "warn").mockImplementation(() => {});
        install({
            bridge: "none",
            setup: (window) => Object.defineProperty(window, "chrome", { get() { throw new Error("denied"); } }),
        });
        const System = await import("./system");
        expect(() => System.invoke("x")).not.toThrow();
    });
});

describe("environment predicates", () => {
    const names = [
        "IsWindows", "IsLinux", "IsMac", "IsIOS", "IsAndroid", "IsMobile",
        "IsDesktop", "IsAMD64", "IsARM", "IsARM64", "IsDebug",
    ];

    it.each([
        ["no environment", undefined],
        ["windows/amd64 debug", { OS: "windows", Arch: "amd64", Debug: true }],
        ["linux/arm", { OS: "linux", Arch: "arm" }],
        ["darwin/arm64", { OS: "darwin", Arch: "arm64" }],
        ["ios", { OS: "ios" }],
        ["android", { OS: "android" }],
    ])("%s", async (_, environment) => {
        const env = install();
        const System = await import("./system");
        env.window._wails = { environment };
        expect(names.filter((n) => System[n]())).toMatchSnapshot();
    });
});

describe("GetFlag", () => {
    it("reads window._wails.flags and throws when there are none", async () => {
        const env = install();
        const { GetFlag } = await import("./flags");
        expect(() => GetFlag("a")).toThrow("Unable to retrieve flag 'a'");
        env.window._wails = { flags: { a: 1 } };
        expect(GetFlag("a")).toBe(1);
        expect(GetFlag("b")).toBeUndefined();
    });
});
