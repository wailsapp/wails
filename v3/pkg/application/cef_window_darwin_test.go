//go:build cef && !server && darwin

package application

import "testing"

// A borderless NSWindow answers NO to canBecomeKeyWindow, so a frameless
// window built from a plain NSWindow can never take keyboard focus: typing
// goes nowhere and the page never sees a key event. The shim subclasses
// NSWindow to say YES, as the system webview backend does.
func TestFramelessWindowCanBecomeKey(t *testing.T) {
	if !appKitReady {
		t.Skip("AppKit is not available, so no window can be made")
	}

	// State the behaviour being worked around, so this test fails loudly
	// rather than quietly passing if AppKit ever changes its mind.
	if plainWindowCanBecomeKeyForTest(true) {
		t.Fatal("a plain borderless NSWindow can become key: the subclass is no longer needed, and this test no longer proves anything")
	}
	if !plainWindowCanBecomeKeyForTest(false) {
		t.Fatal("a plain titled NSWindow cannot become key: something other than the frame is at work here")
	}

	if !shimWindowCanBecomeKeyForTest(true) {
		t.Error("a frameless window cannot become key, so it can never take keyboard focus")
	}
	if !shimWindowCanBecomeKeyForTest(false) {
		t.Error("a framed window cannot become key")
	}
}

// A frameless window has no minimise button, but Window.Minimise and the
// Window menu still have to work, and AppKit refuses both unless the window is
// miniaturizable.
func TestFramelessWindowIsMiniaturizable(t *testing.T) {
	if !appKitReady {
		t.Skip("AppKit is not available, so no window can be made")
	}
	if !shimWindowIsMiniaturizableForTest(true) {
		t.Error("a frameless window is not miniaturizable, so it cannot be minimised")
	}
	if !shimWindowIsMiniaturizableForTest(false) {
		t.Error("a framed window is not miniaturizable")
	}
}

// Dragging a frameless window means handing AppKit the event that began the
// drag, and by the time the page has decided the pointer was over a draggable
// region that event has been and gone. The window keeps hold of the last one
// while the button is down.
func TestWindowKeepsLastLeftMouseDown(t *testing.T) {
	if !appKitReady {
		t.Skip("AppKit is not available, so no window can be made")
	}
	heldWhileDown, releasedAfterUp := leftMouseCaptureForTest()
	if !heldWhileDown {
		t.Error("the mouse down was not kept, so there is no event to start a window drag with")
	}
	if !releasedAfterUp {
		t.Error("the mouse down was still held after the button came up, so a later drag would use a stale event")
	}
}

// Turning the frame off has to hand the page the space the title bar was
// using, otherwise the window looks frameless but the page still stops short
// of the top of it. AppKit keeps the page's size and takes the height off the
// window instead, so what changes is how much of the window is left over.
func TestFramelessLetsThePageFillTheWindow(t *testing.T) {
	if !appKitReady {
		t.Skip("AppKit is not available, so no window can be made")
	}
	before, after, maskSet := framelessWindowGapForTest()
	if !maskSet {
		t.Error("the window is not drawing its content at full size")
	}
	if before <= 0 {
		t.Fatalf("a framed window already leaves %dpt for the page to fill, so this test proves nothing", before)
	}
	if after != 0 {
		t.Errorf("%dpt of the window is still not the page's after the frame was turned off, down from %dpt", after, before)
	}
}
