package webview

import (
	"io"
	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

type Request interface {
	URL() (string, error)
	Method() (string, error)
	Header() (assethttp.Header, error)
	Body() (io.ReadCloser, error)

	Response() ResponseWriter

	Close() error
}
