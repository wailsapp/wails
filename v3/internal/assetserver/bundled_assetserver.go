package assetserver

import (
	"io/fs"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
	"github.com/wailsapp/wails/v3/internal/assetserver/bundledassets"
)

type BundledAssetServer struct {
	handler assethttp.Handler
}

func NewBundledAssetFileServerHandler(fs fs.FS) *BundledAssetServer {
	return &BundledAssetServer{
		handler: NewAssetFileServerHandler(fs),
	}
}

func (b *BundledAssetServer) ServeAsset(rw assethttp.ResponseWriter, req *assethttp.Request) {
	if strings.HasPrefix(req.URL.Path, "/wails/") {
		switch req.URL.Path {
		case "/wails/runtime.js":
			rw.Header().Set("Content-Type", "application/javascript")
			rw.Header().Set(HeaderContentLength, strconv.Itoa(len(bundledassets.RuntimeJS)))
			if req.Method == assethttp.MethodHead {
				rw.WriteHeader(assethttp.StatusOK)
				return
			}
			rw.Write([]byte(bundledassets.RuntimeJS))
			return
		}
		assethttp.NotFound(rw, req)
		return
	}
	b.handler.ServeAsset(rw, req)
}
