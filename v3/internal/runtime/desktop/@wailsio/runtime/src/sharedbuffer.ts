import { getTransport, newRuntimeCaller, objectNames } from "./runtime.js";

// Wire method IDs shared with application/shared_buffer.go.
const Supported = 0, Acquire = 1, Release = 2, Close = 3, Accept = 4;

interface BufferEvent extends Event {
    additionalData?: { wailsSharedBuffer?: string };
    getBuffer(): ArrayBuffer;
}

interface WebView extends EventTarget {
    postMessage(message: string): void;
    releaseBuffer(buffer: ArrayBuffer): void;
}

function webview(): WebView | undefined {
    if (typeof window === "undefined" || window !== window.top || getTransport()) return;
    const view = (window as Window & { chrome?: { webview?: WebView } }).chrome?.webview;
    return typeof view?.releaseBuffer === "function" ? view : undefined;
}

function control(method: number, id?: string, lease?: string) {
    return newRuntimeCaller(objectNames.SharedBuffer)(method, { id, lease });
}

export const SharedBuffers = {
    /** Whether the calling page can receive native WebView2 shared memory. */
    async supported(): Promise<boolean> {
        return !!webview() && await control(Supported) === true;
    },
};

/** A document-owned handle returned by a Go service. */
export interface SharedBuffer {
    /** Borrow an exclusive view for a synchronous callback. Copy bytes to retain them. */
    withBytes(fn: (bytes: Uint8Array) => void): Promise<void>;
    /** Retire the allocation. Safe to call more than once. */
    close(): Promise<void>;
}

/** @internal */
export class NativeSharedBuffer implements SharedBuffer {
    private closing?: Promise<void>;
    constructor(private readonly id: string) {}

    static async accept(id: string): Promise<NativeSharedBuffer> {
        const buffer = new NativeSharedBuffer(id);
        try {
            await control(Accept, id);
            return buffer;
        } catch (err) {
            // A failed response may still have transferred ownership.
            await buffer.close().catch(() => {});
            throw err;
        }
    }

    close(): Promise<void> {
        return this.closing ??= control(Close, this.id).then(() => {}, err => {
            this.closing = undefined;
            throw err;
        });
    }

    async withBytes(fn: (bytes: Uint8Array) => void): Promise<void> {
        const view = webview();
        if (!view || this.closing) throw new Error("Shared buffer unavailable");
        const lease = Array.from(crypto.getRandomValues(new Uint8Array(16)),
            byte => byte.toString(16).padStart(2, "0")).join("");
        let notify!: () => void;
        const received = new Promise<void>(resolve => { notify = resolve; });
        let buffer: ArrayBuffer | undefined;
        const receive = (event: Event) => {
            const message = event as BufferEvent;
            if (message.additionalData?.wailsSharedBuffer !== lease) return;
            buffer = message.getBuffer();
            notify();
        };
        view.addEventListener("sharedbufferreceived", receive);
        let timer: ReturnType<typeof setTimeout> | undefined;
        try {
            // Subscribe before requesting the access turn. WebView2 can deliver
            // the native event before the HTTP acknowledgement or after it.
            let delay = 1;
            while (!await control(Acquire, this.id, lease)) {
                // Free the HTTP slot so the current borrower can return its turn.
                if (this.closing) throw new Error("Shared buffer closed");
                await new Promise(resolve => setTimeout(resolve, delay));
                delay = Math.min(50, delay * 2);
            }
            await Promise.race([received, new Promise<void>((_, reject) => {
                timer = setTimeout(() => reject(new Error("Shared buffer delivery timed out")), 30000);
            })]);
            if (this.closing) throw new Error("Shared buffer closed");
            const result: unknown = fn(new Uint8Array(buffer!));
            if (result && typeof (result as PromiseLike<unknown>).then === "function") {
                throw new TypeError("SharedBuffer.withBytes requires a synchronous callback");
            }
        } finally {
            clearTimeout(timer);
            view.removeEventListener("sharedbufferreceived", receive);
            if (buffer) {
                try {
                    view.releaseBuffer(buffer);
                    // Wake Go borrowers even when their service calls occupy
                    // every HTTP slot. The HTTP release acknowledges handoff.
                    view.postMessage(`wails:shared-buffer:release:${this.id}:${lease}`);
                    await control(Release, this.id, lease);
                } catch (error) {
                    await this.close();
                    throw error;
                }
            } else {
                // A lost acknowledgement can leave a native access turn held.
                // Retire the mapping before allowing Go to modify it again.
                await this.close();
            }
        }
    }
}
