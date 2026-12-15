//go:build (windows && !server) || (darwin && !ios) || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview)

package wailsui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestWebViewHandledFailuresAreIsolatedAndBounded(t *testing.T) {
	// A nil parent fails before OS calls, exercising the same creation error path
	// as a missing browser runtime without creating a native application.
	game := &webviewGame{browsers: make(map[uint64]*hostedBrowser), failed: make(map[uint64]fluidui.SystemWebViewFrame)}
	reports := 0
	frames := []fluidui.SystemWebViewFrame{{Instance: 1, Props: fluidui.SystemWebViewProps{HTML: "first", OnError: func(error) { reports++ }}, Bounds: fluidui.Rect{W: 100, H: 100}, VisibleRegions: []fluidui.Rect{{W: 100, H: 100}}}, {Instance: 2, Props: fluidui.SystemWebViewProps{HTML: "second", OnError: func(error) { reports++ }}, Bounds: fluidui.Rect{W: 100, H: 100}, VisibleRegions: []fluidui.Rect{{W: 100, H: 100}}}}
	if err := game.publish(frames); err != nil || reports != 2 {
		t.Fatalf("isolated reports=%d err=%v", reports, err)
	}
	if err := game.publish(frames); err != nil || reports != 2 {
		t.Fatalf("unchanged failures repeated: %d %v", reports, err)
	}
	frames[0].Props.HTML = "revised"
	if err := game.publish(frames); err != nil || reports != 3 {
		t.Fatalf("new content did not retry: %d %v", reports, err)
	}
	if err := game.publish(nil); err != nil || len(game.failed) != 0 {
		t.Fatalf("removed failures retained: %d %v", len(game.failed), err)
	}
	frames[0].Props.OnError = nil
	if err := game.publish(frames[:1]); err == nil {
		t.Fatal("unhandled creation error lost")
	}
}
