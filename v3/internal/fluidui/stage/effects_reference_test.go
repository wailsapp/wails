package stage

import (
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
)

type effectsReferencePage struct {
	ID               string
	Scale            float64
	Background, Fill [3]uint8
}

type effectsDifference struct {
	Page, Case                                 string
	MeanChannel, RelativeError, RelativeExcess float64
}

func TestEffectsMatchCSS(t *testing.T) {
	dir := os.Getenv("FLUIDUI_EFFECTS_REFERENCE")
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" || dir == "" {
		t.Skip("run reference/capture-effects.mjs and set FLUIDUI_NATIVE_TESTS=1 FLUIDUI_EFFECTS_REFERENCE to its output directory")
	}
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Width, Height int
		Cases         []string
		Pages         []effectsReferencePage
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	if len(manifest.Cases) != 18 || len(manifest.Pages) != 6 {
		t.Fatal("incomplete CSS reference")
	}
	var differences []effectsDifference
	for _, page := range manifest.Pages {
		w, h := int(float64(manifest.Width)*page.Scale), int(float64(manifest.Height)*page.Scale)
		b := glassTestBackend(t, manifest.Width, manifest.Height, page.Scale)
		r, err := fluidui.NewGPURenderer(uihost.Key{}, w, h, page.Scale, fluidui.NeutralLight(), b)
		if err != nil {
			t.Fatal(err)
		}
		bg := color.NRGBA{page.Background[0], page.Background[1], page.Background[2], 255}
		fill := color.NRGBA{page.Fill[0], page.Fill[1], page.Fill[2], 255}
		b.Clear(bg)
		for i, name := range manifest.Cases {
			box := fluidui.Rect{X: float64(i%3*240 + 60), Y: float64(i/3*160 + 45), W: 120, H: 70}
			paintCSSCase(t, r, name, box, bg, fill)
		}
		actual := glassPixels(t, b)
		if b.Stats().TextureUploads != 0 {
			t.Fatal("effects uploaded CPU raster data")
		}
		file, err := os.Open(filepath.Join(dir, "browser-"+page.ID+".png"))
		if err != nil {
			t.Fatal(err)
		}
		reference, err := png.Decode(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if reference.Bounds() != actual.Bounds() {
			t.Fatal("reference dimensions differ")
		}
		out, err := os.Create(filepath.Join(dir, "gpu-"+page.ID+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(out, actual)
		out.Close()
		if err != nil {
			t.Fatal(err)
		}
		for i, name := range manifest.Cases {
			cell := image.Rect(int(float64(i%3*240)*page.Scale), int(float64(i/3*160)*page.Scale), int(float64(i%3*240+240)*page.Scale), int(float64(i/3*160+160)*page.Scale))
			mean, relative, excess := effectsPixelError(actual, reference, cell, bg)
			differences = append(differences, effectsDifference{page.ID, name, mean, relative, excess})
			t.Logf("%s/%s mean=%.4f relative=%.3f%% excess-one-code=%.3f%%", page.ID, name, mean, relative*100, excess*100)
			// Ignore one channel code value in the normalized metric: GPU and
			// browser blending quantize low-alpha shadows differently. Raw MAE
			// and relative error remain in the report, including those pixels.
			if mean > 1.5 || excess > .06 {
				t.Errorf("CSS mismatch %s/%s: mean=%.4f relative=%.3f%% excess-one-code=%.3f%%", page.ID, name, mean, relative*100, excess*100)
			}
		}
	}
	data, err = json.MarshalIndent(differences, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "differences.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
}

func effectsPixelError(actual, reference image.Image, cell image.Rectangle, bg color.NRGBA) (float64, float64, float64) {
	delta, signal, excess := 0., 0., 0.
	background := [3]uint8{bg.R, bg.G, bg.B}
	for y := cell.Min.Y; y < cell.Max.Y; y++ {
		for x := cell.Min.X; x < cell.Max.X; x++ {
			a := color.NRGBAModel.Convert(actual.At(x, y)).(color.NRGBA)
			z := color.NRGBAModel.Convert(reference.At(x, y)).(color.NRGBA)
			av, zv := [3]uint8{a.R, a.G, a.B}, [3]uint8{z.R, z.G, z.B}
			for ch := range 3 {
				d := math.Abs(float64(av[ch]) - float64(zv[ch]))
				delta += d
				excess += max(0, d-1)
				signal += math.Abs(float64(zv[ch]) - float64(background[ch]))
			}
		}
	}
	return delta / float64(cell.Dx()*cell.Dy()*3), delta / max(1, signal), excess / max(1, signal)
}

func paintCSSCase(t *testing.T, r *fluidui.Renderer, name string, box fluidui.Rect, bg, fill color.NRGBA) {
	t.Helper()
	red, blue := color.NRGBA{230, 50, 70, 255}, color.NRGBA{40, 100, 230, 255}
	g := &fluidui.Gradient{X1: 1, Stops: []fluidui.ColorStop{{Offset: 0, Color: red}, {Offset: 1, Color: blue}}}
	s := fluidui.SurfaceStyle{Radius: 12, Fill: fluidui.Paint{Color: fill}}
	switch name {
	case "border":
		s.Fill.Color, s.Border.Color, s.BorderWidth = red, blue, 3
	case "linear":
		s.Fill.Gradient = g
	case "alpha":
		g.Stops[0].Color.A, g.Stops[1].Color.A = 128, 0
		s.Fill.Gradient = g
	case "radial":
		g.Kind, g.X0, g.Y0, g.X1, g.Y1 = fluidui.RadialGradient, .5, .5, .5, .5
		s.Fill.Gradient = g
	case "hard-stop":
		g.Stops[0].Offset, g.Stops[1].Offset = .5, .5
		s.Fill.Gradient = g
	case "gradient-border":
		s.Fill.Color, s.Border.Gradient, s.BorderWidth = bg, g, 4
	case "outer", "inset":
		s.Shadows = []fluidui.BoxShadow{{X: 3, Y: 6, Blur: 12, Color: color.NRGBA{A: 128}, Inset: name == "inset"}}
	case "spread":
		s.Shadows = []fluidui.BoxShadow{{Y: 3, Blur: 8, Spread: 5, Color: color.NRGBA{A: 128}}}
	case "layered":
		s.Shadows = []fluidui.BoxShadow{{Y: 2, Blur: 4, Spread: -1, Color: color.NRGBA{A: 102}}, {Y: 10, Blur: 20, Spread: -2, Color: color.NRGBA{40, 100, 230, 102}}}
	case "small-shadow":
		box.X, box.Y, box.W, box.H = box.X+44, box.Y+23, 32, 24
		s.Radius, s.Shadows = 10, []fluidui.BoxShadow{{Y: 2, Blur: 24, Color: color.NRGBA{A: 153}}}
	case "zero-shadow":
		s.Shadows = []fluidui.BoxShadow{{X: 5, Y: 7, Spread: -2, Color: color.NRGBA{A: 128}}}
	case "inset-border":
		s.BorderWidth, s.Border.Color = 5, blue
		s.Shadows = []fluidui.BoxShadow{{X: 3, Y: 6, Blur: 12, Color: color.NRGBA{A: 128}, Inset: true}}
	case "spread-corner":
		s.Radius = 3
		s.Shadows = []fluidui.BoxShadow{{Y: 3, Blur: 6, Spread: 12, Color: color.NRGBA{A: 128}}}
	case "empty-inset":
		s.Shadows = []fluidui.BoxShadow{{Blur: 8, Spread: 65, Color: color.NRGBA{A: 128}, Inset: true}}
	case "transform", "opacity", "fade":
		paintCSSComposition(t, r, name, box, red, blue)
		return
	default:
		t.Fatal(fmt.Errorf("unknown CSS fixture %q", name))
	}
	if err := r.DrawSurface(box, s); err != nil {
		t.Fatal(err)
	}
}

func paintCSSComposition(t *testing.T, r *fluidui.Renderer, name string, box fluidui.Rect, red, blue color.NRGBA) {
	t.Helper()
	op := fluidui.Composition{Opacity: 1}
	paint := func() { r.Fill(box, 12, blue) }
	switch name {
	case "transform":
		op.Opacity, op.Transform = .7, fluidui.Transform{X: 7, Y: -3, Rotation: .2, ScaleX: .9, ScaleY: 1.1, OriginX: .5, OriginY: .5}
		paint = func() { r.Fill(box, 12, red) }
	case "fade":
		op.Fade = fluidui.FadeEdges{Left: 20, Right: 20}
	case "opacity":
		op.Opacity = .5
		paint = func() {
			r.Fill(fluidui.Rect{X: box.X, Y: box.Y, W: 85, H: 60}, 0, red)
			child := fluidui.Rect{X: box.X + 35, Y: box.Y + 10, W: 85, H: 60}
			if err := r.WithComposition(child, fluidui.Composition{Opacity: .5}, func() { r.Fill(child, 0, blue) }); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := r.WithComposition(box, op, paint); err != nil {
		t.Fatal(err)
	}
}
