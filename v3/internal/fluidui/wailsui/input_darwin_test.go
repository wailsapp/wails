//go:build darwin && !ios

package wailsui

import (
	"testing"

	"github.com/ebitengine/purego/objc"
)

// A pinch reaches only what the window's own view handles, and this view is not the one
// Ebitengine makes for itself.
func TestTheContentViewTakesAPinch(t *testing.T) {
	if err := registerContentView(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"scrollWheel:", "magnifyWithEvent:"} {
		if !objc.Send[bool](objc.ID(contentClass), sel("instancesRespondToSelector:"), sel(name)) {
			t.Errorf("the content view does not handle %s", name)
		}
	}
}
