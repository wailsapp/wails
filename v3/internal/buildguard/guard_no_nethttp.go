//go:build wails_no_nethttp && (server || mcp || !production)

package buildguard

// Building with -tags wails_no_nethttp requires -tags production and is incompatible
// with -tags server and -tags mcp, which require net/http.
var _ = build_tag_wails_no_nethttp_requires_production_and_cannot_combine_with_server_or_mcp
