(function () {
    "use strict";

    if (globalThis.__wailsLinuxBlobBodyFetchShim) return;
    globalThis.__wailsLinuxBlobBodyFetchShim = true;

    var originalFetch = globalThis.fetch;
    if (typeof originalFetch !== "function") return;

    function targetsWailsScheme(input) {
        try {
            var value = input instanceof Request ? input.url : String(input);
            return new URL(value, globalThis.location.href).protocol === "wails:";
        } catch (_) {
            return false;
        }
    }

    // WebKitGTK reads the File entries of a FormData by their path when it
    // serialises the FormData. The sandboxed web process of webkitgtk-6.0
    // cannot open that path, so the read fails with "Unable to read form data
    // file". File.arrayBuffer() does not go through the path, so copy each
    // file into memory before serialising the FormData. The entries are read
    // before the first await, so the request carries the form as it was when
    // fetch was called, as it would without the shim.
    async function copyFormDataFiles(form) {
        var entries = Array.from(form.entries());
        var copy = new FormData();
        for (var i = 0; i < entries.length; i++) {
            var value = entries[i][1];
            if (value instanceof File) {
                value = new File([await value.arrayBuffer()], value.name, {
                    type: value.type,
                    lastModified: value.lastModified
                });
            }
            copy.append(entries[i][0], value);
        }
        return copy;
    }

    globalThis.fetch = async function (input, init) {
        if (!targetsWailsScheme(input)) {
            return originalFetch.apply(this, arguments);
        }

        var request = input instanceof Request ? input : null;
        var hasInitBody = init && ("body" in init);
        var hasInitHeaders = init && Object.prototype.hasOwnProperty.call(init, "headers");
        var body = hasInitBody ? init.body : null;
        var headers;
        var bytes;

        if (body instanceof Blob) {
            headers = new Headers(hasInitHeaders ? init.headers : request ? request.headers : undefined);
            if (body.type && !headers.has("Content-Type")) {
                headers.set("Content-Type", body.type);
            }
            bytes = await body.arrayBuffer();
        } else if (body instanceof FormData) {
            headers = new Headers(hasInitHeaders ? init.headers : request ? request.headers : undefined);
            var encoded = new Response(await copyFormDataFiles(body));
            var contentType = encoded.headers.get("Content-Type");
            if (contentType && !headers.has("Content-Type")) {
                headers.set("Content-Type", contentType);
            }
            bytes = await encoded.arrayBuffer();
        } else if (request && !hasInitBody && request.body) {
            var requestInit = Object.assign({}, init, {
                body: await request.clone().arrayBuffer()
            });
            var convertedRequest = new Request(request, requestInit);
            return originalFetch.call(this, convertedRequest);
        } else {
            return originalFetch.apply(this, arguments);
        }

        var converted = Object.assign({}, init, {body: bytes, headers: headers});
        return originalFetch.call(this, input, converted);
    };
})();
