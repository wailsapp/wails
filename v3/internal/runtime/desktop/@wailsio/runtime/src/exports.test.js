// Snapshot of the public export surface. A diff here means the package's public
// API changed: review it, then update with `npx vitest run -u`.
import { readFileSync } from "node:fs";
import { afterAll, beforeAll, describe, expect, it, vi } from "vitest";
import { install, uninstall } from "./__fixtures__/harness.js";

vi.setConfig({ testTimeout: 5000 });

const shape = (value, depth = 0) => {
    if (typeof value === "function") {
        const statics = Object.getOwnPropertyNames(value)
            .filter((k) => !["length", "name", "prototype"].includes(k)).sort();
        const proto = value.prototype
            ? Object.getOwnPropertyNames(value.prototype).filter((k) => k !== "constructor").sort()
            : [];
        const out = { type: "function", arity: value.length };
        if (statics.length) out.statics = statics;
        if (proto.length) out.prototype = proto;
        return out;
    }
    if (value && typeof value === "object" && depth < 3) {
        return Object.fromEntries(Object.keys(value).sort().map((k) => [k, shape(value[k], depth + 1)]));
    }
    return typeof value;
};

describe("public export surface", () => {
    beforeAll(() => { vi.useFakeTimers(); install(); });
    afterAll(uninstall);

    it("root entry point", async () => {
        const runtime = await import("./index");
        const { Window, Events, clientId, ...rest } = runtime;
        expect(Object.keys(runtime).sort()).toMatchSnapshot("names");
        expect(shape(rest)).toMatchSnapshot("members");
        expect(Object.keys(Window).sort()).toMatchSnapshot("Window instance members");
        const { Types, ...events } = Events;
        expect(shape(events)).toMatchSnapshot("Events members");
        expect(clientId).toHaveLength(21);
    });

    it("constant tables", async () => {
        const { objectNames, Events, Updater } = await import("./index");
        expect(objectNames).toMatchSnapshot("objectNames");
        expect(Events.Types).toMatchSnapshot("Events.Types");
        expect(Updater.Events).toMatchSnapshot("Updater.Events");
    });

    it("cancellable subpath", async () => {
        expect(shape({ ...(await import("./cancellable")) })).toMatchSnapshot();
    });

    it("plugins/vite subpath", async () => {
        const plugin = await import("./plugins/vite");
        expect(Object.keys(plugin)).toEqual(["default"]);
        expect(Object.keys(plugin.default("/bindings")).sort()).toMatchSnapshot();
    });

    it("package.json entry points and published files", () => {
        const pkg = JSON.parse(readFileSync("package.json", "utf8"));
        const { exports, files, sideEffects, types, type } = pkg;
        expect({ exports, files, sideEffects, types, type }).toMatchSnapshot();
    });
});
