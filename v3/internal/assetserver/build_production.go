//go:build production || wails_no_nethttp

package assetserver

import (
	"io/fs"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

func NewAssetFileServerHandler(vfs fs.FS) assethttp.Handler {
	return newAssetFileServerFS(vfs)
}

func GetDevServerURL() string {
	return ""
}
