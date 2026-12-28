//go:build linux

package linux

import _ "embed"

// requestBodyShimJS keeps Blob and FormData bodies away from
// webkit_uri_scheme_request_get_http_body, which segfaults on them.
//
//go:embed request_body_shim.js
var requestBodyShimJS string
