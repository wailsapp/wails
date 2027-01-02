//go:build darwin && !ios && !server && !purego

package application

import (
	"io"
	"log/slog"
	"runtime"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const (
	testObjcAssociationRetainNonatomic uintptr = 1
	testNSEventTypeApplicationDefined  uint    = 15
)

type testNSPoint struct {
	X float64
	Y float64
}

var (
	deallocProbeOnce         sync.Once
	deallocSentinelClass     objc.Class
	deallocSentinelDestroyed sync.Map // objc.ID -> struct{}
	objcSetAssociatedObject  func(object objc.ID, key unsafe.Pointer, value objc.ID, policy uintptr)
)

func initDeallocProbe(t *testing.T) {
	t.Helper()
	deallocProbeOnce.Do(func() {
		libobjc, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			panic(err)
		}
		purego.RegisterLibFunc(&objcSetAssociatedObject, libobjc, "objc_setAssociatedObject")

		selDealloc := objc.RegisterName("dealloc")
		cls, err := objc.RegisterClass(
			"WailsTestDeallocSentinel",
			objc.GetClass("NSObject"),
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selDealloc,
					Fn: func(self objc.ID, cmd objc.SEL) {
						deallocSentinelDestroyed.Store(self, struct{}{})
						self.SendSuper(cmd)
					},
				},
			},
		)
		if err != nil {
			panic(err)
		}
		deallocSentinelClass = cls
	})
}

func attachDeallocSentinel(target objc.ID, key *byte) objc.ID {
	sentinel := objc.ID(deallocSentinelClass).Send(objc.RegisterName("new"))
	// Clear any stale entry if the ObjC allocator reused a previously freed address.
	deallocSentinelDestroyed.Delete(sentinel)
	objcSetAssociatedObject(target, unsafe.Pointer(key), sentinel, testObjcAssociationRetainNonatomic)
	sentinel.Send(objc.RegisterName("release"))
	return sentinel
}

func isDeallocated(sentinel objc.ID) bool {
	_, ok := deallocSentinelDestroyed.Load(sentinel)
	return ok
}

func runOnMainSync(t *testing.T, fn func()) {
	t.Helper()
	done := make(chan struct{})
	scheduleOnMainForTest(func() {
		defer close(done)
		fn()
	})
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("main-thread callback timed out")
	}
}

// pumpAppKitOnMain posts a no-op application-defined event and drains pending
// AppKit events plus updateWindows inside a fresh autorelease pool. Because
// mainthreadharness turns CFRunLoopRunInMode rather than [NSApp run], AppKit
// can otherwise leave a closed NSWindow in the main thread's deferred teardown
// state until an NSApplication event cycle runs (especially in headless VMs
// with no interactive input events).
func pumpAppKitOnMain(t *testing.T) {
	t.Helper()
	var (
		selAlloc      = objc.RegisterName("alloc")
		selInit       = objc.RegisterName("init")
		selDrain      = objc.RegisterName("drain")
		selSharedApp  = objc.RegisterName("sharedApplication")
		selOtherEvent = objc.RegisterName("otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:")
		selPostEvent  = objc.RegisterName("postEvent:atStart:")
		selDistant    = objc.RegisterName("distantPast")
		selStrUTF8    = objc.RegisterName("stringWithUTF8String:")
		selNextEvent  = objc.RegisterName("nextEventMatchingMask:untilDate:inMode:dequeue:")
		selSendEvent  = objc.RegisterName("sendEvent:")
		selUpdateWins = objc.RegisterName("updateWindows")
	)
	var created bool
	var pumped int
	runOnMainSync(t, func() {
		pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(selAlloc).Send(selInit)
		defer pool.Send(selDrain)

		nsApp := objc.ID(objc.GetClass("NSApplication")).Send(selSharedApp)
		noop := objc.Send[objc.ID](
			objc.ID(objc.GetClass("NSEvent")),
			selOtherEvent,
			testNSEventTypeApplicationDefined,
			testNSPoint{},
			uint(0),
			float64(0),
			int(0),
			objc.ID(0),
			int16(0),
			int(0),
			int(0),
		)
		if noop != 0 {
			created = true
			nsApp.Send(selPostEvent, noop, true)
		}

		distantPast := objc.ID(objc.GetClass("NSDate")).Send(selDistant)
		defaultMode := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), selStrUTF8, "kCFRunLoopDefaultMode")
		for {
			ev := objc.Send[objc.ID](nsApp, selNextEvent, ^uint64(0), distantPast, defaultMode, true)
			if ev == 0 {
				break
			}
			pumped++
			nsApp.Send(selSendEvent, ev)
		}
		nsApp.Send(selUpdateWins)
	})
	if !created {
		t.Errorf("failed to synthesize NSEventTypeApplicationDefined event")
	} else if pumped == 0 {
		t.Errorf("expected nextEventMatchingMask to dequeue at least the synthetic event")
	}
}

