//go:build windows

package clipboard

import (
	"bytes"
	"fmt"
	"golang.org/x/sys/windows"
	"runtime"
	"sort"
	"unsafe"
)

func windowsFormat(name string) (uintptr, error) {
	if name == "text/plain" {
		return unicodeText, nil
	}
	switch name {
	case "text/html":
		name = "HTML Format"
	case "text/rtf":
		name = "Rich Text Format"
	}
	text, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	id, err := checked(user32.NewProc("RegisterClipboardFormatW"), uintptr(unsafe.Pointer(text)))
	runtime.KeepAlive(text)
	return id, err
}
func readWindowsFormats(preferred []string) (format string, data []byte, err error) {
	api := nativeWindowsAPI()
	err = withWindowsClipboard(api, func() error {
		for _, name := range preferred {
			id, e := windowsFormat(name)
			if e != nil {
				return e
			}
			available, _, _ := user32.NewProc("IsClipboardFormatAvailable").Call(id)
			if available == 0 {
				continue
			}
			h, e := checked(user32.NewProc("GetClipboardData"), id)
			if e != nil {
				return e
			}
			size := api.size(h)
			if size == 0 || size > maxClipboardBytes {
				return fmt.Errorf("invalid clipboard payload size: %d", size)
			}
			p := api.lock(h)
			if p == nil {
				return ErrUnavailable
			}
			if name == "text/plain" {
				if size%2 != 0 {
					api.unlock(h)
					return fmt.Errorf("invalid UTF-16 clipboard")
				}
				data = []byte(windows.UTF16ToString(unsafe.Slice((*uint16)(p), int(size/2))))
			} else {
				data = bytes.Clone(unsafe.Slice((*byte)(p), int(size)))
				data = bytes.TrimRight(data, "\x00")
			}
			api.unlock(h)
			if name == "text/html" {
				data, e = unwrapWindowsHTML(data)
				if e != nil {
					return e
				}
			}
			format = name
			return nil
		}
		return nil
	})
	return
}
func writeWindowsFormats(formats map[string][]byte) error {
	api := nativeWindowsAPI()
	type allocation struct {
		id, handle uintptr
		owned      bool
	}
	return withWindowsClipboard(api, func() error {
		var all []allocation
		defer func() {
			for _, a := range all {
				if a.owned {
					api.free(a.handle)
				}
			}
		}()
		keys := make([]string, 0, len(formats))
		for name := range formats {
			keys = append(keys, name)
		}
		sort.Strings(keys)
		for _, name := range keys {
			data := formats[name]
			if len(data) > maxClipboardBytes {
				return fmt.Errorf("clipboard payload exceeds 32 MiB")
			}
			id, err := windowsFormat(name)
			if err != nil {
				return err
			}
			var encoded []uint16
			if name == "text/plain" {
				encoded, err = windows.UTF16FromString(string(data))
				if err != nil {
					return err
				}
				data = unsafe.Slice((*byte)(unsafe.Pointer(&encoded[0])), len(encoded)*2)
			} else if name == "text/html" {
				data = windowsHTML(data)
			} else {
				data = append(bytes.Clone(data), 0)
			}
			h, err := api.alloc(uintptr(len(data)))
			if err != nil {
				return err
			}
			all = append(all, allocation{id, h, true})
			p := api.lock(h)
			if p == nil {
				return ErrUnavailable
			}
			copy(unsafe.Slice((*byte)(p), len(data)), data)
			api.unlock(h)
			runtime.KeepAlive(encoded)
		}
		if err := api.empty(); err != nil {
			return err
		}
		for i, a := range all {
			if _, err := checked(user32.NewProc("SetClipboardData"), a.id, a.handle); err != nil {
				return err
			}
			all[i].owned = false
		}
		return nil
	})
}
