//go:build cef && !server && darwin

package application

import (
	"os"
	"testing"
	"time"
)

// TestMain runs the package's tests on their own goroutine while the main
// thread turns the run loop, as the application's message loop does. Callbacks
// scheduled with dispatchOnMainThread are delivered to the main thread, so
// without a loop running there nothing would ever execute them.
var appKitReady bool

func TestMain(m *testing.M) {
	appKitReady = initAppKitForTest()

	var code int
	done := make(chan struct{})
	go func() {
		defer close(done)
		code = m.Run()
		stopMainRunLoopForTest()
	}()
	runMainRunLoopForTest()
	<-done
	os.Exit(code)
}

// scheduleOnMainForTest queues fn for the main thread exactly as
// App.dispatchOnMainThread does, without needing a running application.
func scheduleOnMainForTest(fn func()) {
	mainThreadFunctionStoreLock.Lock()
	id := generateFunctionStoreID()
	mainThreadFunctionStore[id] = fn
	mainThreadFunctionStoreLock.Unlock()

	var app cefApp
	app.dispatchOnMainThread(id)
}

// TestDispatchIsDeliveredDuringNestedRunLoop guards the freeze fixed by
// scheduling main thread work on the run loop rather than on the main dispatch
// queue.
//
// Dialogs and menus reach AppKit through dispatchOnMainThread, and the AppKit
// call that shows them - [NSAlert runModal], or menu tracking - does not return
// until the user dismisses them; it turns a nested run loop instead. While a
// callback posted to the main dispatch queue sits in that call, the queue is a
// serial queue with an unfinished block at its head, so nothing queued behind
// it can run: every runtime call froze until the dialog or menu closed.
//
// Scheduling on the run loop keeps the queue free, so callbacks are delivered
// during the nested loop as well.
func TestDispatchIsDeliveredDuringNestedRunLoop(t *testing.T) {
	if !appKitReady {
		// Without AppKit the main queue is drained by CFRunLoop, which re-enters
		// and delivers the callback regardless, so the test would pass whether or
		// not the bug is present. Skip rather than report a false green.
		t.Skip("AppKit is not available, so the behaviour under test does not arise")
	}

	const nested = 2 * time.Second

	entered := make(chan struct{})
	delivered := make(chan struct{})

	// A callback that does not return for `nested`, standing in for a dialog.
	scheduleOnMainForTest(func() {
		close(entered)
		runNestedRunLoopForTest(nested)
	})

	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the first callback never ran: the main run loop is not turning")
	}

	start := time.Now()
	scheduleOnMainForTest(func() { close(delivered) })

	select {
	case <-delivered:
		if elapsed := time.Since(start); elapsed >= nested {
			t.Fatalf("callback ran only once the nested loop had finished, after %s", elapsed)
		}
	case <-time.After(nested - 500*time.Millisecond):
		t.Fatal("main thread dispatch starved by a nested run loop: an open dialog " +
			"or menu would freeze every runtime call until it was dismissed")
	}
}
