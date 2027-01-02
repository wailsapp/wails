package assetserver

import (
	"context"
	"log/slog"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

const (
	HeaderHost          = "Host"
	HeaderContentType   = "Content-Type"
	HeaderContentLength = "Content-Length"
	HeaderUserAgent     = "User-Agent"
	// TODO: Is this needed?
	HeaderCacheControl = "Cache-Control"
	HeaderUpgrade      = "Upgrade"

	WailsUserAgentValue = "wails.io"
)

type assetServerLogger struct{}

var assetServerLoggerKey assetServerLogger

// ServeFile writes the provided blob to rw as an HTTP 200 response, ensuring appropriate
// Content-Length and Content-Type headers are set.
//
// If the Content-Type header is not already present, ServeFile determines an appropriate
// MIME type from the filename and blob and sets the Content-Type header. It then writes
// the 200 status and the blob body to the response, returning any error encountered while
// writing the body.
func ServeFile(rw assethttp.ResponseWriter, filename string, blob []byte) error {
	header := rw.Header()
	header.Set(HeaderContentLength, strconv.Itoa(len(blob)))
	if mimeType := header.Get(HeaderContentType); mimeType == "" {
		mimeType = GetMimetype(filename, blob)
		header.Set(HeaderContentType, mimeType)
	}

	rw.WriteHeader(assethttp.StatusOK)
	_, err := rw.Write(blob)
	return err
}

func isWebSocket(req *assethttp.Request) bool {
	upgrade := req.Header.Get(HeaderUpgrade)
	return strings.EqualFold(upgrade, "websocket")
}

func contextWithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, assetServerLoggerKey, logger)
}

func logInfo(ctx context.Context, message string, args ...interface{}) {
	if logger, _ := ctx.Value(assetServerLoggerKey).(*slog.Logger); logger != nil {
		logger.InfoContext(ctx, message, args...)
	}
}

func logError(ctx context.Context, message string, args ...interface{}) {
	if logger, _ := ctx.Value(assetServerLoggerKey).(*slog.Logger); logger != nil {
		logger.ErrorContext(ctx, message, args...)
	}
}
