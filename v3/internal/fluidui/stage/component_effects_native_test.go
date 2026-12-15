package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestComponentEffectsNativeFrames(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	effects := []fluidui.TransitionEffect{fluidui.TransitionFade, fluidui.TransitionSlide, fluidui.TransitionScale, fluidui.TransitionBlur, fluidui.TransitionWipe, fluidui.TransitionIris, fluidui.TransitionDissolve, fluidui.TransitionPixelate, fluidui.TransitionRipple, fluidui.TransitionCustom}
	for _, viewCase := range []struct {
		dark          bool
		width, height int
		scale         float64
	}{{false, 1440, 1000, 1}, {true, 1440, 1000, 1}, {true, 800, 1000, 2}} {
		dark := viewCase.dark
		name := fmt.Sprintf("dark-%t-%dx%d-%gx", dark, viewCase.width, viewCase.height, viewCase.scale)
		t.Run(name, func(t *testing.T) {
			demo, err := fluiduidemo.NewTransitions(dark)
			if err != nil {
				t.Fatal(err)
			}
			defer demo.Close()
			pixelWidth, pixelHeight := int(float64(viewCase.width)*viewCase.scale), int(float64(viewCase.height)*viewCase.scale)
			backend, err := gpudraw.New(pixelWidth, pixelHeight, viewCase.scale, "../assets/Inter.ttf")
			if err != nil {
				t.Fatal(err)
			}
			renderer, err := fluidui.NewGPURenderer(uihost.Key{}, pixelWidth, pixelHeight, viewCase.scale, fluiduidemo.ApplicationTheme(dark), backend)
			if err != nil {
				backend.Close()
				t.Fatal(err)
			}
			defer renderer.Close()
			renderer.Font = "Inter"
			app := demo.UI
			app.MeasureWidget = renderer.MeasureWidget
			app.TransitionShaderValidator = renderer.ValidateTransitionShader
			view := fluidui.Rect{W: float64(viewCase.width), H: float64(viewCase.height)}
			if err = app.Layout(view); err != nil {
				t.Fatal(err)
			}
			app.Update(0)
			initial, err := app.CaptureComponentMorph("transition-effect-card")
			if err != nil {
				t.Fatal(err)
			}
			input, _ := app.Lookup("transition-effect-input")
			app.Focus(input.ID)
			app.TextInput("unsaved ")
			draft := input.Text
			partial := 0
			frame := 0
			for _, effect := range effects {
				spec := fluidui.ComponentTransitionSpec{Effect: effect, Timing: fluidui.Transition{Duration: .32, Easing: fluidui.EaseLinear}}
				if effect == fluidui.TransitionCustom {
					spec.Shader = &fluidui.TransitionShader{Source: `func Transition(uv vec2, progress float, params vec4, clr vec4) vec4 { return clr * (1.0-smoothstep(progress-0.04,progress+0.04,uv.x+sin(uv.y*12.0)*params.x)) }`, Parameters: [4]float32{.06}}
				}
				if err = app.ConfigureComponentTransition("transition-effect-card", spec); err != nil {
					t.Fatal(err)
				}
				if err = app.ReplayComponentTransition("transition-effect-card"); err != nil {
					t.Fatal(err)
				}
				for local := 0; local < 32; local++ {
					app.Update(time.Duration(frame) * time.Second / 60)
					switch local {
					case 8:
						app.SetComponentVisible("transition-effect-card", false)
					case 12:
						app.SetComponentVisible("transition-effect-card", true)
					case 24:
						app.ReducedMotion = true
					case 26:
						app.ReducedMotion = false
					}
					if err = app.Layout(view); err != nil {
						t.Fatal(err)
					}
					backend.BeginFrame()
					renderer.Clear()
					app.DrawPrepared(renderer)
					report := backend.EndFrame()
					if !report.Whole && len(report.Regions) > 0 {
						partial++
					}
					if x, y, n, _ := backend.VerifyFrame(); n > 0 {
						t.Fatalf("%s frame %d: %d differing bytes at %d,%d", effect, local, n, x, y)
					}
					if local == 6 {
						saveEffectFrame(t, backend, fmt.Sprintf("%s-%s.png", name, effect))
					}
					frame++
				}
				if input.Text != draft {
					t.Fatal("effect lost edited draft")
				}
			}
			app.Focus(input.ID)
			target, err := app.CaptureComponentMorph("transition-effect-card")
			if err != nil {
				t.Fatal(err)
			}
			for i := range target.Parts {
				if target.Parts[i].ID == target.Root {
					target.Parts[i].Flex.Width = fluidui.Px(480)
					target.Parts[i].Flex.Height = fluidui.Px(240)
					target.Parts[i].Surface.Radius = 8
				}
			}
			if err = app.MorphComponent(target.Root, target, fluidui.Transition{Duration: .3}); err != nil {
				t.Fatal(err)
			}
			for local := 0; local < 40; local++ {
				app.Update(time.Duration(frame) * time.Second / 60)
				if local == 10 {
					if err = app.MorphComponent(initial.Root, initial, fluidui.Transition{Duration: .3}); err != nil {
						t.Fatal(err)
					}
				}
				if err = app.Layout(view); err != nil {
					t.Fatal(err)
				}
				backend.BeginFrame()
				renderer.Clear()
				app.DrawPrepared(renderer)
				backend.EndFrame()
				if x, y, n, _ := backend.VerifyFrame(); n > 0 {
					t.Fatalf("morph frame %d: %d differing bytes at %d,%d", local, n, x, y)
				}
				if local == 6 {
					saveEffectFrame(t, backend, name+"-morph.png")
				}
				frame++
			}
			if app.Focused() != input.ID || input.Text != draft {
				t.Fatal("morph lost focus or draft")
			}
			activate := func(id string) {
				t.Helper()
				if err := app.Focus(id); err != nil {
					t.Fatal(err)
				}
				app.KeyDown(fluidui.KeySpace, false)
			}
			activate("transition-lab-shader")
			for local := 0; local < 40; local++ {
				app.Update(time.Duration(frame) * time.Second / 60)
				if err := app.Layout(view); err != nil {
					t.Fatal(err)
				}
				backend.BeginFrame()
				renderer.Clear()
				app.DrawPrepared(renderer)
				backend.EndFrame()
				if x, y, n, _ := backend.VerifyFrame(); n > 0 {
					t.Fatalf("editor shader: %d differing bytes at %d,%d", n, x, y)
				}
				if local == 20 {
					saveEffectFrame(t, backend, name+"-editor-shader.png")
				}
				frame++
			}
			good, _ := app.ComponentTransitionFor("transition-effect-card")
			shaderInput, _ := app.Lookup("motion-editor-shader-source")
			if err := app.Focus(shaderInput.ID); err != nil {
				t.Fatal(err)
			}
			app.SetSelection(shaderInput.ID, 0, len([]rune(shaderInput.Text)))
			app.TextInput("broken shader")
			activate("motion-editor-shader-apply")
			status, _ := app.Lookup("motion-editor-status")
			if !strings.Contains(status.Text, "shader") {
				t.Fatalf("missing shader error: %s", status.Text)
			}
			stillGood, _ := app.ComponentTransitionFor("transition-effect-card")
			if stillGood.Shader.Source != good.Shader.Source {
				t.Fatal("editor applied invalid GPU source")
			}
			if err := app.Focus(shaderInput.ID); err != nil {
				t.Fatal(err)
			}
			app.SetSelection(shaderInput.ID, 0, len([]rune(shaderInput.Text)))
			app.TextInput(good.Shader.Source)
			activate("motion-editor-shader-apply")
			if err := app.OpenSelect("motion-editor-channel"); err != nil {
				t.Fatal(err)
			}
			app.KeyDown(fluidui.KeyHome, false)
			app.KeyDown(fluidui.KeyEnter, false)
			app.ScrollTo("transition-inspector", 0, 0)
			activate("motion-editor-capture-a")
			activate("transition-lab-morph")
			for local := 0; local < 30; local++ {
				app.Update(time.Duration(frame) * time.Second / 60)
				if err := app.Layout(view); err != nil {
					t.Fatal(err)
				}
				backend.BeginFrame()
				renderer.Clear()
				app.DrawPrepared(renderer)
				backend.EndFrame()
				if x, y, n, _ := backend.VerifyFrame(); n > 0 {
					t.Fatalf("editor morph: %d differing bytes at %d,%d", n, x, y)
				}
				if local == 28 {
					activate("motion-editor-capture-b")
				}
				if local == 29 {
					saveEffectFrame(t, backend, name+"-editor-layout.png")
				}
				frame++
			}
			activate("motion-editor-morph-a")
			for local := 0; local < 30; local++ {
				app.Update(time.Duration(frame) * time.Second / 60)
				if err := app.Layout(view); err != nil {
					t.Fatal(err)
				}
				backend.BeginFrame()
				renderer.Clear()
				app.DrawPrepared(renderer)
				backend.EndFrame()
				if x, y, n, _ := backend.VerifyFrame(); n > 0 {
					t.Fatalf("editor morph replay: %d differing bytes at %d,%d", n, x, y)
				}
				frame++
			}

			if partial == 0 {
				t.Fatal("effects never use retained redraw")
			}
			t.Logf("verified %d frames, %d partial redraws", frame, partial)
		})
	}
}

func saveEffectFrame(t *testing.T, backend *gpudraw.Backend, name string) {
	t.Helper()
	dir := os.Getenv("FLUIDUI_EFFECT_ARTIFACTS")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	pixels := image.NewRGBA(backend.Image().Bounds())
	backend.Image().ReadPixels(pixels.Pix)
	file, err := os.Create(filepath.Join(dir, name))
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
