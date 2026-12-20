//go:build cef && !server && darwin

package application

// Support for the window tests in cef_window_darwin_test.go. It lives outside
// the test file because the go tool does not allow cgo there, and the tests
// need to reach AppKit. It sits alongside cef_mainthread_testing_darwin.go,
// which exists for the same reason.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa

#import <Cocoa/Cocoa.h>
#import "cef_shim_darwin.h"

// Windows have to be made on the main thread, and the tests run on their own
// goroutine while TestMain turns the main run loop, so every helper here hops
// across. None of them start a browser, so CEF itself is never called.

// Reports whether a window the shim built answers YES to canBecomeKeyWindow.
static int wailsTestShimWindowCanBecomeKey(int frameless) {
	__block int result = 0;
	dispatch_sync(dispatch_get_main_queue(), ^{
		void* handle = wails_cef_window_create(0, 200, 200, "test", frameless, 1);
		NSWindow* window = (NSWindow*)wails_cef_window_native_handle(handle);
		result = [window canBecomeKeyWindow] ? 1 : 0;
		wails_cef_window_destroy(handle);
	});
	return result;
}

// The same question asked of a plain NSWindow, which is what the shim used to
// build. AppKit's answer for a borderless one is what makes the subclass
// necessary, so the test states it rather than assuming it.
static int wailsTestPlainWindowCanBecomeKey(int frameless) {
	__block int result = 0;
	dispatch_sync(dispatch_get_main_queue(), ^{
		NSUInteger style = NSWindowStyleMaskTitled | NSWindowStyleMaskClosable |
		                   NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable;
		if (frameless) {
			style = NSWindowStyleMaskBorderless | NSWindowStyleMaskMiniaturizable |
			        NSWindowStyleMaskResizable;
		}
		NSWindow* window = [[NSWindow alloc] initWithContentRect:NSMakeRect(0, 0, 200, 200)
		                                              styleMask:style
		                                                backing:NSBackingStoreBuffered
		                                                  defer:NO];
		[window setReleasedWhenClosed:NO];
		result = [window canBecomeKeyWindow] ? 1 : 0;
		[window close];
	});
	return result;
}

// Reports whether the shim's window is miniaturizable, which a frameless
// window needs to be for Window.Minimise to do anything.
static int wailsTestShimWindowIsMiniaturizable(int frameless) {
	__block int result = 0;
	dispatch_sync(dispatch_get_main_queue(), ^{
		void* handle = wails_cef_window_create(0, 200, 200, "test", frameless, 1);
		NSWindow* window = (NSWindow*)wails_cef_window_native_handle(handle);
		result = ([window styleMask] & NSWindowStyleMaskMiniaturizable) ? 1 : 0;
		wails_cef_window_destroy(handle);
	});
	return result;
}

// Turns the frame off on a window that had one and reports how much of the
// window the page occupies either side. A framed window's page stops below the
// title bar; a frameless one's runs the whole height.
static void wailsTestFramelessFillsWindow(int* gap_before, int* gap_after, int* mask_set) {
	__block int b = 0, a = 0, m = 0;
	dispatch_sync(dispatch_get_main_queue(), ^{
		void* handle = wails_cef_window_create(0, 400, 300, "test", 0, 1);
		NSWindow* window = (NSWindow*)wails_cef_window_native_handle(handle);
		b = (int)(NSHeight([window frame]) - NSHeight([[window contentView] bounds]));
		wails_cef_window_set_frameless(handle, 1);
		a = (int)(NSHeight([window frame]) - NSHeight([[window contentView] bounds]));
		m = ([window styleMask] & NSWindowStyleMaskFullSizeContentView) ? 1 : 0;
		wails_cef_window_destroy(handle);
	});
	*gap_before = b;
	*gap_after = a;
	*mask_set = m;
}

// Drives a left mouse down and up through the window and reports whether the
// event that would be handed to -performWindowDragWithEvent: was held onto,
// and then let go of. Read with KVC so the class stays private to the shim.
static void wailsTestLeftMouseCapture(int* after_down, int* after_up) {
	__block int down_result = 0;
	__block int up_result = 0;
	dispatch_sync(dispatch_get_main_queue(), ^{
		void* handle = wails_cef_window_create(0, 200, 200, "test", 1, 1);
		NSWindow* window = (NSWindow*)wails_cef_window_native_handle(handle);

		NSEvent* down = [NSEvent mouseEventWithType:NSEventTypeLeftMouseDown
		                                   location:NSMakePoint(10, 10)
		                              modifierFlags:0
		                                  timestamp:0
		                               windowNumber:[window windowNumber]
		                                    context:nil
		                                eventNumber:0
		                                 clickCount:1
		                                   pressure:1.0];
		// A window that does not keep the event has no such property, and
		// asking for one with KVC throws. Failing the test is the point;
		// taking the whole test binary down with it is not.
		if (![window respondsToSelector:NSSelectorFromString(@"lastLeftMouseDown")]) {
			wails_cef_window_destroy(handle);
			return;
		}

		[window sendEvent:down];
		down_result = ([window valueForKey:@"lastLeftMouseDown"] == down) ? 1 : 0;

		NSEvent* up = [NSEvent mouseEventWithType:NSEventTypeLeftMouseUp
		                                 location:NSMakePoint(10, 10)
		                            modifierFlags:0
		                                timestamp:0
		                             windowNumber:[window windowNumber]
		                                  context:nil
		                              eventNumber:1
		                               clickCount:1
		                                 pressure:0.0];
		[window sendEvent:up];
		up_result = ([window valueForKey:@"lastLeftMouseDown"] == nil) ? 1 : 0;

		wails_cef_window_destroy(handle);
	});
	*after_down = down_result;
	*after_up = up_result;
}
*/
import "C"

func shimWindowCanBecomeKeyForTest(frameless bool) bool {
	return C.wailsTestShimWindowCanBecomeKey(cboolForTest(frameless)) != 0
}

func plainWindowCanBecomeKeyForTest(frameless bool) bool {
	return C.wailsTestPlainWindowCanBecomeKey(cboolForTest(frameless)) != 0
}

func shimWindowIsMiniaturizableForTest(frameless bool) bool {
	return C.wailsTestShimWindowIsMiniaturizable(cboolForTest(frameless)) != 0
}

// leftMouseCaptureForTest reports whether the window held the mouse down event
// while the button was down, and let go of it afterwards.
func leftMouseCaptureForTest() (heldWhileDown, releasedAfterUp bool) {
	var down, up C.int
	C.wailsTestLeftMouseCapture(&down, &up)
	return down != 0, up != 0
}

// framelessWindowGapForTest reports how many points of the window the page
// does not occupy, before and after the frame is turned off, and whether the
// style mask took.
func framelessWindowGapForTest() (before, after int, maskSet bool) {
	var b, a, m C.int
	C.wailsTestFramelessFillsWindow(&b, &a, &m)
	return int(b), int(a), m != 0
}

func cboolForTest(v bool) C.int {
	if v {
		return 1
	}
	return 0
}
