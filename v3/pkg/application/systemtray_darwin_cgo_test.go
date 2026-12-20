//go:build darwin && !ios && !server && !purego && !cef

package application

import (
	"testing"

	"github.com/ebitengine/purego/objc"
)

// TestStatusItemControllerObjCClassName verifies that the cgo system tray
// controller class is registered with a Wails-prefixed Objective-C class name
// rather than the unprefixed StatusItemController name (which collides with
// Chromium / CEF's StatusItemController at runtime). A CEF build does not run
// it: there, Chromium's own class is expected to be registered.
func TestStatusItemControllerObjCClassName(t *testing.T) {
	if cls := objc.GetClass("WailsStatusItemController"); cls == 0 {
		t.Fatal("Objective-C class WailsStatusItemController is not registered")
	}
	if cls := objc.GetClass("StatusItemController"); cls != 0 {
		t.Fatal("unprefixed Objective-C class StatusItemController is still registered")
	}
}
