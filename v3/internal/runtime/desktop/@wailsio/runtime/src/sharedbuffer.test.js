import { afterEach, expect, it, vi } from "vitest";
import { Call } from "./calls.js";
import { SharedBuffers } from "./sharedbuffer.js";

afterEach(() => {
    vi.unstubAllGlobals();
    delete window.chrome;
});

it.each(["before", "after"])("reads a view delivered %s the grant response and detaches it", async order => {
    const view = new EventTarget();
    window.chrome = { webview: view };
    window.top = window;
    const memory = new Uint8Array([42]);
    view.postMessage = vi.fn();
    view.releaseBuffer = buffer => structuredClone(buffer, { transfer: [buffer] });
    const operations = [];
    vi.stubGlobal("fetch", async (_, init) => {
        const { object, method, args } = JSON.parse(init.body);
        if (object === 0) return new Response("buffer-id", { headers: { "Content-Type": "application/vnd.wails.shared-buffer" } });
        operations.push(method);
        if (method === 1) {
            const deliver = () => view.dispatchEvent(Object.assign(new Event("sharedbufferreceived"), {
                additionalData: { wailsSharedBuffer: args.lease }, getBuffer: () => memory.buffer,
            }));
            if (order === "before") deliver();
            else setTimeout(deliver, 0);
        }
        return Response.json(true);
    });
    expect(await SharedBuffers.supported()).toBe(true);
    const handle = await Call({ methodName: "Frames.Open" });
    let borrowed;
    await expect(handle.withBytes(bytes => {
        borrowed = bytes;
        expect(bytes[0]).toBe(42);
        throw new Error("callback failed");
    })).rejects.toThrow("callback failed");
    expect(borrowed.byteLength).toBe(0);
    expect(view.postMessage).toHaveBeenCalledOnce();
    await Promise.all([handle.close(), handle.close()]);
    expect(operations).toEqual([0, 4, 1, 2, 3]);
});
