// Command reactive-counter demonstrates scoped state in an ordinary FluidUI GPU
// window. -selftest runs the same interaction scenario as app/app_test.go.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/examples/reactive-counter/app"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uitest"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

type liveResult struct {
	png []byte
	err error
}

type counterGame struct {
	*stage.Stage
	policy *gpudevice.Policy
	device gpudevice.Info
	done   <-chan liveResult
	result *liveResult
}

func (g *counterGame) Update() error {
	if !g.device.Verified {
		var err error
		g.device, err = g.policy.Verify()
		if err != nil {
			return err
		}
	}
	select {
	case result := <-g.done:
		g.result = &result
		if result.err != nil {
			return result.err
		}
		return gpu.Termination
	default:
		return g.Stage.Update()
	}
}

func run() error {
	selftest := flag.Bool("selftest", false, "run synthetic interaction assertions and verify GPU captures, then exit")
	capture := flag.String("capture", "", "save the final selftest PNG to this file")
	flag.Parse()
	if flag.NArg() != 0 || (*capture != "" && !*selftest) {
		return fmt.Errorf("usage: reactive-counter [-selftest [-capture file.png]]")
	}
	policy, err := gpudevice.Configure(false)
	if err != nil {
		return err
	}
	c, err := app.New()
	if err != nil {
		return err
	}
	defer c.Scope.Dispose()
	surface := &demosurface.Surface{Theme: borealis.Dark(), Options: gpudraw.Options{FontData: assets.Manrope}}
	scale := stage.DefaultRenderScale()
	if *selftest {
		scale = 1
	}
	renderer, err := surface.Resize(app.Width, app.Height, scale)
	if err != nil {
		return err
	}
	renderer.Font = "Manrope"
	c.UI.MeasureWidget = renderer.MeasureWidget
	g := &counterGame{Stage: &stage.Stage{
		UI: c.UI, Renderer: renderer, Reactive: c.Scope,
		Width: app.Width, Height: app.Height, OnDemand: true, RenderScale: scale,
		VerifyPartial: *selftest,
		GPUFrame:      func() *gpu.Image { return surface.Backend.Image() },
	}, policy: policy}
	defer g.Close()
	c.Invalidate = g.Invalidate
	if err := c.Settle(); err != nil {
		return err
	}
	if *selftest {
		session, err := automation.NewSession("")
		if err != nil {
			return err
		}
		defer session.Close()
		g.Automation = session
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		done := make(chan liveResult, 1)
		g.done = done
		go func() {
			pixels, err := exerciseLive(ctx, uitest.Live{Session: session})
			done <- liveResult{pixels, err}
		}()
	}
	gpu.SetWindowSize(app.Width, app.Height)
	gpu.SetWindowTitle("FluidUI · scoped reactive counter")
	gpu.SetRunnableOnUnfocused(true)
	stage.SyncToDisplay()
	if err := gpu.RunGameWithOptions(g, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary(), InitUnfocused: *selftest}); err != nil {
		return err
	}
	if !*selftest {
		return nil
	}
	if g.result == nil {
		return fmt.Errorf("window closed before the live scenario completed")
	}
	stats := g.RetainedStats()
	if !g.device.Verified || g.DrawCount == 0 || surface.Backend.Stats().DrawCalls == 0 || stats.Verified == 0 || stats.Differed != 0 {
		return fmt.Errorf("live rendering verification failed: device=%+v draws=%d retained=%+v", g.device, g.DrawCount, stats)
	}
	if *capture != "" {
		if err := os.WriteFile(*capture, g.result.png, 0644); err != nil {
			return err
		}
	}
	digest := sha256.Sum256(g.result.png)
	return json.NewEncoder(os.Stdout).Encode(struct {
		Scenario string              `json:"scenario"`
		Device   gpudevice.Info      `json:"device"`
		Draws    int                 `json:"draws"`
		Retained stage.RetainedStats `json:"retained"`
		Capture  string              `json:"capture,omitempty"`
		SHA256   string              `json:"capture_sha256"`
	}{"synthetic input, retained state, and GPU capture passed", g.device, g.DrawCount, stats, *capture, hex.EncodeToString(digest[:])})
}

func exerciseLive(ctx context.Context, driver uitest.Live) ([]byte, error) {
	before, err := driver.Capture(ctx)
	if err != nil {
		return nil, err
	}
	if err := app.Exercise(ctx, driver); err != nil {
		return nil, err
	}
	after, err := driver.Capture(ctx)
	if err != nil {
		return nil, err
	}
	initial, err := png.Decode(bytes.NewReader(before))
	if err != nil {
		return nil, fmt.Errorf("decode initial capture: %w", err)
	}
	final, err := png.Decode(bytes.NewReader(after))
	if err != nil {
		return nil, fmt.Errorf("decode final capture: %w", err)
	}
	if initial.Bounds() != final.Bounds() || final.Bounds().Dx() != app.Width || final.Bounds().Dy() != app.Height {
		return nil, fmt.Errorf("capture dimensions changed or differ from the test viewport")
	}
	changed := false
	for y := 0; y < app.Height && !changed; y++ {
		for x := 0; x < app.Width; x++ {
			r0, g0, b0, a0 := initial.At(x, y).RGBA()
			r1, g1, b1, a1 := final.At(x, y).RGBA()
			if r0 != r1 || g0 != g1 || b0 != b1 || a0 != a1 {
				changed = true
				break
			}
		}
	}
	if !changed {
		return nil, fmt.Errorf("the interaction changed widget values but no captured pixels")
	}
	return after, nil
}
