// The typed-events Vite plugin (./plugins/vite).
import { describe, expect, it } from "vitest";
import plugin from "./plugins/vite";

async function build(resolutions) {
    const instance = plugin("/bindings");
    const errors = [];
    const context = {
        resolve: async (id) => id in resolutions ? resolutions[id] : { id: `resolved:${id}` },
        error: (message) => errors.push(message),
    };
    await instance.buildStart.call(context);
    return { instance, errors };
}

const BINDINGS = "/bindings/github.com/wailsapp/wails/v3/internal/eventcreate";
const RUNTIME = "resolved:@wailsio/runtime";

describe("wails-typed-events plugin", () => {
    it("redirects the runtime's ./events.js import to a virtual module", async () => {
        const { instance, errors } = await build({});
        expect(errors).toEqual([]);
        expect(instance.resolveId.order).toBe("pre");
        const id = instance.resolveId.handler("./events.js", RUNTIME);
        expect(instance.load(id)).toMatchSnapshot();
        expect(instance.resolveId.handler("./events.js", "other")).toBeUndefined();
        expect(instance.resolveId.handler("./other.js", RUNTIME)).toBeUndefined();
        expect(instance.load("other")).toBeUndefined();
    });

    it.each([
        ["missing bindings", { [BINDINGS]: null }],
        ["external bindings", { [BINDINGS]: { external: true } }],
        ["unresolvable events module", { "./events.js": null }],
    ])("reports %s", async (_, resolutions) => {
        const { errors } = await build(resolutions);
        expect(errors).toMatchSnapshot();
    });

    it("stays quiet when the runtime itself is not resolvable", async () => {
        const { instance, errors } = await build({ "@wailsio/runtime": null });
        expect(errors).toEqual([]);
        // CURRENT behaviour: the guards compare with null while the unset ids are
        // undefined, so an import without an importer is still redirected.
        expect(instance.resolveId.handler("./events.js", undefined)).toBe("\0wailsio_runtime_events_typed");
    });
});
