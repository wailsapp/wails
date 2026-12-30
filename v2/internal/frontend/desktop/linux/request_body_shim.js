// WebKitGTK crashes the whole process when the native side asks for the body of a
// wails:// request that is backed by a Blob, including one inside FormData. Read
// such bodies into an ArrayBuffer before WebKit sees them.
(function () {
    "use strict";

    function isWailsURL(url) {
        try {
            return new URL(url, window.document.baseURI).protocol === "wails:";
        } catch (_) {
            return false;
        }
    }

    // Not instanceof: the object may come from another frame.
    function kind(value) {
        return Object.prototype.toString.call(value).slice(8, -1);
    }

    // Only bodies backed by a Blob crash. FormData made of text and unfilled file
    // inputs (an empty file with no name) works natively.
    function needsBuffering(body) {
        var type = kind(body);
        if (type === "FormData") {
            return Array.from(body.values()).some(function (value) {
                return typeof value !== "string" && (value.size > 0 || value.name !== "");
            });
        }
        return type === "Blob" || type === "File";
    }

    // Must be called synchronously so later changes to a FormData are not sent.
    function encode(body) {
        if (kind(body) !== "FormData") {
            return {type: body.type, bytes: body.arrayBuffer()};
        }
        var response = new Response(body);
        return {type: response.headers.get("Content-Type"), bytes: response.arrayBuffer()};
    }

    var originalFetch = window.fetch;
    window.fetch = function (input, init) {
        var self = this;
        var request;
        var affected;
        try {
            var isRequest = kind(input) === "Request";
            var body = init ? init.body : null;
            affected = needsBuffering(body);
            // What a Request's body was made from is hidden, so read every one.
            if (!(affected || (isRequest && body == null)) || !isWailsURL(isRequest ? input.url : input)) {
                return originalFetch.apply(this, arguments);
            }
            // Applies init now, the way fetch would, including later-changed objects.
            request = new Request(input, init);
        } catch (error) {
            return Promise.reject(error);
        }
        // fetch rejects an aborted request, so do not read its body first.
        if (request.signal.aborted) {
            return originalFetch.call(self, request);
        }
        // A request without a body must not gain one. An empty Blob still is a body,
        // and crashes like any other, so the byte count cannot tell them apart.
        if (request.method === "GET" || request.method === "HEAD" || request.body === null) {
            return originalFetch.call(self, request);
        }
        // Reading can take a while, and an abort must not wait for it.
        var signal = request.signal;
        var onAbort;
        var aborted = new Promise(function (_, reject) {
            onAbort = function () {
                reject(signal.reason !== undefined ? signal.reason : new DOMException("The operation was aborted.", "AbortError"));
            };
            signal.addEventListener("abort", onAbort);
        });
        var read = request.clone().arrayBuffer();
        return Promise.race([read, aborted]).finally(function () {
            signal.removeEventListener("abort", onAbort);
        }).then(function (bytes) {
            // Any init resets the referrer and its policy unless they are repeated.
            return originalFetch.call(self, new Request(request, {
                body: bytes,
                referrer: request.referrer,
                referrerPolicy: request.referrerPolicy
            }));
        });
    };

    var proto = window.XMLHttpRequest.prototype;
    var originalOpen = proto.open;
    var originalSetRequestHeader = proto.setRequestHeader;
    var originalSend = proto.send;
    var originalAbort = proto.abort;
    var states = new WeakMap();

    proto.open = function (method, url, async) {
        // Native open() fires readystatechange before it returns, and a handler
        // may call send() there, so the state has to be in place first.
        var previous = states.get(this);
        states.set(this, {
            wails: isWailsURL(url),
            // send() ignores the body of these.
            bodyless: /^(get|head)$/i.test(method),
            async: arguments.length < 3 || !!async,
            hasContentType: false,
            // Identifies the send() whose body is still being read.
            pending: null,
            // Set once the native send() has been called.
            sent: false
        });
        try {
            return originalOpen.apply(this, arguments);
        } catch (error) {
            states.set(this, previous);
            throw error;
        }
    };

    proto.setRequestHeader = function (name) {
        var state = states.get(this);
        if (state && state.pending) {
            throw new DOMException("send() has already been called", "InvalidStateError");
        }
        var result = originalSetRequestHeader.apply(this, arguments);
        if (state && String(name).toLowerCase() === "content-type") {
            state.hasContentType = true;
        }
        return result;
    };

    function fail(xhr, type) {
        xhr.dispatchEvent(new ProgressEvent(type));
        xhr.dispatchEvent(new ProgressEvent("loadend"));
    }

    // Called before the native send(), as its events may call send() again.
    function nativeSend(xhr, state, args) {
        var sent = state.sent;
        state.sent = true;
        try {
            return originalSend.apply(xhr, args);
        } catch (error) {
            state.sent = sent;
            throw error;
        }
    }

    proto.send = function (body) {
        var xhr = this;
        var state = states.get(xhr);
        if (state && state.pending) {
            throw new DOMException("send() has already been called", "InvalidStateError");
        }
        if (!state || !state.wails) {
            return originalSend.apply(xhr, arguments);
        }
        if (state.bodyless || !needsBuffering(body)) {
            return nativeSend(xhr, state, arguments);
        }
        // Native send() would only throw after the body had been read.
        if (state.sent) {
            throw new DOMException("send() has already been called", "InvalidStateError");
        }
        if (!state.async) {
            // There is no way to read the body synchronously.
            throw new DOMException("Synchronous requests cannot send a Blob or FormData body on Linux", "NotSupportedError");
        }

        var encoded = encode(body);
        state.pending = encoded;
        // open() replaces the state and abort() clears pending, which cancels this send.
        encoded.bytes.then(function (bytes) {
            if (states.get(xhr) !== state || state.pending !== encoded) {
                return;
            }
            state.pending = null;
            if (encoded.type && !state.hasContentType) {
                originalSetRequestHeader.call(xhr, "Content-Type", encoded.type);
            }
            nativeSend(xhr, state, [bytes]);
        }).catch(function () {
            if (states.get(xhr) !== state || state.pending !== encoded) {
                return;
            }
            state.pending = null;
            originalAbort.call(xhr);
            fail(xhr, "error");
        });
    };

    proto.abort = function () {
        var state = states.get(this);
        var wasPending = state && state.pending;
        if (wasPending) {
            state.pending = null;
        }
        var result = originalAbort.apply(this, arguments);
        if (wasPending) {
            // WebKit has not seen send() yet, so it raises no events itself.
            fail(this, "abort");
        }
        return result;
    };
})();
