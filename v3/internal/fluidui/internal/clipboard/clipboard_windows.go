//go:build windows

package clipboard

import (
	"fmt"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/windows"
)

const unicodeText = 13

var user32 = windows.NewLazySystemDLL("user32.dll")
var kernel32 = windows.NewLazySystemDLL("kernel32.dll")

// The function boundary also permits tests without changing the user's clipboard.
type windowsAPI struct {
	window    func() (uintptr, error)
	destroy   func(uintptr)
	open      func(uintptr) error
	close     func()
	available func() bool
	get       func() (uintptr, error)
	empty     func() error
	set       func(uintptr) error
	alloc     func(uintptr) (uintptr, error)
	free      func(uintptr)
	lock      func(uintptr) unsafe.Pointer
	unlock    func(uintptr)
	size      func(uintptr) uintptr
	wait      func()
}

var clipboardNative struct {
	sync.Once
	api windowsAPI
}

func checked(proc *windows.LazyProc, args ...uintptr) (uintptr, error) {
	value, _, err := proc.Call(args...)
	if value == 0 {
		if err == windows.ERROR_SUCCESS {
			err = ErrUnavailable
		}
		return 0, fmt.Errorf("%s: %w", proc.Name, err)
	}
	return value, nil
}

func nativeWindowsAPI() windowsAPI {
	clipboardNative.Do(func() {
		var lock func(uintptr) unsafe.Pointer
		purego.RegisterFunc(&lock, kernel32.NewProc("GlobalLock").Addr())
		clipboardNative.api = windowsAPI{
			window: func() (uintptr, error) {
				class, _ := windows.UTF16PtrFromString("STATIC")
				// A message-only window supplies the non-null clipboard owner
				// required by SetClipboardData, without displaying a window.
				window, err := checked(user32.NewProc("CreateWindowExW"), 0, uintptr(unsafe.Pointer(class)), 0, 0, 0, 0, 0, 0, ^uintptr(2), 0, 0, 0)
				runtime.KeepAlive(class)
				return window, err
			},
			destroy:   func(h uintptr) { user32.NewProc("DestroyWindow").Call(h) },
			open:      func(h uintptr) error { _, err := checked(user32.NewProc("OpenClipboard"), h); return err },
			close:     func() { user32.NewProc("CloseClipboard").Call() },
			available: func() bool { v, _, _ := user32.NewProc("IsClipboardFormatAvailable").Call(unicodeText); return v != 0 },
			get:       func() (uintptr, error) { return checked(user32.NewProc("GetClipboardData"), unicodeText) },
			empty:     func() error { _, err := checked(user32.NewProc("EmptyClipboard")); return err },
			set: func(h uintptr) error {
				_, err := checked(user32.NewProc("SetClipboardData"), unicodeText, h)
				return err
			},
			alloc:  func(size uintptr) (uintptr, error) { return checked(kernel32.NewProc("GlobalAlloc"), 2, size) }, // GMEM_MOVEABLE
			free:   func(h uintptr) { kernel32.NewProc("GlobalFree").Call(h) },
			lock:   lock,
			unlock: func(h uintptr) { kernel32.NewProc("GlobalUnlock").Call(h) },
			size:   func(h uintptr) uintptr { v, _, _ := kernel32.NewProc("GlobalSize").Call(h); return v },
			wait:   func() { time.Sleep(10 * time.Millisecond) },
		}
	})
	return clipboardNative.api
}

func platformClipboard() *Clipboard {
	return &Clipboard{
		readFormats:  readWindowsFormats,
		writeFormats: writeWindowsFormats,
		readNative:   func() (string, error) { return readWindowsText(nativeWindowsAPI()) },
		writeNative:  func(value string) error { return writeWindowsText(nativeWindowsAPI(), value) },
	}
}

func withWindowsClipboard(api windowsAPI, action func() error) error {
	// Clipboard ownership, the hidden HWND, and its destruction must all remain
	// on one native thread even when Go reschedules the goroutine.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := api.window()
	if err != nil {
		return err
	}
	defer api.destroy(window)
	for attempts := 0; ; attempts++ {
		if err = api.open(window); err == nil {
			break
		}
		if attempts == 24 {
			return err
		}
		api.wait()
	}
	defer api.close()
	return action()
}

func readWindowsText(api windowsAPI) (string, error) {
	var text string
	err := withWindowsClipboard(api, func() error {
		if !api.available() {
			return nil
		}
		handle, err := api.get()
		if err != nil {
			return err
		}
		size := api.size(handle)
		if size < 2 || size/2 > uintptr(int(^uint(0)>>1)) {
			return fmt.Errorf("invalid clipboard text size: %d", size)
		}
		data := api.lock(handle)
		if data == nil {
			return fmt.Errorf("GlobalLock: %w", ErrUnavailable)
		}
		defer api.unlock(handle)
		text = windows.UTF16ToString(unsafe.Slice((*uint16)(data), int(size/2)))
		return nil
	})
	return text, err
}

func writeWindowsText(api windowsAPI, value string) error {
	encoded, err := windows.UTF16FromString(value)
	if err != nil {
		return fmt.Errorf("clipboard text contains NUL: %w", err)
	}
	return withWindowsClipboard(api, func() error {
		// Allocate and fill before emptying the clipboard so allocation failures
		// leave the existing clipboard contents intact.
		handle, err := api.alloc(uintptr(len(encoded)) * 2)
		if err != nil {
			return err
		}
		owned := true
		defer func() {
			if owned {
				api.free(handle)
			}
		}()
		data := api.lock(handle)
		if data == nil {
			return fmt.Errorf("GlobalLock: %w", ErrUnavailable)
		}
		copy(unsafe.Slice((*uint16)(data), len(encoded)), encoded)
		api.unlock(handle)
		if err = api.empty(); err != nil {
			return err
		}
		if err = api.set(handle); err != nil {
			return err
		}
		owned = false // Windows now owns and eventually frees this allocation.
		return nil
	})
}
