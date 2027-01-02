package webview

import (
	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
	"io"
)

type Request interface {
	URL() (string, error)
	Method() (string, error)
	Header() (assethttp.Header, error)
	Body() (io.ReadCloser, error)

	Response() ResponseWriter

	Close() error
}
