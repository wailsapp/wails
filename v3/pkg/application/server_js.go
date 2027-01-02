//go:build js && server

package application

// A web page cannot be a server. Build either with GOOS=js or with -tags server.
var _ = server_mode_does_not_work_with_GOOS_js
