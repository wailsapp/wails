//go:build gpu_pixels

package gpudraw

import (
	"image/color"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

var (
	morphRed   = color.NRGBA{R: 200, G: 10, B: 10, A: 255}
	morphTeal  = color.NRGBA{G: 150, B: 140, A: 255}
	morphPage  = color.NRGBA{R: 40, G: 60, B: 110, A: 255}
	morphTime  = fluidui.Transition{Duration: 1, Easing: fluidui.EaseLinear}
	morphSkins = []string{skins.Borealis, skins.Australis}
)

const morphSize = 240

// morphApp is a window of morphSize points at twice that many pixels, on a coloured page
// so that a transparent panel can be seen.
func morphApp(t *testing.T, skin string, dark bool, child fluidui.Element) *backgroundApp {
	t.Helper()
	root := fluidui.FlexColumn(child).ID("root").Padding(20).Size(morphSize, morphSize).Background(fluidui.Solid(morphPage))
	app := newBackgroundApp(t, morphSize, 2, root)
	family, _ := skins.Lookup(skin)
	app.view.SetSkin(family.Skin)
	app.canvas.r.Theme = family.Light
	if dark {
		app.canvas.r.Theme = family.Dark
	}
	app.view.Update(0)
	app.frame()
	return app
}

func (a *backgroundApp) at(t *testing.T, seconds float64) []byte {
	t.Helper()
	a.view.Update(time.Duration(seconds * float64(time.Second)))
	a.layout(t, morphSize)
	a.frame()
	return append([]byte(nil), textImagePixels(a.canvas.b.Image())...)
}

func capturedMorph(t *testing.T, view *fluidui.UI, id string, change func(*fluidui.ComponentMorphPart)) {
	t.Helper()
	target, err := view.CaptureComponentMorph(id)
	if err != nil {
		t.Fatal(err)
	}
	change(target.Part(id))
	if err := view.MorphComponent(id, target, morphTime); err != nil {
		t.Fatal(err)
	}
}

func structuralMorph(t *testing.T, view *fluidui.UI, to fluidui.Element) {
	t.Helper()
	if err := view.MorphStructure("scene", fluidui.StructuralMorph{Tree: fluidui.FlexColumn(to).ID("scene"), Retain: []string{"card"}}, morphTime); err != nil {
		t.Fatal(err)
	}
}

// largestChange is the largest difference in any channel of any pixel of two frames.
func largestChange(a, b []byte) int {
	largest := 0
	for i := range a {
		diff := int(a[i]) - int(b[i])
		if diff < 0 {
			diff = -diff
		}
		largest = max(largest, diff)
	}
	return largest
}

// inCorner says that a pixel is in a corner of the Card these tests draw. A skin's fill
// stops half a pixel inside its opaque border and a surface's reaches the box's edge, so
// the antialiased pixels of the corners differ as they do for any Card with a Background.
func inCorner(x, y int) bool {
	const left, top, right, bottom, reach = 40, 40, 440, 280, 32
	nearX := x >= left && x < left+reach || x >= right-reach && x < right
	nearY := y >= top && y < top+reach || y >= bottom-reach && y < bottom
	return nearX && nearY
}

// The frame a morph starts on is the frame before it, in pixels. The part of a Card that
// a morph takes over is the skin's until then, and starts as what the skin painted.
func TestAPanelMorphStartsFromWhatWasOnScreen(t *testing.T) {
	card := func() fluidui.Element { return fluidui.Card(fluidui.Text("Card").ID("t")).ID("card").Size(200, 120) }
	for name, test := range map[string]struct {
		from  func() fluidui.Element
		morph func(*testing.T, *fluidui.UI)
	}{
		"a radius the application had not set": {
			from: func() fluidui.Element {
				return fluidui.FlexColumn(card().Background(fluidui.Solid(morphRed))).ID("scene")
			},
			morph: func(t *testing.T, view *fluidui.UI) {
				capturedMorph(t, view, "card", func(p *fluidui.ComponentMorphPart) { p.Surface.Radius = 60 })
			},
		},
		"a fill the application had not set": {
			from: func() fluidui.Element { return fluidui.FlexColumn(card().Radius(14)).ID("scene") },
			morph: func(t *testing.T, view *fluidui.UI) {
				capturedMorph(t, view, "card", func(p *fluidui.ComponentMorphPart) { p.Surface.Fill = fluidui.Solid(morphRed) })
			},
		},
		"a border the application had not set": {
			from: func() fluidui.Element {
				return fluidui.FlexColumn(card().Background(fluidui.Solid(morphRed))).ID("scene")
			},
			morph: func(t *testing.T, view *fluidui.UI) {
				capturedMorph(t, view, "card", func(p *fluidui.ComponentMorphPart) {
					p.Surface.BorderWidth, p.Surface.Border = 6, fluidui.Solid(morphTeal)
				})
			},
		},
		"a plain Card to one with a background": {
			from: func() fluidui.Element { return fluidui.FlexColumn(card()).ID("scene") },
			morph: func(t *testing.T, view *fluidui.UI) {
				structuralMorph(t, view, fluidui.Card().ID("card").Size(200, 120).Background(fluidui.LinearFill(90, morphRed, morphTeal)))
			},
		},
		"a Card with a background to a plain one": {
			from: func() fluidui.Element {
				return fluidui.FlexColumn(card().Background(fluidui.Solid(morphRed))).ID("scene")
			},
			morph: func(t *testing.T, view *fluidui.UI) {
				structuralMorph(t, view, fluidui.Card().ID("card").Size(200, 120))
			},
		},
	} {
		for _, skin := range morphSkins {
			for _, dark := range []bool{false, true} {
				t.Run(name+"/"+skin, func(t *testing.T) {
					app := morphApp(t, skin, dark, test.from())
					before := app.at(t, 1)
					test.morph(t, app.view)
					first := app.at(t, 1)
					for y := range morphSize * 2 {
						for x := range morphSize * 2 {
							i := (y*morphSize*2 + x) * 4
							limit := 12 // a skin's shadow and a surface's blur the same way, not to the bit
							if inCorner(x, y) {
								limit = 64
							}
							if change := largestChange(before[i:i+4], first[i:i+4]); change > limit {
								t.Fatalf("the first frame changed %d,%d by %d, from %v to %v", x, y, change, before[i:i+4], first[i:i+4])
							}
						}
					}
					middle := app.at(t, 1.5)
					if largestChange(before, middle) < 16 {
						t.Fatal("nothing moved half way")
					}
					last := app.at(t, 2.5)
					if largestChange(middle, last) < 16 {
						t.Fatal("nothing moved after half way")
					}
				})
			}
		}
	}
}

func isTeal(pixels []byte, x, y int) bool {
	i := (y*morphSize*2 + x) * 4
	return pixels[i] < 40 && pixels[i+1] > 100 && pixels[i+2] > 90
}

// ClipContent holds in every frame of a morph, of a panel and of a plain element, with
// the corners moving: what is clipped follows the box being painted.
func TestClipContentFollowsAMorph(t *testing.T) {
	child := func() fluidui.Element {
		return fluidui.FlexColumn().ID("bleed").Size(200, 200).Background(fluidui.Solid(morphTeal))
	}
	for name, element := range map[string]func() fluidui.Element{
		"card": func() fluidui.Element {
			return fluidui.Card(child()).ID("card").Size(160, 160).Padding(0).Radius(10).ClipContent()
		},
		"plain": func() fluidui.Element {
			return fluidui.FlexColumn(child()).ID("card").Size(160, 160).Radius(10).ClipContent()
		},
	} {
		t.Run(name, func(t *testing.T) {
			app := morphApp(t, skins.Australis, false, element())
			app.at(t, 1)
			capturedMorph(t, app.view, "card", func(p *fluidui.ComponentMorphPart) { p.Surface.Radius = 80 })
			for at := 1.; at <= 2.2; at += .1 {
				pixels := app.at(t, at)
				radius := min(10+70*(at-1), 80)
				// The corner of the box, in pixels, then just inside its rounding.
				const left, top = 40, 40
				inset := int(radius * 2 * .29)
				if isTeal(pixels, left+2, top+2) {
					t.Fatalf("at %.1f the child reaches the corner", at)
				}
				if radius > 20 && isTeal(pixels, left+inset-8, top+inset-8) {
					t.Fatalf("at %.1f the child is past the corners of a radius of %g", at, radius)
				}
				if !isTeal(pixels, left+inset+8, top+inset+8) || !isTeal(pixels, left+160, top+160) {
					t.Fatalf("at %.1f the child is gone", at)
				}
			}
		})
	}
}

// ClipContent holds in every frame of an overlay opening and closing.
func TestClipContentFollowsPresence(t *testing.T) {
	child := func() fluidui.Element {
		return fluidui.FlexColumn().ID("bleed").Size(200, 200).Background(fluidui.Solid(morphTeal))
	}
	timing := fluidui.Transition{Duration: 1, Easing: fluidui.EaseLinear}
	for name, element := range map[string]func() fluidui.Element{
		"popover": func() fluidui.Element {
			return fluidui.Popover(child()).ID("pop").WithPresence(timing).Size(160, 160).Radius(40).ClipContent()
		},
		"dialog": func() fluidui.Element {
			return fluidui.Dialog(child()).ID("pop").WithPresence(timing).Size(160, 160).Radius(40).ClipContent()
		},
	} {
		t.Run(name, func(t *testing.T) {
			app := morphApp(t, skins.Australis, false, fluidui.FlexColumn(element()).ID("scene"))
			closed := app.at(t, 1)
			if err := app.view.OpenOverlay("pop"); err != nil {
				t.Fatal(err)
			}
			w, _ := app.view.Lookup("pop")
			first := app.at(t, 1)
			if largestChange(closed, first) > 2 {
				t.Fatal("an overlay opening has jumped in")
			}
			check := func(at float64) {
				t.Helper()
				pixels := app.at(t, at)
				box, ok := app.view.Bounds("pop")
				if !ok {
					t.Fatal("no overlay")
				}
				for _, corner := range [][2]float64{{box.X + 2, box.Y + 2}, {box.X + box.W - 2, box.Y + 2}, {box.X + 2, box.Y + box.H - 2}, {box.X + box.W - 2, box.Y + box.H - 2}} {
					if isTeal(pixels, int(corner[0]*2), int(corner[1]*2)) {
						t.Fatalf("at %.2f the child reaches a corner of %v", at, box)
					}
				}
			}
			for at := 1.1; at <= 2.05; at += .1 {
				check(at)
			}
			if err := app.view.CloseOverlay("pop"); err != nil {
				t.Fatal(err)
			}
			for at := 2.1; at <= 3.05; at += .1 {
				check(at)
			}
			if w.Open {
				t.Fatal("still open")
			}
			if last := app.at(t, 3.2); largestChange(closed, last) > 2 {
				t.Fatal("something stayed behind")
			}
		})
	}
}

func TestReducedMotionOpensAClippedOverlayAtOnce(t *testing.T) {
	pop := fluidui.Popover(fluidui.FlexColumn().ID("bleed").Size(200, 200).Background(fluidui.Solid(morphTeal))).ID("pop").
		WithPresence(fluidui.Transition{Duration: 1}).Size(160, 160).Radius(40).ClipContent()
	app := morphApp(t, skins.Australis, false, fluidui.FlexColumn(pop).ID("scene"))
	app.view.ReducedMotion = true
	closed := app.at(t, 1)
	if err := app.view.OpenOverlay("pop"); err != nil {
		t.Fatal(err)
	}
	opened := app.at(t, 1)
	if largestChange(closed, opened) < 16 {
		t.Fatal("the first frame does not show it open")
	}
	if settled := app.at(t, 3); largestChange(opened, settled) > 1 {
		t.Fatal("it went on moving")
	}
}