// TestMacOSLaunchPolicyDoesNotPinWindowInWorkerAutoreleasePool reproduces a leak
// in the macOS cgo backend: the ApplicationDidFinishLaunching listener runs on a
// background Go worker goroutine (whose OS thread has no RunLoop to drain its
// implicit autorelease pool). Calling AppKit's [NSApp setActivationPolicy:] and
// [NSApp activateIgnoringOtherApps:] directly on that worker thread without an
// autorelease pool or main-thread dispatch autoreleases existing NSWindow
// instances into the worker thread's never-drained pool, keeping the closed
// NSWindow, its WKWebView, and the com.apple.WebKit.WebContent process alive
// for the entire lifetime of the application.
func TestMacOSLaunchPolicyDoesNotPinWindowInWorkerAutoreleasePool(t *testing.T) {
	if !appKitReady {
		t.Skip("AppKit is not available")
	}
	initDeallocProbe(t)

	prevApp := globalApplication
	globalApplication = nil
	app := New(Options{
		Name:      "LaunchPolicyLeakTest",
		Logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
		Transport: nullTransport{},
		Mac: MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
			ActivationPolicy: ActivationPolicyRegular,
		},
	})
	t.Cleanup(func() {
		app.cancel()
		app.eventPayloads.close()
		app.streams.close()
		globalApplication = prevApp
	})
	macApp := &macosApp{parent: app}
	app.impl = macApp
	app.running = true

	stopDrain := make(chan struct{})
	defer close(stopDrain)
	go func() {
		for {
			select {
			case <-windowEvents:
			case <-stopDrain:
				return
			}
		}
	}()

	var (
		selAlloc      = objc.RegisterName("alloc")
		selInit       = objc.RegisterName("init")
		selDrain      = objc.RegisterName("drain")
		selDelegate   = objc.RegisterName("delegate")
		selWebView    = objc.RegisterName("webView")
		selOrderFront = objc.RegisterName("makeKeyAndOrderFront:")
		selClose      = objc.RegisterName("close")
	)

	var winKey, wvKey, delKey byte
	var winSentinel, webViewSentinel, delegateSentinel objc.ID
	var rawWin unsafe.Pointer

	runOnMainSync(t, func() {
		pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(selAlloc).Send(selInit)
		defer pool.Send(selDrain)

		opts := WebviewWindowOptions{
			Title:  "LaunchLeakTest",
			Width:  320,
			Height: 240,
		}
		parent := &WebviewWindow{id: 92001, options: opts}
		impl := &macosWebviewWindow{parent: parent}
		rawWin = impl.createContentWindow(opts)

		win := objc.ID(rawWin)
		delegate := win.Send(selDelegate)
		webView := win.Send(selWebView)

		winSentinel = attachDeallocSentinel(win, &winKey)
		webViewSentinel = attachDeallocSentinel(webView, &wvKey)
		delegateSentinel = attachDeallocSentinel(delegate, &delKey)

		win.Send(selOrderFront, objc.ID(0))
	})

	// Hold a dedicated non-main OS thread alive (like a long-lived Go runtime M)
	// so any object autoreleased into its thread-local pool stays pinned.
	workerDone := make(chan struct{})
	releaseWorker := make(chan struct{})
	defer close(releaseWorker)

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		macApp.applyLaunchActivationPolicy()
		close(workerDone)
		<-releaseWorker
	}()

	select {
	case <-workerDone:
	case <-time.After(5 * time.Second):
		t.Fatal("applyLaunchActivationPolicy timed out")
	}

	runOnMainSync(t, func() {
		pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(selAlloc).Send(selInit)
		defer pool.Send(selDrain)
		objc.ID(rawWin).Send(selClose)
	})

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pumpAppKitOnMain(t)
		if isDeallocated(winSentinel) && isDeallocated(webViewSentinel) && isDeallocated(delegateSentinel) {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}

	if !isDeallocated(winSentinel) {
		t.Errorf("NSWindow was not deallocated after close (pinned in worker thread autorelease pool)")
	}
	if !isDeallocated(webViewSentinel) {
		t.Errorf("WKWebView was not deallocated after close")
	}
	if !isDeallocated(delegateSentinel) {
		t.Errorf("WebviewWindowDelegate was not deallocated after close")
	}
}
