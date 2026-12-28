// WebKitGTK crashes the whole process when the native side asks for the body of a
// wails:// request that is backed by a Blob or FormData. Read such bodies into an
// ArrayBuffer before WebKit sees them. Other schemes and body types are untouched.
(function () {
    "use strict";

    function isWailsURL(url) {
        try {
            return new URL(url, window.location.href).protocol === "wails:";
        } catch (_) {
            return false;
        }
    }

    function needsBuffering(body) {
        return body instanceof Blob || body instanceof FormData;
    }

    // Must be called synchronously so later changes to a FormData are not sent.
    function encode(body) {
        if (body instanceof Blob) {
            return {type: body.type, bytes: body.arrayBuffer()};
        }
        var response = new Response(body);
        return {type: response.headers.get("Content-Type"), bytes: response.arrayBuffer()};
    }

    var originalFetch = window.fetch;
    window.fetch = function (input, init) {
        var request = input instanceof Request ? input : null;
        if (!isWailsURL(request ? request.url : String(input))) {
            return originalFetch.apply(this, arguments);
        }

        var self = this;
        var body = init ? init.body : null;
        try {
            if (needsBuffering(body)) {
                var headers = new Headers(init.headers || (request ? request.headers : undefined));
                var encoded = encode(body);
                if (encoded.type && !headers.has("Content-Type")) {
                    headers.set("Content-Type", encoded.type);
                }
                return encoded.bytes.then(function (bytes) {
                    return originalFetch.call(self, input, Object.assign({}, init, {body: bytes, headers: headers}));
                });
            }
            // A Request built by the caller hides what its body was made from.
            if (request && body == null && request.method !== "GET" && request.method !== "HEAD") {
                var pending = new Request(request, init);
                return pending.clone().arrayBuffer().then(function (bytes) {
                    return originalFetch.call(self, new Request(pending, {body: bytes}));
                });
            }
        } catch (error) {
            return Promise.reject(error);
        }
        return originalFetch.apply(this, arguments);
    };

    var proto = window.XMLHttpRequest.prototype;
    var originalOpen = proto.open;
    var originalSetRequestHeader = proto.setRequestHeader;
    var originalSend = proto.send;
    var originalAbort = proto.abort;
    var states = new WeakMap();

    proto.open = function (method, url, async) {
        var result = originalOpen.apply(this, arguments);
        states.set(this, {
            wails: isWailsURL(String(url)),
            async: arguments.length < 3 || !!async,
            hasContentType: false,
            pending: false
        });
        return result;
    };

    proto.setRequestHeader = function (name) {
        var result = originalSetRequestHeader.apply(this, arguments);
        var state = states.get(this);
        if (state && String(name).toLowerCase() === "content-type") {
            state.hasContentType = true;
        }
        return result;
    };

    function fail(xhr, type) {
        xhr.dispatchEvent(new ProgressEvent(type));
        xhr.dispatchEvent(new ProgressEvent("loadend"));
    }

    proto.send = function (body) {
        var xhr = this;
        var state = states.get(xhr);
        if (state && state.pending) {
            throw new DOMException("send() has already been called", "InvalidStateError");
        }
        if (!state || !state.wails || !needsBuffering(body)) {
            return originalSend.apply(xhr, arguments);
        }
        if (!state.async) {
            // There is no way to read the body synchronously.
            throw new DOMException("Synchronous requests cannot send a Blob or FormData body on Linux", "NotSupportedError");
        }

        var encoded = encode(body);
        state.pending = true;
        // open() and abort() replace or clear the state, which cancels this send.
        encoded.bytes.then(function (bytes) {
            if (states.get(xhr) !== state || !state.pending) {
                return;
            }
            state.pending = false;
            if (encoded.type && !state.hasContentType) {
                originalSetRequestHeader.call(xhr, "Content-Type", encoded.type);
            }
            originalSend.call(xhr, bytes);
        }).catch(function () {
            if (states.get(xhr) !== state) {
                return;
            }
            state.pending = false;
            originalAbort.call(xhr);
            fail(xhr, "error");
        });
    };

    proto.abort = function () {
        var state = states.get(this);
        var wasPending = state && state.pending;
        if (wasPending) {
            state.pending = false;
        }
        var result = originalAbort.apply(this, arguments);
        if (wasPending) {
            // WebKit has not seen send() yet, so it raises no events itself.
            fail(this, "abort");
        }
        return result;
    };
})();
