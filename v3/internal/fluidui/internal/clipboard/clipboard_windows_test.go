//go:build windows

package clipboard

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Each window station has its own clipboard. Run the integration in a child
// process attached to a new noninteractive station, never WinSta0.
func TestWindowsClipboardIsolatedRoundTrip(t *testing.T) {
	if os.Getenv("FLUIDUI_CLIPBOARD_ISOLATED_HELPER") != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestWindowsClipboardIsolatedRoundTrip$", "-test.v")
		cmd.Env = append(os.Environ(), "FLUIDUI_CLIPBOARD_ISOLATED_HELPER=1")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("isolated clipboard integration: %v\n%s", err, output)
		}
		if strings.Contains(string(output), "isolated clipboard unavailable") {
			t.Skip("Windows denies creation of an isolated clipboard window station; the user's clipboard was not changed")
		}
		t.Log(string(output))
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	call := func(name string, args ...uintptr) uintptr {
		value, err := checked(user32.NewProc(name), args...)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	previousStation := call("GetProcessWindowStation")
	// CREATE_ONLY and a unique name prevent attachment to an existing clipboard.
	stationName, _ := windows.UTF16PtrFromString(fmt.Sprintf("FluidUIClipboard-%d-%d", os.Getpid(), time.Now().UnixNano()))
	station, err := checked(user32.NewProc("CreateWindowStationW"), uintptr(unsafe.Pointer(stationName)), 1, 0x2E, 0)
	runtime.KeepAlive(stationName)
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		t.Skip("isolated clipboard unavailable: this account cannot create a window station")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer user32.NewProc("CloseWindowStation").Call(station)
	call("SetProcessWindowStation", station)
	defer user32.NewProc("SetProcessWindowStation").Call(previousStation)
	if actual := call("GetProcessWindowStation"); actual != station {
		t.Fatal("child did not enter isolated window station")
	}
	previousDesktop := call("GetThreadDesktop", uintptr(windows.GetCurrentThreadId()))
	desktopName, _ := windows.UTF16PtrFromString("clipboard-test")
	desktop := call("CreateDesktopW", uintptr(unsafe.Pointer(desktopName)), 0, 0, 0, 0x83, 0)
	runtime.KeepAlive(desktopName)
	defer user32.NewProc("CloseDesktop").Call(desktop)
	call("SetThreadDesktop", desktop)
	defer user32.NewProc("SetThreadDesktop").Call(previousDesktop)
	c := New()
	formats := map[string][]byte{"application/x-fluidui-rich-text+json": []byte(`{"Blocks":[]}`), "text/html": []byte("<p><strong>雪🙂</strong></p>"), "text/plain": []byte("雪🙂")}
	if err := c.WriteFormats(formats); err != nil {
		t.Fatal(err)
	}
	for name, want := range formats {
		format, data, err := c.ReadFormats([]string{name})
		if err != nil || format != name || string(data) != string(want) {
			t.Fatalf("native format %s: %s %q %v", name, format, data, err)
		}
	}
	for _, text := range []string{"", "Unicode 雪🙂\nsecond line\n", "Windows\r\nline endings"} {
		if err := c.WriteText(text); err != nil {
			t.Fatal(err)
		}
		got, err := c.ReadText()
		if err != nil || got != text {
			t.Fatalf("real Win32 round trip = %q, %v; want %q", got, err, text)
		}
	}
}

