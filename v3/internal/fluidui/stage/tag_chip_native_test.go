package stage

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestBorealisTagChipNativeFramesAndActions(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) {
				checkTagChipNative(t, dark, scale)
			})
		}
	}
}

func checkTagChipNative(t *testing.T, dark bool, scale float64) {
	t.Helper()
	backend, err := gpudraw.New(int(360*scale), int(200*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	theme := borealis.Light()
	if dark {
		theme = borealis.Dark()
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(360*scale), int(200*scale), scale, theme, backend)
	if err != nil {
		backend.Close()
		t.Fatal(err)
	}
	defer r.Close()
	app := fluidui.NewUI()
	app.SetSkin(borealis.Skin())
	app.MeasureWidget = r.MeasureWidget
	app.Motion = borealis.Skin().Motion()
	tags, err := app.AddTagInput(fluidui.TagInputOptions{ID: "tags", Tags: []string{"gpu", "native", "go"}, Flex: &fluidui.FlexStyle{Width: fluidui.Px(280)}})
	if err != nil {
		t.Fatal(err)
	}
	frame := 0
	draw := func() []byte {
		t.Helper()
		app.Update(time.Duration(frame) * time.Second / 60)
		frame++
		if err := app.Layout(fluidui.Rect{W: 360, H: 200}); err != nil {
			t.Fatal(err)
		}
		backend.BeginFrame()
		r.Clear()
		app.DrawPrepared(r)
		backend.EndFrame()
		if x, y, n, _ := backend.VerifyFrame(); n != 0 {
			t.Fatalf("tag retained mismatch %d at %d,%d", n, x, y)
		}
		pixels := make([]byte, int(360*scale)*int(200*scale)*4)
		backend.Image().ReadPixels(pixels)
		return pixels
	}
	draw()
	if !app.FocusWidget("tags::input") {
		t.Fatal("tag draft did not focus")
	}
	app.TextInput("fresh")
	app.KeyDown(fluidui.KeyEnter, false)
	draw()
	if !slices.Equal(tags.Tags(), []string{"gpu", "native", "go", "fresh"}) {
		t.Fatalf("draft commit changed tags: %v", tags.Tags())
	}
	app.KeyDown(fluidui.KeyBackspace, false)
	draw()
	chip, _ := app.Lookup("tags::chip:3")
	if !chip.Checked || app.Focused() != "tags::input" {
		t.Fatal("keyboard tag selection lost its mark or draft focus")
	}
	if !app.FocusWidget(chip.ID) {
		t.Fatal("tag chip did not accept keyboard focus")
	}
	draw()
	app.ReducedMotion = true
	settled := draw()
	if !bytes.Equal(settled, draw()) {
		t.Fatal("animation gate did not settle the tag appearance")
	}
	root, _ := app.Lookup("tags")
	root.Disabled = true
	draw()
	before := tags.Tags()
	b, _ := app.Bounds("tags::chip:0")
	app.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	app.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	app.KeyDown(fluidui.KeySpace, false)
	draw()
	if !slices.Equal(before, tags.Tags()) {
		t.Fatal("disabled ancestor allowed tag removal")
	}
	root.Disabled = false
	root.Flex.Width = fluidui.Px(208)
	draw()
	b, _ = app.Bounds("tags::chip:0")
	app.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	app.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	draw()
	app.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	draw()
	if !slices.Equal(tags.Tags(), []string{"native", "go", "fresh"}) {
		t.Fatalf("resized tag removal changed the wrong value: %v", tags.Tags())
	}
	if err := tags.SetTags(nil); err != nil {
		t.Fatal(err)
	}
	draw()
	if app.FocusWidget("tags::chip:0") {
		t.Fatal("removed tag remained focusable in the empty field")
	}
}
