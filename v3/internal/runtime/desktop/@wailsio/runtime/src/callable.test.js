// @vitest-environment node
import { afterEach, describe, expect, it, vi } from "vitest";

afterEach(() => vi.unstubAllGlobals());

async function load() {
    vi.resetModules();
    return (await import("./callable")).default;
}

const samples = () => ({
    function: function () {},
    arrow: () => {},
    async: async () => {},
    generator: function* () {},
    class: class {},
    object: {},
    array: [],
    string: "s",
    number: 1,
    null: null,
    undefined: undefined,
    regexp: /x/,
});

const classify = (isCallable) => Object.entries(samples()).filter(([, v]) => isCallable(v)).map(([k]) => k);

describe("isCallable", () => {
    it("accepts functions but not classes (Reflect.apply path)", async () => {
        expect(classify(await load())).toEqual(["function", "arrow", "async", "generator"]);
    });

    it("gives the same answers without Reflect", async () => {
        vi.stubGlobal("Reflect", undefined);
        const isCallable = await load();
        vi.unstubAllGlobals();
        expect(classify(isCallable)).toEqual(["function", "arrow", "async", "generator"]);
    });
});