func TestWindowsClipboardUnicodeAndOwnership(t *testing.T) {
	for _, value := range []string{"", "two lines\n雪🙂\n", "tabs\tand\r\nWindows lines"} {
		t.Run(value, func(t *testing.T) {
			memory := make(map[uintptr][]uint16)
			var stored uintptr
			var opens, closes, destroys, retries, frees int
			api := windowsAPI{
				window:  func() (uintptr, error) { return 42, nil },
				destroy: func(h uintptr) { destroys++ },
				open: func(h uintptr) error {
					if h != 42 {
						t.Fatal("clipboard opened without its owner HWND")
					}
					opens++
					if opens <= 2 {
						return windows.ERROR_ACCESS_DENIED
					}
					return nil
				},
				close:     func() { closes++ },
				wait:      func() { retries++ },
				available: func() bool { return stored != 0 },
				get:       func() (uintptr, error) { return stored, nil },
				empty:     func() error { stored = 0; return nil },
				set:       func(h uintptr) error { stored = h; return nil },
				alloc:     func(size uintptr) (uintptr, error) { memory[1] = make([]uint16, size/2); return 1, nil },
				free:      func(h uintptr) { frees++; delete(memory, h) },
				lock:      func(h uintptr) unsafe.Pointer { return unsafe.Pointer(&memory[h][0]) },
				unlock:    func(h uintptr) {},
				size:      func(h uintptr) uintptr { return uintptr(len(memory[h])) * 2 },
			}
			if err := writeWindowsText(api, value); err != nil {
				t.Fatal(err)
			}
			got, err := readWindowsText(api)
			if err != nil || got != value {
				t.Fatalf("round trip = %q, %v; want %q", got, err, value)
			}
			if frees != 0 || closes != 2 || destroys != 2 || retries != 2 {
				t.Fatalf("ownership/retry lifecycle: frees=%d closes=%d destroys=%d retries=%d", frees, closes, destroys, retries)
			}
		})
	}
}

func TestWindowsClipboardFailureKeepsAllocationOwnership(t *testing.T) {
	failure := errors.New("native failure")
	for _, stage := range []string{"alloc", "lock", "empty", "set"} {
		t.Run(stage, func(t *testing.T) {
			var freed, emptied, closed, destroyed bool
			buffer := make([]uint16, 100)
			api := windowsAPI{
				window:  func() (uintptr, error) { return 42, nil },
				destroy: func(uintptr) { destroyed = true },
				open:    func(uintptr) error { return nil },
				close:   func() { closed = true },
				alloc: func(uintptr) (uintptr, error) {
					if stage == "alloc" {
						return 0, failure
					}
					return 1, nil
				},
				lock: func(uintptr) unsafe.Pointer {
					if stage == "lock" {
						return nil
					}
					return unsafe.Pointer(&buffer[0])
				},
				unlock: func(uintptr) {},
				free:   func(uintptr) { freed = true },
				empty: func() error {
					emptied = true
					if stage == "empty" {
						return failure
					}
					return nil
				},
				set: func(uintptr) error { return failure },
			}
			if err := writeWindowsText(api, "snow 雪"); err == nil {
				t.Fatal("lost native failure")
			}
			if !closed || !destroyed || freed != (stage != "alloc") {
				t.Fatal("native resources leaked or freed without ownership")
			}
			if (stage == "alloc" || stage == "lock") && emptied {
				t.Fatal("clipboard emptied before allocation was ready")
			}
		})
	}
	if err := writeWindowsText(windowsAPI{}, "a\x00b"); err == nil {
		t.Fatal("embedded NUL silently truncated")
	}
}

func TestWindowsNativeMemoryAndOwner(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	api := nativeWindowsAPI()
	hwnd, err := api.window()
	if err != nil {
		t.Fatal(err)
	}
	defer api.destroy(hwnd)
	text, _ := windows.UTF16FromString("Unicode 雪🙂\n")
	h, err := api.alloc(uintptr(len(text)) * 2)
	if err != nil {
		t.Fatal(err)
	}
	defer api.free(h)
	p := api.lock(h)
	if p == nil {
		t.Fatal("GlobalLock failed")
	}
	defer api.unlock(h)
	copy(unsafe.Slice((*uint16)(p), len(text)), text)
	if got := windows.UTF16ToString(unsafe.Slice((*uint16)(p), int(api.size(h)/2))); got != "Unicode 雪🙂\n" {
		t.Fatalf("native Unicode memory: %q", got)
	}
	if c := New(); c.readNative == nil || c.writeNative == nil {
		t.Fatal("Windows clipboard not selected")
	}
}
