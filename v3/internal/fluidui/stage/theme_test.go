package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"math"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestGameThemeChangeRepaintsWithoutReplacingGPUOrWidgetState(t *testing.T) {
	backend, err := gpudraw.New(320, 240, 1, filepath.Join("..", "assets", "Inter.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 320, 240, 1, fluidui.NeutralLight(), backend)
	if err != nil {
		backend.Close()
		t.Fatal(err)
	}
	input := fluidui.NewInput(fluidui.InputProps{Value: "Retained draft"}).ID("draft").WithBounds(fluidui.Rect{W: 200, H: 36})
	app := fluidui.NewUI()
	if err := app.AddTree(input); err != nil {
		t.Fatal(err)
	}
	game := &Stage{UI: app, Renderer: renderer, Width: 320, Height: 240, OnDemand: true, GPUFrame: func() *gpu.Image { return backend.Image() }}
	defer game.Close()
	if err := app.Focus("draft"); err != nil {
		t.Fatal(err)
	}
	if err := game.renderFrame(); err != nil {
		t.Fatal(err)
	}
	source, retained := backend.Image(), game.frameBacking
	uploads := backend.Stats().TextureUploads
	next, _ := fluidui.NewTheme(fluidui.ThemeBlue, fluidui.DarkMode)
	if err := game.SetTheme(next); err != nil {
		t.Fatal(err)
	}
	if !game.needsRasterize() || game.Renderer != renderer || backend.Image() != source || game.frameBacking != retained || input.Widget.Text != "Retained draft" || app.Focused() != "draft" {
		t.Fatal("theme change invalidated resources or widget state")
	}
	if err := game.renderFrame(); err != nil {
		t.Fatal(err)
	}
	if game.needsRasterize() || backend.Stats().TextureUploads != uploads || game.frameBacking != retained || renderer.Theme != next {
		t.Fatal("theme repaint rebuilt textures or did not settle")
	}
	invalidations := game.invalidations
	if err := game.SetTheme(next); err != nil || game.invalidations != invalidations {
		t.Fatal("identical theme invalidated the frame")
	}
	bad := next
	bad.Radius = math.NaN()
	if err := game.SetTheme(bad); err == nil || renderer.Theme != next || game.invalidations != invalidations {
		t.Fatal("invalid theme changed the frame")
	}
}
