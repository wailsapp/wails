//go:build (freebsd || linux || netbsd) && !android

package glfw

import (
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func visibilityWaitPipe(t *testing.T) (int, *Window) {
	t.Helper()
	fds := make([]int, 2)
	if err := unix.Pipe(fds); err != nil {
		t.Fatal(err)
	}
	previousCheck, previousConnection, previousPending := xCheckTypedWindowEvent, xConnectionNumber, xPending
	t.Cleanup(func() {
		xCheckTypedWindowEvent, xConnectionNumber, xPending = previousCheck, previousConnection, previousPending
		unix.Close(fds[0])
		unix.Close(fds[1])
	})
	xConnectionNumber = func(uintptr) int32 { return int32(fds[0]) }
	// Model an unrelated event that must remain queued for the regular loop.
	xPending = func(uintptr) int32 { return 1 }
	return fds[1], &Window{}
}

func TestVisibilityWaitIgnoresUnrelatedQueuedEvents(t *testing.T) {
	_, window := visibilityWaitPipe(t)
	checks := 0
	xCheckTypedWindowEvent = func(uintptr, _XID, int32, *_XEvent) bool {
		checks++
		// Let a broken busy loop terminate so the regression cannot hang tests.
		return checks > 8
	}
	start := time.Now()
	if waitForVisibilityNotify(window) {
		t.Fatal("unrelated queued events caused a visibility-check spin")
	}
	if elapsed := time.Since(start); elapsed < 75*time.Millisecond || elapsed > time.Second {
		t.Fatalf("visibility deadline elapsed after %s", elapsed)
	}
}

func TestVisibilityWaitAcceptsNewSocketEvent(t *testing.T) {
	writer, window := visibilityWaitPipe(t)
	checks := 0
	xCheckTypedWindowEvent = func(_ uintptr, _ _XID, eventType int32, _ *_XEvent) bool {
		if eventType != _VisibilityNotify {
			t.Fatal("visibility wait requested another event type")
		}
		checks++
		if checks == 1 {
			if _, err := unix.Write(writer, []byte{1}); err != nil {
				t.Fatal(err)
			}
			return false
		}
		return true
	}
	if !waitForVisibilityNotify(window) || checks != 2 {
		t.Fatalf("new visibility notification not accepted, checks=%d", checks)
	}
}
