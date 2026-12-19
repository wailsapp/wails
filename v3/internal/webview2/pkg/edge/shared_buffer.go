//go:build windows

package edge

import (
	"unsafe"

	wv "github.com/wailsapp/wails/v3/internal/webview2/pkg/webview2"
	"golang.org/x/sys/windows"
)

// sharedBufferInterfaces queries the environment and the controller's actual
// webview. Both returned references belong to the caller (UI apartment).
func (e *Chromium) sharedBufferInterfaces() (*wv.ICoreWebView2Environment12, *wv.ICoreWebView2_17) {
	if e == nil || e.shuttingDown || e.environment == nil || e.webview == nil {
		return nil, nil
	}
	var env *wv.ICoreWebView2Environment12
	iid := NewGUID("{f503db9b-739f-48dd-b151-fdfcf253f54e}")
	unknown := (*IUnknown)(unsafe.Pointer(e.environment))
	unknown.Vtbl.QueryInterface.Call(uintptr(unsafe.Pointer(unknown)), uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&env)))
	if env == nil {
		return nil, nil
	}
	view := (*wv.ICoreWebView2)(unsafe.Pointer(e.webview)).GetICoreWebView2_17()
	if view == nil {
		env.Vtbl.CallRelease(unsafe.Pointer(env))
		return nil, nil
	}
	return env, view
}

func (e *Chromium) SupportsSharedBuffers() bool {
	env, view := e.sharedBufferInterfaces()
	if env == nil {
		return false
	}
	env.Vtbl.CallRelease(unsafe.Pointer(env))
	view.Vtbl.CallRelease(unsafe.Pointer(view))
	return true
}

// SharedBufferMapping keeps the COM references and the native allocation alive.
// All methods except access to Bytes must run on the creating apartment.
type SharedBufferMapping struct {
	Bytes  []byte
	buffer *wv.ICoreWebView2SharedBuffer
	view   *wv.ICoreWebView2_17
}

func (e *Chromium) CreateSharedBuffer(size int) (*SharedBufferMapping, error) {
	if size <= 0 || int64(size) >= 1<<31 {
		return nil, windows.Errno(windows.E_INVALIDARG)
	}
	env, view := e.sharedBufferInterfaces()
	if env == nil {
		return nil, UnsupportedCapabilityError
	}
	defer env.Vtbl.CallRelease(unsafe.Pointer(env))
	var buffer *wv.ICoreWebView2SharedBuffer
	// CreateSharedBuffer takes UINT64 by value, including two stack words on x86.
	var hr uintptr
	if unsafe.Sizeof(uintptr(0)) == 4 {
		hr, _, _ = env.Vtbl.CreateSharedBuffer.Call(uintptr(unsafe.Pointer(env)), uintptr(size), 0, uintptr(unsafe.Pointer(&buffer)))
	} else {
		hr, _, _ = env.Vtbl.CreateSharedBuffer.Call(uintptr(unsafe.Pointer(env)), uintptr(size), uintptr(unsafe.Pointer(&buffer)))
	}
	if hr != 0 {
		view.Vtbl.CallRelease(unsafe.Pointer(view))
		return nil, windows.Errno(hr)
	}
	mapping := &SharedBufferMapping{buffer: buffer, view: view}
	ptr, err := buffer.GetBuffer()
	if err != nil {
		mapping.Close()
		return nil, err
	}
	mapping.Bytes = unsafe.Slice(ptr, size)
	return mapping, nil
}

func (m *SharedBufferMapping) Post(metadata string) error {
	return m.view.PostSharedBufferToScript(m.buffer, wv.COREWEBVIEW2_SHARED_BUFFER_ACCESS_READ_WRITE, metadata)
}

func (m *SharedBufferMapping) Close() {
	m.Bytes = nil
	m.buffer.Close()
	m.buffer.Vtbl.CallRelease(unsafe.Pointer(m.buffer))
	m.view.Vtbl.CallRelease(unsafe.Pointer(m.view))
}
