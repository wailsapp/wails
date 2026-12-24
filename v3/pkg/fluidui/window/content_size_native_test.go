//go:build (windows || (darwin && !ios) || (linux && !android && !gtk3 && (cgo || purego || fluidui))) && !server

package window

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A window sized to its content is measured before its first frame, when the binding has
// not started. One that follows the system has no Read of its own to call.
func TestContentIsMeasuredWithTheSystemsPreferences(t *testing.T) {
	view, err := newContentView(func() fluidui.Element { return fluidui.Card().ID("root").Size(200, 100) }, collect(nil))
	if err != nil {
		t.Fatal(err)
	}
	defer view.UI.Close()
	g := &viewGame{Stage: &stage.Stage{UI: view.UI, Width: 300, Height: 200}, view: view}
	g.Preferences = stage.FollowSystemPreferences(view.Theme, view.Theme, fluidui.PreferenceTextScale)
	if w, h := g.contentSize(300, 0); g.err != nil || w <= 0 || h <= 0 {
		t.Fatalf("measured %dx%d: %v", w, h, g.err)
	}
}
