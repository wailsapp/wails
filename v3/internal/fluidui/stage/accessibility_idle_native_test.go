package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Painting is allowed to change widget properties after Update's publication.
// The next update must publish that change even if the GPU frame is reusable.
func TestAccessibilityNativePaintMutationPublishesBeforeIdle(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	backend, err := gpudraw.New(320, 120, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 320, 120, 1, fluidui.NeutralLight(), backend)
	if err != nil {
		backend.Close()
		t.Fatal(err)
	}
	defer renderer.Close()
	model := fluidui.NewUI()
	label := &fluidui.Widget{ID: "message", Kind: fluidui.TextKind, Text: "Before paint", Bounds: fluidui.Rect{X: 12, Y: 12, W: 280, H: 30}}
	if err := model.Add(label); err != nil {
		t.Fatal(err)
	}
	adapter := &countedAccessibilityAdapter{}
	game := &Stage{UI: model, Renderer: renderer, Accessibility: adapter, Width: 320, Height: 120, OnDemand: true, GPUFrame: func() *gpu.Image { return backend.Image() }, Paint: func(*fluidui.Renderer) { label.Text = "Changed during paint" }}
	if err := game.settleUpdate(); err != nil {
		t.Fatal(err)
	}
	if adapter.nodes[0].Name != "Before paint" {
		t.Fatal("missing initial semantic state")
	}
	game.Draw(nil)
	if game.layoutError != nil {
		t.Fatal(game.layoutError)
	}
	if err := game.settleUpdate(); err != nil {
		t.Fatal(err)
	}
	if adapter.nodes[0].Name != "Changed during paint" {
		t.Fatal("reusable paint hid a semantic mutation")
	}
	captures := adapter.captures
	for range 20 {
		if err := game.settleUpdate(); err != nil {
			t.Fatal(err)
		}
	}
	if adapter.captures != captures {
		t.Fatal("settled semantic snapshot was rebuilt")
	}
}
