// Stream wire format: request headers, batch layout and poll frame decoding.
// stream.test.js covers lifecycle and backpressure.
import { afterEach, describe, expect, it, vi } from "vitest";
import { flush, install, uninstall } from "./__fixtures__/harness.js";

vi.setConfig({ testTimeout: 5000 });
afterEach(uninstall);

const KIND = { DATA: 0, OPEN: 1, CLOSE: 2, ERROR: 3 };
const encode = (s) => new TextEncoder().encode(s);

/** Build a poll response body: "WS1\0", flags, count, then frames. */
function frames(list) {
    const size = 9 + list.reduce((n, [, , p]) => n + 9 + encode(p ?? "").length, 0);
    const bytes = new Uint8Array(size);
    const view = new DataView(bytes.buffer);
    bytes.set([0x57, 0x53, 0x31, 0x00, 0x00]);
    view.setUint32(5, list.length);
    let off = 9;
    for (const [conn, kind, payload = ""] of list) {
        const body = encode(payload);
        view.setUint32(off, conn);
        view.setUint8(off + 4, kind);
        view.setUint32(off + 5, body.length);
        bytes.set(body, off + 9);
        off += 9 + body.length;
    }
    return bytes;
}

async function load({ send = () => new Response(null, { status: 204 }) } = {}) {
    let deliver;
    const env = install({
        respond: (request) => request.url.endsWith("/poll")
            ? new Promise((resolve) => { deliver = resolve; })
            : send(request),
    });
    const stream = await import("./stream");
    const push = async (...list) => {
        await flush();
        deliver(new Response(frames(list)));
        await flush();
    };
    const sends = () => env.requests.filter((r) => r.url.endsWith("/send"));
    return { ...env, ...stream, push, sends, raw: (bytes) => deliver(new Response(bytes)) };
}

const headersOf = (request) => {
    const { "x-wails-stream-session": session, "x-wails-stream-generation": generation, ...rest } = request.headers;
    expect(session).toHaveLength(21);
    expect(Number(generation)).toBeGreaterThan(0);
    return rest;
};

describe("requests", () => {
    it("open, data, batch and close", async () => {
        const t = await load();
        const socket = t.Stream("tele metry");
        expect(socket.url).toBe("http://wails.localhost/wails/stream/poll#tele%20metry");
        expect(() => socket.send("early")).toThrow("Still in CONNECTING state.");
        const opened = vi.fn();
        socket.onopen = opened;
        await t.push([1, KIND.OPEN], [1, KIND.OPEN], [99, KIND.DATA, "nobody"]);
        expect(opened).toHaveBeenCalledTimes(1);
        socket.send("a");
        socket.send(new Uint8Array([98]));
        socket.send(new Uint8Array([99]).buffer);
        await flush();
        socket.send("d");
        await flush();
        socket.close(4000, "bye");
        socket.close();
        await flush();
        socket.send("after close");
        await flush();
        expect(t.sends().map((r) => ({ headers: headersOf(r), body: [...r.body] }))).toMatchSnapshot();
        const poll = t.requests.find((r) => r.url.endsWith("/poll"));
        expect(Object.keys(poll.headers).sort()).toMatchSnapshot();
    });

    it("chunks an oversized frame", async () => {
        const t = await load();
        const socket = t.Stream("big");
        await t.push([1, KIND.OPEN]);
        socket.send(new Uint8Array(512 * 1024 + 1));
        socket.send("tail");
        await flush();
        expect(t.sends().slice(1).map((r) => ({ headers: headersOf(r), bytes: r.body.byteLength }))
            .map(({ headers: { "x-wails-stream-chunk": id, ...headers }, bytes }) => ({ headers, bytes, chunked: !!id })))
            .toMatchSnapshot();
    });

    it("sends a frame too large for a batch envelope on its own", async () => {
        const t = await load();
        const socket = t.Stream("edge");
        await t.push([1, KIND.OPEN]);
        socket.send(new Uint8Array(512 * 1024));
        socket.send("x");
        await flush();
        expect(t.sends().slice(1).map((r) => [r.headers["x-wails-stream-batch"], r.body.byteLength]))
            .toEqual([[undefined, 512 * 1024], [undefined, 1]]);
    });

    it("resends only the unaccepted part of a batch", async () => {
        const replies = [[429, "1"], [429, null], [204]];
        const t = await load({
            send: (request) => {
                const [status, accepted] = request.headers["x-wails-stream-batch"] ? replies.shift() : [204];
                return new Response(null, { status, headers: accepted ? { "x-wails-stream-batch": accepted } : {} });
            },
        });
        const socket = t.Stream("s");
        await t.push([1, KIND.OPEN]);
        socket.send("a");
        socket.send("b");
        socket.send("c");
        await vi.waitFor(() => expect(replies).toHaveLength(0));
        expect(t.sends().slice(1).map((r) => r.headers["x-wails-stream-batch"])).toEqual(["3", "2", "2"]);
    });

    it.each([
        ["an impossible acknowledgement", () => new Response(null, { status: 429, headers: { "x-wails-stream-batch": "9" } }), "invalid stream batch acknowledgement"],
        ["a rejected batch", () => new Response("batch refused", { status: 400 }), "batch refused"],
    ])("fails the connection on %s", async (_, reply, reason) => {
        const t = await load({ send: (r) => r.headers["x-wails-stream-batch"] ? reply() : new Response(null, { status: 204 }) });
        const socket = t.Stream("s");
        await t.push([1, KIND.OPEN]);
        const closed = new Promise((resolve) => { socket.onclose = resolve; });
        socket.send("a");
        socket.send("b");
        await expect(closed).resolves.toMatchObject({ code: 1006, reason, wasClean: false });
    });

    it("fails the connection when the open request is refused", async () => {
        const t = await load({ send: () => new Response("unknown stream", { status: 404 }) });
        const socket = t.Stream("nope");
        const closed = new Promise((resolve) => { socket.onclose = resolve; });
        await expect(closed).resolves.toMatchObject({ code: 1006, reason: "unknown stream" });
    });
});

