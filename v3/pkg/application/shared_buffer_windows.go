//go:build windows && !server

package application

import (
	"net/url"
	"strings"

	"github.com/wailsapp/wails/v3/internal/assetserver"
	"github.com/wailsapp/wails/v3/internal/webview2/pkg/edge"
)

// ContentLoading fires after the top-level document is committed and before its
// scripts execute. All accesses to w.bufferDocument run on the UI apartment.
func (w *windowsWebviewWindow) sharedBufferContentLoading(sender *edge.ICoreWebView2) {
	w.retireSharedBuffers()
	source, err := sender.GetSource()
	if err != nil {
		return
	}
	page, err := url.Parse(source)
	if err != nil {
		return
	}
	local, err := assetserver.GetStartURL("")
	if err != nil {
		return
	}
	origin, err := url.Parse(local)
	if err != nil || page.Scheme != origin.Scheme || page.Host != origin.Host {
		return
	}

	doc := &sharedBufferDocument{buffers: make(map[string]*SharedBuffer)}
	doc.supported = func() bool {
		return InvokeSyncWithResult(func() bool {
			return w.bufferDocument == doc && w.chromium.SupportsSharedBuffers()
		})
	}
	doc.allocate = func(size int) (*sharedMapping, error) {
		return InvokeSyncWithResultAndError(func() (*sharedMapping, error) {
			if w.bufferDocument != doc {
				return nil, ErrSharedBufferClosed
			}
			native, err := w.chromium.CreateSharedBuffer(size)
			if err == edge.UnsupportedCapabilityError {
				return nil, ErrSharedBufferUnsupported
			}
			if err != nil {
				return nil, err
			}
			return &sharedMapping{
				bytes: native.Bytes,
				post: func(lease string) error {
					return InvokeSyncWithError(func() error {
						if native == nil || w.bufferDocument != doc {
							return ErrSharedBufferClosed
						}
						// lease has been validated as 32 hex digits.
						return native.Post(`{"wailsSharedBuffer":"` + lease + `"}`)
					})
				},
				close: func() {
					InvokeSync(func() { native.Close(); native = nil })
				},
			}, nil
		})
	}
	w.bufferOrigin = origin.Scheme + "://" + origin.Host
	w.bufferDocument = doc
}

func (w *windowsWebviewWindow) retireSharedBuffers() {
	doc := w.bufferDocument
	w.bufferDocument = nil
	if doc != nil {
		doc.retire()
	}
}

// Return the access turn on WebView2 IPC as well as the acknowledged HTTP
// path. Concurrent service calls waiting in WithBytes can occupy every HTTP
// slot, so releasing their gate must be possible without a free slot.
func (w *windowsWebviewWindow) returnSharedBufferLease(message, source string) {
	doc := w.bufferDocument
	page, err := url.Parse(source)
	if doc == nil || err != nil || page.Scheme+"://"+page.Host != w.bufferOrigin {
		return
	}
	id, lease, ok := strings.Cut(message, ":")
	if !ok {
		return
	}
	doc.mu.Lock()
	buffer := doc.buffers[id]
	doc.mu.Unlock()
	if buffer != nil {
		buffer.state.releaseLease(lease)
	}
}
