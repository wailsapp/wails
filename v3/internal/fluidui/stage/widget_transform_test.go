package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"testing"
)

func TestNestedWidgetTransformGPUAndClip(t *testing.T) {
	b := glassTestBackend(t, 320, 240, 1)
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 320, 240, 1, fluidui.NeutralLight(), b)
	if err != nil {
		t.Fatal(err)
	}
	app := fluidui.NewUI()
	parentBox := fluidui.Rect{X: 50, Y: 60, W: 150, H: 100}
	parentTransform := fluidui.Transform{Rotation: .25, OriginX: .5, OriginY: .5}
	childTransform := fluidui.Transform{X: 70, ScaleX: 1.2, Rotation: -.3, OriginX: .5, OriginY: .5}
	opacity := .5
	parent := &fluidui.Widget{ID: "scroll", Kind: fluidui.ScrollAreaKind, Bounds: parentBox, Transform: &parentTransform, Opacity: &opacity}
	child := &fluidui.Widget{ID: "patch", Parent: parent.ID, Kind: fluidui.CustomKind, Bounds: fluidui.Rect{X: 10, Y: 20, W: 40, H: 30}, Transform: &childTransform, Paint: func(r *fluidui.Renderer, box fluidui.Rect) {
		r.Fill(box, 0, color.NRGBA{R: 255, A: 255})
	}}
	for _, w := range []*fluidui.Widget{parent, child} {
		if err := app.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	r.Clear()
	app.Draw(r)
	p := glassPixels(t, b)
	childBox := fluidui.Rect{X: 60, Y: 80, W: 40, H: 30}
	x, y := childTransform.Point(childBox, 80, 95)
	x, y = parentTransform.Point(parentBox, x, y)
	c := p.RGBAAt(int(x), int(y))
	if c.R < 250 || c.G < 125 || c.G > 130 || c.B != c.G {
		t.Fatal("nested transform or parent opacity misrendered", x, y, c)
	}
	childTransform.X = 190
	r.Clear()
	app.Draw(r)
	p = glassPixels(t, b)
	for y := 0; y < p.Bounds().Dy(); y++ {
		for x := 0; x < p.Bounds().Dx(); x++ {
			c := p.RGBAAt(x, y)
			if int(c.R)-int(c.G) > 10 {
				t.Fatal("transformed child escaped ancestor clip", x, y, c)
			}
		}
	}
}

func TestTransformedClipShaderWithBoundedOpacity(t *testing.T) {
	b := glassTestBackend(t, 240, 180, 1)
	b.Clear(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	angle := math.Pi / 4
	c, s := math.Cos(angle), math.Sin(angle)
	m := [6]float64{c, s, -s, c, 120, 30}
	box := fluidui.Rect{W: 80, H: 40}
	b.ClipTransformed(box, 5, m, func() {
		b.Compose(fluidui.Rect{X: 70, Y: 20, W: 140, H: 130}, fluidui.Composition{Opacity: .5}, func() {
			b.Fill(fluidui.Rect{W: 240, H: 180}, 0, color.NRGBA{B: 255, A: 255})
		})
	})
	p := glassPixels(t, b)
	x, y := int(120+40*c-20*s), int(30+40*s+20*c)
	if c := p.RGBAAt(x, y); c.B != 255 || c.R < 125 || c.R > 130 || c.R != c.G {
		t.Fatal("transformed clip did not retain its center", c)
	}
	if c := p.RGBAAt(95, 35); c != (color.RGBA{255, 255, 255, 255}) {
		t.Fatal("transformed clip painted its unoccupied bounding-box corner", c)
	}
}

func TestTransformedModalKeepsViewportScrim(t *testing.T) {
	b := glassTestBackend(t, 400, 300, 1)
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 400, 300, 1, fluidui.NeutralLight(), b)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []fluidui.Kind{fluidui.DialogKind, fluidui.AlertDialogKind, fluidui.SheetKind} {
		app := fluidui.NewUI()
		app.Viewport = fluidui.Rect{W: 400, H: 300}
		w := &fluidui.Widget{ID: "modal", Kind: kind, Bounds: fluidui.Rect{X: 120, Y: 100, W: 160, H: 100}, Transform: &fluidui.Transform{ScaleX: .5, ScaleY: .5, OriginX: .5, OriginY: .5}}
		if err := app.Add(w); err != nil {
			t.Fatal(err)
		}
		if err := app.OpenOverlay(w.ID); err != nil {
			t.Fatal(err)
		}
		r.Clear()
		app.Draw(r)
		p := glassPixels(t, b)
		for _, point := range [][2]int{{5, 5}, {395, 5}, {5, 295}, {395, 295}} {
			c := p.RGBAAt(point[0], point[1])
			if c.R < 125 || c.R > 130 || c.G != c.R || c.B != c.R {
				t.Fatalf("%v transformed its backdrop at %v: %v", kind, point, c)
			}
		}
	}
}