describe("inbound frames", () => {
    it("delivers data as ArrayBuffer or Blob, then close", async () => {
        const t = await load();
        const socket = t.Stream("s");
        const seen = [];
        socket.onmessage = (ev) => seen.push(ev.data);
        const closed = vi.fn();
        socket.onclose = closed;
        await t.push([1, KIND.DATA, "before open"]);
        await t.push([1, KIND.OPEN], [1, KIND.DATA, "hi"]);
        socket.binaryType = "blob";
        await t.push([1, KIND.DATA, "yo"]);
        await t.push([1, KIND.CLOSE]);
        expect(seen).toHaveLength(2);
        expect(new TextDecoder().decode(seen[0])).toBe("hi");
        expect(await seen[1].text()).toBe("yo");
        expect(closed.mock.calls[0][0]).toMatchObject({ code: 1000, reason: "", wasClean: true });
    });

    it("turns an error frame into error then close 1006", async () => {
        const t = await load();
        const socket = t.Stream("s");
        const events = [];
        socket.onerror = () => events.push("error");
        socket.onclose = (ev) => events.push([ev.code, ev.reason]);
        await t.push([1, KIND.ERROR, "handler failed"]);
        expect(events).toEqual(["error", [1006, "handler failed"]]);
    });

    it.each([
        ["a short body", new Uint8Array(4)],
        ["a bad magic number", new Uint8Array(9)],
        ["an unknown kind", frames([[1, 7]])],
        ["trailing bytes", new Uint8Array([...frames([[1, KIND.OPEN]]), 0])],
    ])("closes with 1002 on %s", async (_, body) => {
        const t = await load();
        const socket = t.Stream("s");
        const closed = new Promise((resolve) => { socket.onclose = resolve; });
        await flush();
        t.raw(body);
        await expect(closed).resolves.toMatchObject({ code: 1002, reason: "unrecognised stream framing" });
    });

    it("JSONStream parses messages, stringifies sends and reports bad JSON", async () => {
        const t = await load();
        const socket = t.JSONStream("j");
        const seen = [];
        socket.onmessage = (ev) => seen.push(ev.data);
        socket.onerror = () => seen.push("error");
        await t.push([1, KIND.OPEN], [1, KIND.DATA, '{"a":1}'], [1, KIND.DATA, "{"]);
        socket.send({ b: 2 });
        await flush();
        expect(seen).toEqual([{ a: 1 }, "error"]);
        expect(new TextDecoder().decode(t.sends().at(-1).body)).toBe('{"b":2}');
    });

    it("handler properties replace and clear listeners", async () => {
        const t = await load();
        const socket = t.Stream("s");
        const first = vi.fn();
        socket.onopen = first;
        socket.onopen = "not a function";
        expect(socket.onopen).toBeNull();
        await t.push([1, KIND.OPEN]);
        expect(first).not.toHaveBeenCalled();
    });
});

describe("server mode", () => {
    it("uses the installed stream factory", async () => {
        const t = await load();
        const fake = { send() {} };
        const factory = vi.fn(() => fake);
        t.window._wails.streamFactory = factory;
        expect(t.Stream("x")).toBe(fake);
        expect(factory).toHaveBeenCalledWith("x");
    });
});
