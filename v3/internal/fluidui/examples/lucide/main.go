// A minimal native Lucide gallery. Run from the repository root.
package main

import (
	"flag"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	capture := flag.String("capture", "", "export one GPU-rendered PNG and exit")
	scale := flag.Float64("scale", 2, "physical pixels per logical pixel (1 or 2)")
	flag.Parse()
	if *scale != 1 && *scale != 2 {
		return fmt.Errorf("scale must be 1 or 2")
	}
	const width, height = 1040, 720
	b, err := gpudraw.New(int(width**scale), int(height**scale), *scale, "assets/Inter.ttf")
	if err != nil {
		return err
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(width**scale), int(height**scale), *scale, fluidui.NeutralDark(), b)
	if err != nil {
		b.Close()
		return err
	}
	defer r.Close()
	app := fluidui.NewUI()
	icons := []lucide.Icon{lucide.Search, lucide.House, lucide.Heart, lucide.Music, lucide.Play, lucide.Pause, lucide.SkipForward, lucide.Radio, lucide.Library, lucide.Settings, lucide.Bell, lucide.Calendar, lucide.Check, lucide.X, lucide.Wifi, lucide.Cloud, lucide.Palette, lucide.Camera, lucide.ScanFace, lucide.Brain, lucide.GitBranch, lucide.Sun, lucide.Moon, lucide.Sparkles}
	paint := func(r *fluidui.Renderer) {
		r.Text(fluidui.Rect{X: 36, Y: 24, W: 950, H: 48}, "Lucide, rendered by Go", 30, 600, r.Theme.Foreground, false)
		r.Text(fluidui.Rect{X: 36, Y: 76, W: 950, H: 26}, "1,866 icons  /  native GPU paths  /  the same geometry as lucide-react", 14, 400, r.Theme.MutedForeground, false)
		for i, icon := range icons {
			x, y := 36+float64(i%8)*122, 126+float64(i/8)*130
			r.Fill(fluidui.Rect{X: x, Y: y, W: 112, H: 116}, 12, color.NRGBA{R: 24, G: 27, B: 34, A: 255})
			_ = r.DrawIcon(fluidui.Rect{X: x + 38, Y: y + 24, W: 36, H: 36}, icon, fluidui.IconOptions{})
			r.Text(fluidui.Rect{X: x + 6, Y: y + 78, W: 100, H: 22}, icon.Name(), 11, 400, r.Theme.MutedForeground, true)
		}
		r.Text(fluidui.Rect{X: 36, Y: 536, W: 950, H: 28}, "One icon. Every size. Default stroke and fixed stroke.", 18, 500, r.Theme.Foreground, false)
		for i, size := range []float64{12, 16, 20, 24, 32, 48} {
			x := 40 + float64(i)*72
			_ = r.DrawIcon(fluidui.Rect{X: x, Y: 594 - size/2, W: size, H: size}, lucide.Heart, fluidui.IconOptions{Color: color.NRGBA{R: 146, G: 181, B: 255, A: 255}})
			_ = r.DrawIcon(fluidui.Rect{X: x + 520, Y: 594 - size/2, W: size, H: size}, lucide.Heart, fluidui.IconOptions{Color: color.NRGBA{R: 232, G: 160, B: 209, A: 255}, AbsoluteStrokeWidth: true})
		}
		r.Text(fluidui.Rect{X: 36, Y: 644, W: 480, H: 22}, "Stroke scales with size", 12, 400, r.Theme.MutedForeground, false)
		r.Text(fluidui.Rect{X: 556, Y: 644, W: 440, H: 22}, "AbsoluteStrokeWidth: true", 12, 400, r.Theme.MutedForeground, false)
	}
	g := &stage.Stage{UI: app, Renderer: r, Paint: paint, GPUFrame: b.Image, Width: width, Height: height, PaintOnUpdate: true}
	var captureError error
	if *capture != "" {
		done := false
		started := time.Now()
		g.ScriptedInput = func(*fluidui.UI) error {
			if done {
				return gpu.Termination
			}
			if time.Since(started) > 10*time.Second {
				return fmt.Errorf("timed out waiting for a GPU frame")
			}
			return nil
		}
		g.FrameObserver = func(stage.FrameMetrics) {
			if done {
				return
			}
			done = true
			pixels := image.NewRGBA(b.Image().Bounds())
			b.Image().ReadPixels(pixels.Pix)
			f, e := os.Create(*capture)
			if e != nil {
				captureError = e
				return
			}
			captureError = png.Encode(f, pixels)
			if e = f.Close(); captureError == nil {
				captureError = e
			}
		}
	}
	gpu.SetWindowSize(width, height)
	gpu.SetWindowTitle("Lucide · FluidUI")
	if err = gpu.RunGameWithOptions(g, &gpu.RunGameOptions{InitUnfocused: *capture != ""}); err != nil {
		return err
	}
	return captureError
}
