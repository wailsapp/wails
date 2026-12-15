package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Exercise intermediate GPU frames, not just settled screenshots. The native
// test runner owns its window; all input below goes to this UI only.
func TestComponentTransitionNativeFrames(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark-%t", dark), func(t *testing.T) {
			d, err := fluiduidemo.NewTransitions(dark)
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			const width, height = 1440, 1000
			backend, err := gpudraw.New(width, height, 1, "../assets/Inter.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, width, height, 1, fluiduidemo.ApplicationTheme(dark), backend)
			if err != nil {
				backend.Close()
				t.Fatal(err)
			}
			defer r.Close()
			r.Font = "Inter"
			d.UI.MeasureWidget = r.MeasureWidget
			view := fluidui.Rect{W: width, H: height}
			if err := d.UI.Layout(view); err != nil {
				t.Fatal(err)
			}
			click := func(id string) {
				b, ok := d.UI.Bounds(id)
				if !ok {
					t.Fatalf("missing %s", id)
				}
				d.UI.PointerMove(b.X+b.W/2, b.Y+b.H/2)
				d.UI.PointerDown(b.X+b.W/2, b.Y+b.H/2)
				d.UI.PointerUp(b.X+b.W/2, b.Y+b.H/2)
			}
			partial := 0
			for frame := 0; frame < 265; frame++ {
				d.UI.Update(time.Duration(frame) * time.Second / 60)
				switch frame {
				case 10:
					click("transition-nav-1")
				case 30:
					click("transition-nav-2")
				case 35:
					click("transition-nav-0")
				case 50, 60:
					click("transition-sidebar-toggle")
				case 75, 80:
					click("transition-list-toggle")
				case 100, 110:
					click("transition-reorder")
				case 120:
					click("transition-nav-2")
				case 125:
					d.UI.ReducedMotion = true
				case 132:
					d.UI.ReducedMotion = false
				case 140:
					click("transition-sidebar-toggle")
				case 145:
					view.W = 800
				case 185:
					view.W = 1440
				case 190:
					click("transition-sidebar-toggle")
				case 195:
					if err := d.UI.OpenSelect("motion-editor-mode"); err != nil {
						t.Fatal(err)
					}
					d.UI.KeyDown(fluidui.KeyEnd, false)
					d.UI.KeyDown(fluidui.KeyEnter, false)
				case 196:
					click("motion-editor-replay")
				case 198:
					click("motion-editor-stiffness-increase")
				case 205:
					click("motion-editor-replay")
				case 220:
					if err := d.UI.OpenSelect("motion-editor-mode"); err != nil {
						t.Fatal(err)
					}
					d.UI.KeyDown(fluidui.KeyHome, false)
					d.UI.KeyDown(fluidui.KeyEnter, false)
				case 221:
					click("motion-editor-replay")
				case 224:
					click("motion-editor-duration-increase")
				}
				if err := d.UI.Layout(view); err != nil {
					t.Fatal(err)
				}
				backend.BeginFrame()
				r.Clear()
				d.UI.DrawPrepared(r)
				report := backend.EndFrame()
				if !report.Whole && len(report.Regions) > 0 {
					partial++
				}
				if x, y, n, _ := backend.VerifyFrame(); n > 0 {
					t.Fatalf("frame %d differs in %d bytes at %d,%d", frame, n, x, y)
				}
				if dir := os.Getenv("FLUIDUI_TRANSITION_ARTIFACTS"); dir != "" && (frame == 0 || frame == 14 || frame == 55 || frame == 78 || frame == 104 || frame == 179 || frame == 209) {
					path := filepath.Join(dir, fmt.Sprintf("dark-%t-frame-%03d.png", dark, frame))
					if err := os.MkdirAll(dir, 0755); err != nil {
						t.Fatal(err)
					}
					pixels := image.NewRGBA(image.Rect(0, 0, width, height))
					backend.Image().ReadPixels(pixels.Pix)
					file, err := os.Create(path)
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(file, pixels)
					closeErr := file.Close()
					if err != nil {
						t.Fatal(err)
					}
					if closeErr != nil {
						t.Fatal(closeErr)
					}
				}
			}
			if partial == 0 {
				t.Fatal("transitions never used partial redraw")
			}
			t.Logf("verified 265 frames; %d partial redraws", partial)
		})
	}
}
