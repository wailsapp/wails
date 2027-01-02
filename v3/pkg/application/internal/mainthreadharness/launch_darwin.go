//go:build darwin && !ios && !server && !purego

package mainthreadharness

/*
#cgo CFLAGS: -mmacosx-version-min=10.13 -x objective-c
#cgo LDFLAGS: -framework Cocoa

#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>
#include <stdatomic.h>
#include <pthread.h>

enum { termination = 1, policy = 2, activation = 4 };
static atomic_uint observed, offMain;

static void recordCall(unsigned call) {
	if (![NSThread isMainThread]) {
		// The snapshot's thread IDs can differ from the live process's.
		// Label the actual activation thread in this disposable test process.
		if (call == activation) pthread_setname_np("Wails activation worker");
		atomic_fetch_or(&offMain, call);
	}
	atomic_fetch_or(&observed, call);
}

// These observers live only in the launch test's subprocess. Forward each
// message on its original thread, including when running the unfixed code.
static bool observeLaunch(void) {
	Method terminate = class_getInstanceMethod([NSApp.delegate class], sel_registerName("setShouldTerminateWhenLastWindowClosed:"));
	Method setPolicy = class_getInstanceMethod([NSApp class], @selector(setActivationPolicy:));
	Method activate = class_getInstanceMethod([NSApp class], @selector(activateIgnoringOtherApps:));
	if (!terminate || !setPolicy || !activate) return false;

	void (*setTerminate)(id, SEL, bool) = (void *)method_getImplementation(terminate);
	method_setImplementation(terminate, imp_implementationWithBlock(^(id obj, bool value) {
		setTerminate(obj, method_getName(terminate), value);
		recordCall(termination);
	}));

	BOOL (*applyPolicy)(id, SEL, NSApplicationActivationPolicy) = (void *)method_getImplementation(setPolicy);
	method_setImplementation(setPolicy, imp_implementationWithBlock(^BOOL(id obj, NSApplicationActivationPolicy value) {
		BOOL result = applyPolicy(obj, method_getName(setPolicy), value);
		recordCall(policy);
		return result;
	}));

	void (*bringForward)(id, SEL, BOOL) = (void *)method_getImplementation(activate);
	method_setImplementation(activate, imp_implementationWithBlock(^(id obj, BOOL value) {
		bringForward(obj, method_getName(activate), value);
		recordCall(activation);
	}));
	return true;
}

static unsigned observedCalls(void) { return atomic_load(&observed); }
static unsigned backgroundCalls(void) { return atomic_load(&offMain); }

// Weak slots become nil independently. Never retain the objects we are
// waiting for, even while checking which ones are still alive.
static void* watchWindow(void* ptr) {
	NSWindow* window = (NSWindow*)ptr;
	NSPointerArray* refs = [NSPointerArray weakObjectsPointerArray];
	[refs addPointer:window];
	[refs addPointer:[window valueForKey:@"webView"]];
	[refs addPointer:window.delegate];
	return [refs retain];
}

static uintptr_t address(void* refs, int i) { return (uintptr_t)[(NSPointerArray*)refs pointerAtIndex:i]; }
static void freeRefs(void* refs) { [(NSPointerArray*)refs release]; }

// A quiet VM may receive no user input. Wake AppKit so it can finish the
// current event and drain its own autorelease pool, including after stop:.
static void wakeApp(bool stop) {
	if (stop) [NSApp stop:nil];
	[NSApp postEvent:[NSEvent otherEventWithType:NSEventTypeApplicationDefined
		location:NSZeroPoint modifierFlags:0 timestamp:0 windowNumber:0 context:nil
		subtype:0 data1:0 data2:0] atStart:NO];
}
*/
import "C"

import "unsafe"

// ObserveLaunch instruments the native launch calls once in a dedicated child process.
func ObserveLaunch() bool { return bool(C.observeLaunch()) }

// LaunchCalls reports missing and off-main calls separately from window lifetime.
func LaunchCalls() (missing, offMain []string) {
	seen, background := C.observedCalls(), C.backgroundCalls()
	for _, call := range []struct {
		bit  C.uint
		name string
	}{
		{C.termination, "setShouldTerminateWhenLastWindowClosed:"},
		{C.policy, "setActivationPolicy:"},
		{C.activation, "activateIgnoringOtherApps:"},
	} {
		if seen&call.bit == 0 {
			missing = append(missing, call.name)
		}
		if background&call.bit != 0 {
			offMain = append(offMain, call.name)
		}
	}
	return
}

// WindowRefs tracks the native objects in one window on the main thread.
type WindowRefs struct{ refs unsafe.Pointer }

// WatchWindow captures zeroing weak references before the window closes.
func WatchWindow(window unsafe.Pointer) WindowRefs { return WindowRefs{C.watchWindow(window)} }

var windowObjectNames = [...]string{"NSWindow", "WKWebView", "WebviewWindowDelegate"}

// Alive lists the objects that have not been released yet.
func (w WindowRefs) Alive() []string {
	var alive []string
	for i, name := range windowObjectNames {
		if C.address(w.refs, C.int(i)) != 0 {
			alive = append(alive, name)
		}
	}
	return alive
}

// Addresses captures only the numeric identity of each surviving object.
// Call on the main thread. The objects may disappear before the memory scan.
func (w WindowRefs) Addresses() map[string]uintptr {
	live := make(map[string]uintptr)
	for i, name := range windowObjectNames {
		if addr := uintptr(C.address(w.refs, C.int(i))); addr != 0 {
			live[name] = addr
		}
	}
	return live
}

// Free releases the weak reference table.
func (w WindowRefs) Free() { C.freeRefs(w.refs) }

// WakeApp posts an empty event for the real NSApplication loop.
func WakeApp() { C.wakeApp(false) }

// StopApp lets NSApplication.run return without terminating the test binary.
func StopApp() { C.wakeApp(true) }
