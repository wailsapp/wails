//go:build linux

package windowpolicy

import (
	"os"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
)

func TestAnchorOwnedWindowsAndTolerateDestroyedWindow(t *testing.T) {
	if os.Getenv("DISPLAY") == "" {
		t.Skip("native X11 test requires DISPLAY")
	}
	c, err := connect()
	if err != nil {
		t.Fatal(err)
	}
	defer c.api.Disconnect(c.handle)
	h, err := purego.Dlopen("libxcb.so.1", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		t.Fatal(err)
	}
	defer purego.Dlclose(h)
	var generate func(uintptr) uint32
	var create func(uintptr, uint8, uint32, uint32, int16, int16, uint16, uint16, uint16, uint16, uint32, uint32, *uint32) uint32
	var destroy func(uintptr, uint32) uint32
	var property func(uintptr, uint8, uint32, uint32, uint32, uint8, uint32, *uint32) uint32
	var attributes func(uintptr, uint32) uint32
	var attributesReply func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer
	purego.RegisterLibFunc(&generate, h, "xcb_generate_id")
	purego.RegisterLibFunc(&create, h, "xcb_create_window_checked")
	purego.RegisterLibFunc(&destroy, h, "xcb_destroy_window_checked")
	purego.RegisterLibFunc(&property, h, "xcb_change_property_checked")
	purego.RegisterLibFunc(&attributes, h, "xcb_get_window_attributes")
	purego.RegisterLibFunc(&attributesReply, h, "xcb_get_window_attributes_reply")
	check := func(request uint32) {
		t.Helper()
		if problem := c.api.RequestCheck(c.handle, request); problem != nil {
			code := *(*uint8)(unsafe.Add(problem, 1))
			c.api.Free(problem)
			t.Fatalf("XCB request error %d", code)
		}
	}
	// A fresh X server without a window manager has no _NET_WM_PID atom until a client
	// creates it, and c.atom only looks atoms up, so create it here.
	reply := c.reply(c.api.InternAtom(c.handle, 0, uint16(len("_NET_WM_PID")), "_NET_WM_PID"), c.api.AtomReply)
	if reply == nil {
		t.Fatal("creating the _NET_WM_PID atom failed")
	}
	pidAtom := *(*uint32)(unsafe.Add(reply, 8))
	c.api.Free(reply)
	owned, other := generate(c.handle), generate(c.handle)
	for i, window := range []uint32{owned, other} {
		check(create(c.handle, 0, window, c.root, 0, 0, 100, 100, 0, 1, 0, 0, nil))
		defer func() { check(destroy(c.handle, window)) }()
		pid := uint32(os.Getpid() + i)
		check(property(c.handle, 0, window, pidAtom, 6, 32, 1, &pid))
	}
	found, err := AnchorTopLeft(os.Getpid())
	if err != nil || !found {
		t.Fatalf("anchor found=%t: %v", found, err)
	}
	for _, sample := range []struct {
		window uint32
		want   uint8
	}{{owned, 1}, {other, 0}} {
		reply := c.reply(attributes(c.handle, sample.window), attributesReply)
		if reply == nil {
			t.Fatal("missing attributes reply")
		}
		got := *(*uint8)(unsafe.Add(reply, 14)) // xcb_get_window_attributes_reply_t.bit_gravity.
		c.api.Free(reply)
		if got != sample.want {
			t.Fatalf("window %d gravity=%d, want %d", sample.window, got, sample.want)
		}
	}
	gone := generate(c.handle)
	check(create(c.handle, 0, gone, c.root, 0, 0, 100, 100, 0, 1, 0, 0, nil))
	check(destroy(c.handle, gone))
	if got := c.property(gone, c.atom("_NET_WM_PID"), 6); len(got) != 0 {
		t.Fatal("destroyed window returned a property")
	}
	if err := c.anchor(gone); err == nil {
		t.Fatal("destroyed window change did not return an error")
	}
}
