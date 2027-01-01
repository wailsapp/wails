//go:build (windows || (darwin && !ios) || (linux && !android && !gtk3 && (cgo || purego || fluidui))) && !server

package window

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestPostedBatchBetweenFrames(t *testing.T) {
	ui := fluidui.NewUI()
	defer ui.Close()
	g := &viewGame{Stage: &stage.Stage{UI: ui}}
	hooks, calls := 0, 0
	ui.AddFlush(uihost.Key{}, func() bool { hooks++; return false })
	g.FlushPosted()
	if g.invalidateRequested.Load() || hooks != 0 {
		t.Fatal("empty batch invalidated a frame or ran a host hook")
	}
	ui.Post(func() {
		calls++
		ui.Post(func() { calls++ })
	})
	g.FlushPosted()
	if !g.invalidateRequested.Load() || calls != 1 || hooks != 0 {
		t.Fatalf("first batch invalidated=%v calls=%d hooks=%d", g.invalidateRequested.Load(), calls, hooks)
	}
	if !ui.Flush() || calls != 2 || hooks != 1 {
		t.Fatalf("normal update calls=%d hooks=%d", calls, hooks)
	}
}
