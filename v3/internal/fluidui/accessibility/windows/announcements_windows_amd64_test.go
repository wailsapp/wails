//go:build windows && amd64

package windows

import (
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	win "golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// Notification client runs in a separate COM apartment and receives actual UIA
// callbacks. The provider thread pumps its own hidden test window's messages.
func TestNativeAnnouncementProducerDelivery(t *testing.T) {
	a, hwnd := nativeTestAdapter(t)
	if err := a.Publish([]fluidui.AccessibilityNode{testNode(1, 0)}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestAnnouncementClientWorker$", "-test.v")
	cmd.Env = append(os.Environ(), "FLUIDUI_ANNOUNCEMENT_HWND="+strconv.FormatUint(uint64(hwnd), 10), "FLUIDUI_ANNOUNCEMENT_DIR="+dir)
	log, err := os.Create(filepath.Join(dir, "client.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	cmd.Stdout = log
	cmd.Stderr = log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	joined := false
	defer func() {
		if !joined {
			_ = os.WriteFile(filepath.Join(dir, "stop"), nil, 0600)
			pumpAnnouncementClient(t, done)
		}
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		pumpAnnouncementMessages()
		if _, err := os.Stat(filepath.Join(dir, "ready")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			data, _ := os.ReadFile(filepath.Join(dir, "client.log"))
			t.Fatal("subscriber not ready", string(data))
		}
		time.Sleep(time.Millisecond)
	}
	for _, n := range []fluidui.AccessibilityAnnouncement{
		{SourceID: 101, Sequence: 9, Text: "Old ready"}, {SourceID: 202, Sequence: 1, Text: "New ready"},
		{SourceID: 101, Sequence: 9, Text: "Old ready"}, {SourceID: 101, Sequence: 10, Text: "Returned"},
		{SourceID: 202, Sequence: 1, Text: "New ready"},
	} {
		t.Logf("publish %+v acknowledged=%v", n, a.announced.Contains(n))
		if err := a.PublishAnnouncements([]fluidui.AccessibilityAnnouncement{n}); err != nil {
			t.Fatal(err)
		}
	}
	concurrent := make(chan error, 12)
	for range 12 {
		go func() {
			concurrent <- a.PublishAnnouncements([]fluidui.AccessibilityAnnouncement{{SourceID: 303, Sequence: 1, Text: "Concurrent"}})
		}()
	}
	for range 12 {
		pumpAnnouncementClient(t, concurrent)
	}
	deadline = time.Now().Add(5 * time.Second)
	var got []string
	for time.Now().Before(deadline) {
		pumpAnnouncementMessages()
		data, _ := os.ReadFile(filepath.Join(dir, "events.json"))
		_ = json.Unmarshal(data, &got)
		if len(got) >= 4 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if err := os.WriteFile(filepath.Join(dir, "stop"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	pumpAnnouncementClient(t, done)
	joined = true
	data, err := os.ReadFile(filepath.Join(dir, "events.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"Old ready", "New ready", "Returned", "Concurrent"}) {
		t.Fatal("native external UIA announcements", got)
	}

}

func pumpAnnouncementMessages() {
	var message [8]uintptr
	for {
		found, _, _ := user32.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0, 1)
		if found == 0 {
			return
		}
		user32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&message)))
		user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&message)))
	}
}
func pumpAnnouncementClient(t *testing.T, ch <-chan error) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		pumpAnnouncementMessages()
		select {
		case err := <-ch:
			if err != nil {
				t.Fatal(err)
			}
			return
		default:
			time.Sleep(time.Millisecond)
		}
	}
	t.Fatal("UIA client timeout")
}
func announcementClient(hwnd uintptr, ready chan<- error, stop <-chan struct{}, done chan<- error, heard chan<- string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole := win.NewLazySystemDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 0)
	if int32(hr) < 0 {
		ready <- fmt.Errorf("client COM: %#x", hr)
		done <- nil
		return
	}
	defer ole.NewProc("CoUninitialize").Call()
	clsid, _ := win.GUIDFromString("{E22AD333-B25F-460C-83D0-0581107395C9}") // CUIAutomation8
	iid, _ := win.GUIDFromString("{25F700C8-D816-4057-A9DC-3CBDEE77E256}")   // IUIAutomation5
	var client uintptr
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsid)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&client)))
	if int32(hr) < 0 {
		ready <- fmt.Errorf("UIA5: %#x", hr)
		done <- nil
		return
	}
	defer callCOM(client, 2)
	var element uintptr
	if hr := callCOM(client, 6, hwnd, uintptr(unsafe.Pointer(&element))); hr != sOK {
		ready <- fmt.Errorf("ElementFromHandle: %#x", hr)
		done <- nil
		return
	}
	defer callCOM(element, 2)
	unknown, _ := win.GUIDFromString("{00000000-0000-0000-C000-000000000046}")
	notification, _ := win.GUIDFromString("{C7CB2637-E6C2-4D0C-85DE-4948C02175C7}")
	var references atomic.Uint32
	references.Store(1)
	table := [4]uintptr{}
	object := struct{ table *[4]uintptr }{&table}
	table[0] = syscall.NewCallback(func(self, iid, out uintptr) uintptr {
		if iid == 0 || out == 0 {
			return eInvalidArg
		}
		*(*uintptr)(unsafe.Pointer(out)) = 0
		g := *(*win.GUID)(unsafe.Pointer(iid))
		if g != unknown && g != notification {
			return eNoInterface
		}
		*(*uintptr)(unsafe.Pointer(out)) = self
		references.Add(1)
		return sOK
	})
	table[1] = syscall.NewCallback(func(uintptr) uintptr { return uintptr(references.Add(1)) })
	table[2] = syscall.NewCallback(func(uintptr) uintptr { return uintptr(references.Add(^uint32(0))) })
	table[3] = syscall.NewCallback(func(self, sender, kind, processing, text, activity uintptr) uintptr {
		var name variant
		if hr := callCOM(sender, 10, 30005, uintptr(unsafe.Pointer(&name))); hr != sOK {
			heard <- fmt.Sprintf("provider query failed: %#x", hr)
			return sOK
		}
		win.NewLazySystemDLL("oleaut32.dll").NewProc("VariantClear").Call(uintptr(unsafe.Pointer(&name)))
		heard <- win.UTF16PtrToString((*uint16)(unsafe.Pointer(text)))
		return sOK
	})
	address := uintptr(unsafe.Pointer(&object))
	if hr := callCOM(client, 68, element, 1, 0, address); hr != sOK {
		ready <- fmt.Errorf("AddNotificationEventHandler: %#x", hr)
		done <- nil
		return
	}
	ready <- nil
	<-stop
	hr = callCOM(client, 69, element, address)
	runtime.KeepAlive(object)
	runtime.KeepAlive(table)
	if hr != sOK {
		done <- fmt.Errorf("RemoveNotificationEventHandler: %#x", hr)
	} else {
		done <- nil
	}
}

func TestAnnouncementClientWorker(t *testing.T) {
	value := os.Getenv("FLUIDUI_ANNOUNCEMENT_HWND")
	if value == "" {
		t.Skip("external subscriber subprocess")
	}
	hwnd, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	dir := os.Getenv("FLUIDUI_ANNOUNCEMENT_DIR")
	ready, done := make(chan error, 1), make(chan error, 1)
	stop := make(chan struct{})
	heard := make(chan string, 16)
	go announcementClient(uintptr(hwnd), ready, stop, done, heard)
	if err := <-ready; err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ready"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	var events []string
	write := func() {
		data, err := json.Marshal(events)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "events.json"), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.NewTimer(15 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond * 10)
	defer tick.Stop()
	for {
		select {
		case value := <-heard:
			events = append(events, value)
			write()
		case <-tick.C:
			if _, err := os.Stat(filepath.Join(dir, "stop")); err == nil {
				close(stop)
				if err := <-done; err != nil {
					t.Fatal(err)
				}
				for {
					select {
					case value := <-heard:
						events = append(events, value)
					default:
						write()
						return
					}
				}
			}
		case <-deadline.C:
			t.Fatal("subscriber lifetime expired")
		}
	}
}
